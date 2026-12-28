// Package live carries what a receiver measures to whoever is watching, while it happens,
// and keeps the sound that someone wants to keep. It never waits for a watcher: whoever is
// too slow loses messages and is told how many.
package live

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

const (
	// A watcher may fall about three seconds behind.
	backlog = 64
	// Opening the page takes a moment longer than coming back to it.
	firstVisit = 10 * time.Second
)

// Options describes a session.
type Options struct {
	JobID  string
	EndsAt time.Time
	// FrequencyHz is the broadcast that is listened to, or zero if there is no sound.
	FrequencyHz int64
	// TelevisionHz is the middle of the channel that is watched, or zero if there is no video.
	TelevisionHz int64
	// PicturesHz is where pictures are looked for, or zero if none are.
	PicturesHz int64
	// Reads is the kind of message that is read, or empty if none is.
	Reads string
	// Open means that it runs until someone ends it, and that recording is a choice. A
	// timed recording keeps everything.
	Open bool
	// Unattended is how long an open session goes on without its owner.
	Unattended time.Duration
	// MostRecorded is how much sound an open session can keep. It is held in memory until the
	// session ends, and ten minutes are 38 MB.
	MostRecorded time.Duration
	// MostVideo is the same for television, which takes up to 200 MB for five minutes.
	MostVideo time.Duration
	// Changed, if set, receives when the owner arrives or leaves. Sessions can share it.
	Changed chan<- struct{}
	Now     func() time.Time
}

// Session is one use of the receiver that can be watched. It implements receiver.Stream.
type Session struct {
	o       Options
	started time.Time

	mu        sync.Mutex
	watchers  map[*Watcher]bool // True if it keeps the session going.
	aloneFrom time.Time         // When the owner is taken to have left, while nobody keeps it.
	reception *evidence.Reception
	said      *evidence.StationText
	warned    warned
	recording bool
	asked     bool // Someone recorded at some time.
	clips     []clip
	recorded  int // Bytes of PCM.
	tv        tube
	album     album
	end       *End
}

type clip struct {
	evidence.Recording
	reports, heard, pilot int
	snr                   float64
}

// End says how a session ended.
type End struct {
	State         string `json:"state"`
	Reason        string `json:"reason,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
}

// New starts a session.
func New(o Options) *Session {
	return &Session{
		o: o, started: o.Now(), watchers: map[*Watcher]bool{},
		aloneFrom: time.Now().Add(firstVisit), recording: !o.Open && (o.FrequencyHz != 0 || o.TelevisionHz != 0),
	}
}

// mostPCM is how many bytes of sound the session can keep. A timed recording ends by itself.
func (s *Session) mostPCM() int {
	if !s.o.Open {
		return math.MaxInt
	}
	return int(s.o.MostRecorded/time.Second) * evidence.AudioRateHz * 2
}

// AbandonedAt returns when a session without its owner has to end. It is false while the
// owner watches, and for a session that ends by itself.
func (s *Session) AbandonedAt() (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.aloneFrom.Add(s.o.Unattended), s.o.Open && !s.kept()
}

func (s *Session) kept() bool {
	for _, keeps := range s.watchers {
		if keeps {
			return true
		}
	}
	return false
}

// Watcher receives one session's messages.
type Watcher struct {
	s       *Session
	c       chan []byte
	skipped int
}

// Watch joins a session. Whoever owns it keeps it going by watching.
func (s *Session) Watch(owner bool) *Watcher {
	s.mu.Lock()
	defer s.mu.Unlock()
	w := &Watcher{s: s, c: make(chan []byte, backlog)}
	if s.end != nil {
		close(w.c)
		return w
	}
	s.watchers[w] = owner
	if opening := s.tv.opening(); opening != nil {
		w.c <- opening
	}
	if opening := s.album.opening(); opening != nil {
		w.c <- opening
	}
	s.notify()
	return w
}

// Messages is closed when the session ends. Last then says how.
func (w *Watcher) Messages() <-chan []byte { return w.c }

// Leave stops watching.
func (w *Watcher) Leave() {
	w.s.mu.Lock()
	defer w.s.mu.Unlock()
	if w.s.watchers[w] {
		w.s.aloneFrom = time.Now()
	}
	delete(w.s.watchers, w)
	w.s.notify()
}

func (s *Session) notify() {
	select {
	case s.o.Changed <- struct{}{}:
	default:
	}
}

// send marshals once for everyone.
func (s *Session) send(v any) {
	if len(s.watchers) == 0 {
		return
	}
	line := encode(v)
	for w := range s.watchers {
		select {
		case w.c <- line:
		default:
			w.skipped++
		}
	}
}

func encode(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		panic("live: " + err.Error()) // Only plain structs with finite numbers get here.
	}
	return append(raw, '\n')
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// Spectrum implements receiver.Stream.
func (s *Session) Spectrum(sp evidence.Spectrum) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send(struct {
		Type       string  `json:"type"`
		At         string  `json:"at"`
		StartHz    int64   `json:"start_hz"`
		BinWidthHz float64 `json:"bin_width_hz"`
		OffsetDB   float64 `json:"offset_db"`
		ScaleDB    float64 `json:"scale_db"`
		Data       []byte  `json:"data"`
	}{"spectrum", stamp(s.o.Now()), sp.StartHz, sp.BinWidthHz, sp.OffsetDB, sp.ScaleDB, sp.Data})
}

// Decoded passes on who was heard lately.
func (s *Session) Decoded(d evidence.Decoded) {
	line := map[string]any{"type": s.o.Reads, "at": stamp(s.o.Now()), "messages": d.Messages}
	switch s.o.Reads {
	case bands.ReadAircraft:
		line[s.o.Reads] = append([]evidence.Aircraft{}, d.Aircraft...)
	case bands.ReadShips:
		line[s.o.Reads] = append([]evidence.Ship{}, d.Ships...)
	case bands.ReadDevices:
		line[s.o.Reads] = append([]evidence.Device{}, d.Devices...)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send(line)
}

// Audio implements receiver.Stream.
func (s *Session) Audio(pcm []int16) {
	raw := make([]byte, 2*len(pcm))
	for i, v := range pcm {
		binary.LittleEndian.PutUint16(raw[2*i:], uint16(v)) //nolint:gosec // The same 16 bits.
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.send(struct {
		Type string `json:"type"`
		Data []byte `json:"data"`
	}{"audio", raw})
	if !s.recording {
		return
	}
	if len(s.clips) == 0 || s.clips[len(s.clips)-1].closed() {
		at := s.o.Now().Add(-time.Duration(len(pcm)) * time.Second / evidence.AudioRateHz)
		s.clips = append(s.clips, clip{Recording: evidence.Recording{FrequencyHz: s.o.FrequencyHz, StartedAt: at}})
	}
	c := &s.clips[len(s.clips)-1]
	raw = raw[:min(len(raw), s.mostPCM()-s.recorded)]
	c.PCM = append(c.PCM, raw...)
	if s.recorded += len(raw); s.recorded == s.mostPCM() {
		s.stop()
	}
}

// Reception implements receiver.Stream.
func (s *Session) Reception(r evidence.Reception) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reception = &r
	if !s.recording || len(s.clips) == 0 || s.clips[len(s.clips)-1].closed() {
		return
	}
	s.clips[len(s.clips)-1].note(r)
}

func (c *clip) note(r evidence.Reception) {
	c.reports++
	c.snr += r.SNRDB
	if r.Heard {
		c.heard++
	}
	if r.StereoPilot {
		c.pilot++
	}
}

// closed clips have a sample rate. It is set when the last sample is in.
func (c *clip) closed() bool { return c.RateHz != 0 }

func (s *Session) stop() {
	s.recording = false
	s.tv.cut()
	if len(s.clips) == 0 {
		return
	}
	c := &s.clips[len(s.clips)-1]
	if c.closed() {
		return
	}
	if c.reports == 0 && s.reception != nil {
		c.note(*s.reception) // Too short to have a report of its own.
	}
	c.RateHz = evidence.AudioRateHz
	n := max(1, c.reports)
	c.Reception = evidence.Reception{
		Heard: 2*c.heard > c.reports, StereoPilot: 2*c.pilot > c.reports, SNRDB: math.Round(c.snr/float64(n)*10) / 10,
	}
}

// full reports whether the session holds all it can.
func (s *Session) full() bool {
	return s.recorded >= s.mostPCM() || s.o.TelevisionHz != 0 && (s.tv.kept >= s.mostVideo() || float64(s.tv.bytes) >= s.mostVideo()*videoRate)
}

// Record starts or stops keeping sound or video. It is false if there is none to keep, or if the
// session already kept all it can.
func (s *Session) Record(on bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case !on:
		s.stop()
	case s.o.FrequencyHz == 0 && s.o.TelevisionHz == 0 || s.full():
		return false
	default:
		s.recording, s.asked = true, true
	}
	return true
}

// Recordings stops recording and returns everything that was kept.
func (s *Session) Recordings() []evidence.Recording {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop()
	var out []evidence.Recording
	for _, c := range s.clips {
		out = append(out, c.Recording)
	}
	return out
}

// Close tells every watcher how the session ended. Only the first call counts.
func (s *Session) Close(e End) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.end != nil {
		return
	}
	s.end = &e
	for w := range s.watchers {
		close(w.c)
	}
	clear(s.watchers)
}

// Last is the message for a session that has ended.
func (w *Watcher) Last() []byte {
	w.s.mu.Lock()
	defer w.s.mu.Unlock()
	return encode(struct {
		Type string `json:"type"`
		End
	}{"end", *w.s.end})
}

// Status is the message that a watcher gets first, and then every second.
func (w *Watcher) Status() []byte {
	s := w.s
	s.mu.Lock()
	defer s.mu.Unlock()
	m := struct {
		Type         string                `json:"type"`
		JobID        string                `json:"job_id"`
		Now          string                `json:"now"`
		StartedAt    string                `json:"started_at"`
		EndsAt       string                `json:"ends_at"`
		FrequencyHz  int64                 `json:"frequency_hz,omitempty"`
		SampleRateHz int                   `json:"sample_rate_hz,omitempty"`
		StationHeard *bool                 `json:"station_heard,omitempty"`
		SNRDB        *float64              `json:"snr_db,omitempty"`
		StereoPilot  *bool                 `json:"stereo_pilot,omitempty"`
		StationText  *evidence.StationText `json:"station_text,omitempty"`
		Alerts       []evidence.Alert      `json:"alerts,omitzero"`
		Television   *evidence.Television  `json:"television,omitempty"`
		Pictures     *int                  `json:"pictures,omitempty"`
		Recording    bool                  `json:"recording"`
		Recorded     float64               `json:"recorded_seconds"`
		LimitReached bool                  `json:"record_limit_reached,omitempty"`
		Skipped      int                   `json:"skipped"`
	}{
		Type: "status", JobID: s.o.JobID, Now: stamp(s.o.Now()), StartedAt: stamp(s.started), EndsAt: stamp(s.o.EndsAt),
		FrequencyHz: max(s.o.FrequencyHz, s.o.TelevisionHz, s.o.PicturesHz), StationText: s.said, Alerts: s.warned.alerts, Television: s.tv.now, Recording: s.recording, Skipped: w.skipped,
		Recorded: math.Round((float64(s.recorded)/2/evidence.AudioRateHz+s.tv.kept)*10) / 10, LimitReached: s.full(),
	}
	if s.o.FrequencyHz != 0 {
		m.SampleRateHz = evidence.AudioRateHz
	}
	if s.o.PicturesHz != 0 {
		m.Pictures = &s.album.came
		if s.reception != nil {
			m.StationHeard = &s.reception.Heard
		}
	} else if r := s.reception; r != nil {
		m.StationHeard, m.SNRDB, m.StereoPilot = &r.Heard, &r.SNRDB, &r.StereoPilot
	}
	return encode(m)
}
