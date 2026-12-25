package api

import (
	"encoding/binary"
	"io"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/live"
)

const (
	statusEvery = time.Second
	// A watcher that takes nothing for this long is gone.
	watcherTimeout = 15 * time.Second
)

// raw is an answer that is not one JSON value.
type raw func(w http.ResponseWriter, r *http.Request)

// watch passes on what the receiver measures for a job. It cannot start or end anything,
// but a live session goes on only while someone who owns it watches.
func (s *Server) watch(r *http.Request, caller authority.Principal) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	j, err := s.journal.Job(r.Context(), r.PathValue("job_id"))
	if err == nil && !caller.Sees(j.Who) {
		err = journal.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	session := s.source.Session(j.ID)
	if session == nil {
		return nil, authority.WrongState("only a live session or a recording can be watched, and only while it runs; this job is " + j.State)
	}
	return raw(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/x-ndjson")
		if r.Method == http.MethodHead {
			return
		}
		s.stream(w, r, caller, session.Watch(caller.Owns(j.Who)))
	}), nil
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request, caller authority.Principal, watcher *live.Watcher) {
	defer watcher.Leave()
	conn := http.NewResponseController(w)
	// The server's own limits are for short answers. Not every writer has them, such as the
	// one in tests, and then there is nothing to lift.
	_ = conn.SetReadDeadline(time.Time{})
	send := func(line []byte) bool {
		_ = conn.SetWriteDeadline(time.Now().Add(watcherTimeout))
		if _, err := w.Write(line); err != nil {
			return false
		}
		_ = conn.Flush()
		return true
	}
	if !send(watcher.Status()) {
		return
	}
	every := time.NewTicker(statusEvery)
	defer every.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case line, open := <-watcher.Messages():
			if !open {
				send(watcher.Last())
				return
			}
			if !send(line) {
				return
			}
		case <-every.C:
			// A credential that ended must not go on watching.
			if s.journal.StillValid(r.Context(), caller, s.source.Live().NowMS) != nil || !send(watcher.Status()) {
				return
			}
		}
	}
}

func (o operations) finish(r *http.Request, p authority.Principal) (any, error) {
	j, err := o.control.Finish(r.Context(), p, r.PathValue("job_id"))
	if err != nil {
		return nil, err
	}
	return jobJSON(j), nil
}

func (o operations) setRecording(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		On *bool `json:"on"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	on := given(f, "on", b.On)
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetRecording(r.Context(), p, r.PathValue("job_id"), on); err != nil {
		return nil, err
	}
	return object{"on": on}, nil
}

// audio sends a recording as a WAV file. A player may ask for any part of it.
func (s *Server) audio(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	id := r.PathValue("recording_id")
	// Opened again below, because the reader belongs to one request.
	if _, _, err := s.journal.Sound(r.Context(), id); err != nil {
		return nil, err
	}
	return raw(func(w http.ResponseWriter, r *http.Request) {
		rec, sound, err := s.journal.Sound(r.Context(), id)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		// Recordings never change, but whoever may hear them can.
		w.Header().Set("Cache-Control", "private, no-cache")
		w.Header().Set("Content-Type", "audio/wav")
		// Half an hour of sound does not fit the server's limit for short answers.
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
		http.ServeContent(w, r, "", time.UnixMilli(rec.StartedAt), &wav{header: wavHeader(rec), sound: sound, size: rec.Bytes})
	}), nil
}

func wavHeader(r journal.Recording) []byte {
	const mono, sampleBytes = 1, 2
	size, rate := uint32(r.Bytes), uint32(r.RateHz) //nolint:gosec // At most ten minutes.
	h := append([]byte("RIFF"), make([]byte, 40)...)
	le := binary.LittleEndian
	le.PutUint32(h[4:], 36+size)
	copy(h[8:], "WAVEfmt ")
	le.PutUint32(h[16:], 16)
	le.PutUint16(h[20:], 1) // PCM.
	le.PutUint16(h[22:], mono)
	le.PutUint32(h[24:], rate)
	le.PutUint32(h[28:], rate*mono*sampleBytes)
	le.PutUint16(h[32:], mono*sampleBytes)
	le.PutUint16(h[34:], 8*sampleBytes)
	copy(h[36:], "data")
	le.PutUint32(h[40:], size)
	return h
}

// wav puts a header in front of stored sound.
type wav struct {
	header []byte
	sound  io.ReadSeeker
	size   int64
	at     int64
}

func (w *wav) Read(p []byte) (int, error) {
	if head := int64(len(w.header)); w.at < head {
		n := copy(p, w.header[w.at:])
		w.at += int64(n)
		return n, nil
	}
	n, err := w.sound.Read(p)
	w.at += int64(n)
	return n, err
}

func (w *wav) Seek(offset int64, whence int) (int64, error) {
	head := int64(len(w.header))
	switch whence {
	case io.SeekCurrent:
		offset += w.at
	case io.SeekEnd:
		offset += head + w.size
	}
	if _, err := w.sound.Seek(max(0, offset-head), io.SeekStart); err != nil {
		return 0, err
	}
	w.at = offset
	return offset, nil
}

func (s *Server) bandPlan(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	type band struct {
		bands.Band
		Playable bool `json:"playable"`
	}
	out := []band{}
	for _, b := range bands.Plan {
		out = append(out, band{b, b.Type == bands.FMBroadcast || b.Type == bands.WeatherRadio})
	}
	return object{"region": bands.Region, "bands": out, "types": bands.Kinds}, nil
}
