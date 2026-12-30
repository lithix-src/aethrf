package testkit

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing/synctest"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated/testcard"
)

const (
	tick   = 250 * time.Millisecond
	liveHz = 8_000
)

// Band makes a flat spectrum of 1 dB steps at -80 dB, with one bin of -40 dB per carrier.
func Band(startHz int64, width float64, bins int, carriers ...int64) *evidence.Spectrum {
	s := &evidence.Spectrum{StartHz: startHz, BinWidthHz: width, OffsetDB: -100, ScaleDB: 1, Data: make([]byte, bins)}
	for i := range s.Data {
		s.Data[i] = 20
	}
	for _, hz := range carriers {
		if i := int(float64(hz-startHz) / width); i >= 0 && i < bins {
			s.Data[i] = 60
		}
	}
	return s
}

// stream is the healthy behavior while someone watches or listens: a frame every 250 ms,
// and sound in which every sample is 1000.
func (r *Receiver) stream(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	start, p := r.Now(), req.Profile
	out := evidence.Evidence{Mode: r.AsMode, HardwareSerial: r.connected(), StartedAt: start, AppliedGains: r.applied(p.Gains())}
	card := testcard.New()
	space := simulated.NewSpace(r.Now)
	if s := p.SSTV; s != nil {
		out.Spectrum = Band(s.FrequencyHz-2_500_000, liveHz, 625, s.FrequencyHz)
		out.Dropouts = new(int)
	} else if tv := p.TV; tv != nil {
		out.Spectrum = Band(tv.FrequencyHz-2_500_000, liveHz, 625, tv.FrequencyHz)
		out.Dropouts = new(int)
	} else if a := p.Audio; a != nil {
		out.Spectrum = Band(a.FrequencyHz-2_500_000, liveHz, 625, a.FrequencyHz)
		out.Dropouts = new(int)
	} else {
		width := float64(p.Sweep.BinWidthHz)
		out.Spectrum = Band(p.Sweep.StartHz, width, int(float64(p.Sweep.StopHz-p.Sweep.StartHz)/width), 94_950_000)
	}
	out.Summary = &evidence.Summary{PeakDB: -40, PeakHz: 94_950_000, MedianDB: -80}
	pcm := make([]int16, evidence.AudioRateHz/4)
	for i := range pcm {
		pcm[i] = 1000
	}
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			return evidence.Evidence{}, ctx.Err()
		case <-req.Finish:
			space.End(req.Stream)
			out.EndedAt = r.Now()
			return out, nil
		case <-time.After(tick):
		}
		out.EndedAt = r.Now()
		req.Stream.Spectrum(*out.Spectrum)
		switch second := n / 4; {
		case p.TV != nil && n%4 == 0:
			tv := simulated.Channel(p.TV.FrequencyHz, p.TV.Program, 12_894*second)
			r.interrupted(&tv, start)
			if tv.TooSlow = r.Behind; tv.TooSlow {
				req.Stream.Television(tv)
				continue
			}
			simulated.Watch(req.Stream, card, tv, second)
		case p.SSTV != nil && n%4 == 0:
			space.Second(req.Stream, p.SSTV.FrequencyHz)
		case p.Audio != nil:
			req.Stream.Audio(pcm)
		case p.Sweep != nil:
			out.Sweeps = n
			continue
		}
		if p.Audio != nil && n%4 == 0 {
			req.Stream.Reception(evidence.Reception{Heard: true, SNRDB: 31, StereoPilot: true})
			if r.Says != nil {
				if said, ok := r.Says(n / 4); ok {
					req.Stream.Said(said)
				}
			}
			if r.Warns != nil {
				if news, ok := r.Warns(n / 4); ok {
					req.Stream.Alerts(news)
				}
			}
		}
		if !req.Live && time.Duration(n)*tick == time.Duration(p.Seconds())*time.Second {
			space.End(req.Stream)
			return out, nil
		}
	}
}

// interrupted adds the moves since start to what a channel says.
func (r *Receiver) interrupted(tv *evidence.Television, start time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, at := range r.moved {
		if at.After(start) {
			tv.Interrupted(at, at.Add(time.Second))
		}
	}
}

// LiveMessage is any line of a live stream.
type LiveMessage struct {
	Type          string
	State, Reason string
	ObservationID string `json:"observation_id"`
	FrequencyHz   int64  `json:"frequency_hz"`
	SampleRateHz  int    `json:"sample_rate_hz"`
	StationHeard  *bool  `json:"station_heard"`
	Recording     bool
	Recorded      float64   `json:"recorded_seconds"`
	LimitReached  bool      `json:"record_limit_reached"`
	EndsAt        time.Time `json:"ends_at"`
	Skipped       int
	StationText   *StationText `json:"station_text"`
	Alerts        *[]Alert
	Television    *Television
	Pictures      *int
	Number        int
	Width, Height int
	FromLine      int  `json:"from_line"`
	Lines         int  `json:"lines_received"`
	StartMissed   bool `json:"start_missed"`
	Done          bool
	First         bool
	MediaType     string `json:"media_type"`
	Data          []byte
	Read          int `json:"messages"`
	Aircraft      []Aircraft
	Ships         []Ship
	Devices       []Device
}

// Watching is one open live stream.
type Watching struct {
	Status int
	leave  context.CancelFunc
	done   chan struct{}
	mu     sync.Mutex
	got    []LiveMessage
}

// Messages returns what has arrived so far, optionally only one type.
func (w *Watching) Messages(kind string) []LiveMessage {
	w.mu.Lock()
	defer w.mu.Unlock()
	var out []LiveMessage
	for _, m := range w.got {
		if kind == "" || m.Type == kind {
			out = append(out, m)
		}
	}
	return out
}

// Leave closes the stream from the watcher's side.
func (w *Watching) Leave() { w.leave(); <-w.done; synctest.Wait() }

// Ended reports whether the station closed the stream.
func (w *Watching) Ended() bool {
	select {
	case <-w.done:
		return true
	default:
		return false
	}
}

type pipeWriter struct {
	*httptest.ResponseRecorder
	to *io.PipeWriter
}

func (p pipeWriter) Write(b []byte) (int, error) { return p.to.Write(b) }

// Watch opens the live stream of a job. The caller must Leave, unless the job ends.
func (c Caller) Watch(jobID string) *Watching {
	c.w.T.Helper()
	ctx, leave := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "http://localhost/v1/jobs/"+jobID+"/live", nil)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	h := c.w.st.Handler()
	if c.network {
		h = c.w.st.NetworkHandler()
	}
	from, to := io.Pipe()
	rec := pipeWriter{httptest.NewRecorder(), to}
	w := &Watching{leave: leave, done: make(chan struct{})}
	go func() { h.ServeHTTP(rec, req); _ = to.Close() }()
	go func() {
		defer close(w.done)
		lines := bufio.NewScanner(from)
		lines.Buffer(nil, 2<<20)
		for lines.Scan() {
			var m LiveMessage
			if err := json.Unmarshal(lines.Bytes(), &m); err != nil {
				c.w.T.Errorf("live stream: %v: %s", err, lines.Text())
				return
			}
			c.w.checkLive(lines.Bytes(), m.Type)
			w.mu.Lock()
			w.got = append(w.got, m)
			w.mu.Unlock()
		}
	}()
	synctest.Wait()
	w.Status = rec.Code
	return w
}

// checkLive holds a line to the contract's schema for its type.
func (w *World) checkLive(raw []byte, kind string) {
	doc, err := Spec()
	if err != nil {
		w.T.Error(err)
		return
	}
	model, err := doc.BuildV3Model()
	if err != nil {
		w.T.Error(err)
		return
	}
	var line map[string]json.RawMessage
	if err := json.Unmarshal(raw, &line); err != nil {
		w.T.Error(err)
		return
	}
	for name, proxy := range model.Model.Components.Schemas.FromOldest() {
		if !strings.EqualFold(name, "Live"+kind) {
			continue
		}
		schema := proxy.Schema()
		for _, need := range schema.Required {
			if _, ok := line[need]; !ok {
				w.T.Errorf("live %s has no %s: %s", kind, need, raw)
			}
		}
		for have := range line {
			if _, ok := schema.Properties.Get(have); !ok {
				w.T.Errorf("live %s has %s, which the contract does not know", kind, have)
			}
		}
		return
	}
}
