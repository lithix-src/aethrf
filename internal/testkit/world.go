package testkit

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	_ "modernc.org/sqlite" // Opens journals directly to inject failures.

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/voices"
)

// World is one station in a synctest bubble, with its own disk and wall clock.
type World struct {
	T   testing.TB
	Cfg config.Config
	Rx  *Receiver
	// Host has the radios beside Rx.
	Host *Host
	// Other replaces Rx, for tests of a real receiver.
	Other receiver.Receiver
	// Model is what a configured connection leads to.
	Model *Model
	// Speech is the speech program. Without one the station neither hears nor speaks.
	Speech *Speech
	// Voices are what it needs, if Cfg.SpeechDir is set.
	Voices []voices.Piece

	skew   atomic.Int64 // Nanoseconds; the station reads it while a test steps it.
	logged logged
	st     *station.Station
	cancel context.CancelFunc
	done   chan error
}

// FM returns a valid sweep profile with the given ID.
func FM(id string) profile.Profile {
	return profile.Profile{
		ID: id, Title: "FM baseline", Class: profile.SpectrumSweep, MaxDuration: 30 * time.Second,
		Sweep: &profile.Sweep{
			StartHz: 88_000_000, StopHz: 108_000_000, BinWidthHz: 100_000, Sweeps: 1,
			Gains: profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB},
		},
	}
}

// Radio returns a valid profile that listens to FM stations.
func Radio(id string) profile.Profile {
	return profile.Profile{
		ID: id, Title: "Listen", Class: profile.BroadcastAudio, MaxDuration: time.Minute,
		Audio: &profile.Audio{
			FrequencyHz: 98_500_000, Seconds: 30,
			Gains: profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB},
		},
	}
}

// Watch is a recipe for television.
func Watch(id string) profile.Profile {
	return profile.Profile{
		ID: id, Title: "Watch", Class: profile.BroadcastTV, MaxDuration: time.Minute,
		TV: &profile.TV{FrequencyHz: 539_000_000, Seconds: 30, Gains: profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB}},
	}
}

// NewWorld prepares a live station with one duty: "fm" every minute, 5 s long.
func NewWorld(t testing.TB) *World {
	w := &World{T: t}
	dir := t.TempDir()
	w.Cfg = config.Config{
		StationID: "test-station",
		Mode:      evidence.ModeHackRF,
		DataDir:   dir,
		Socket:    filepath.Join(dir, "s.sock"),
		LogLevel:  "info",
		Heartbeat: 10 * time.Second,
		Retention: config.Retention{
			Spectra: 30 * 24 * time.Hour, Observations: 365 * 24 * time.Hour,
			Events: 90 * 24 * time.Hour, Interval: time.Hour,
			Audio: 30 * 24 * time.Hour, AudioMaxBytes: config.DefaultAudioBytes, Video: 30 * 24 * time.Hour, VideoMaxBytes: config.DefaultVideoBytes, Discussions: 30 * 24 * time.Hour,
		},
		Live:     config.Live{MaxSession: time.Hour, Unattended: 20 * time.Second},
		Profiles: []profile.Profile{FM("fm_baseline")},
		Duties:   []config.Duty{{ID: "fm", ProfileID: "fm_baseline", Cadence: time.Minute}},
	}
	w.Rx = &Receiver{AsMode: evidence.ModeHackRF, Now: w.Now, Took: 5 * time.Second}
	w.Host = NewHost(w.Rx)
	return w
}

// Now is the station's wall clock.
func (w *World) Now() time.Time { return time.Now().Add(time.Duration(w.skew.Load())) }

// StepClock moves the wall clock without any time passing.
func (w *World) StepClock(d time.Duration) { synctest.Wait(); w.skew.Add(int64(d)) }

// Station is the one that runs, for a port of it that has no login.
func (w *World) Station() *station.Station { return w.st }

// Open opens the station without running it.
func (w *World) Open() (*station.Station, error) {
	var rx receiver.Receiver = w.Rx
	if w.Other != nil {
		rx = w.Other
	}
	opts := station.Options{
		Config: w.Cfg, Receiver: rx, Host: w.Host, Voices: w.Voices, Version: "test", Now: w.Now,
		Logger: w.log(),
	}
	if w.Model != nil {
		opts.Outside = w.Model
	}
	if w.Speech != nil {
		opts.Speech = w.Speech
	}
	return station.Open(context.Background(), opts)
}

func (w *World) log() *slog.Logger {
	return slog.New(slog.NewTextHandler(&w.logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// Logged returns everything that the station logged.
func (w *World) Logged() string { return w.logged.String() }

// logged is a buffer for several goroutines.
type logged struct {
	mu  sync.Mutex
	buf []byte
}

func (l *logged) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = append(l.buf, p...)
	return len(p), nil
}

func (l *logged) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return string(l.buf)
}

// Start boots the station.
func (w *World) Start() {
	w.T.Helper()
	st, err := w.Open()
	if err != nil {
		w.T.Fatalf("open station: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.st, w.cancel, w.done = st, cancel, make(chan error, 1)
	go func(done chan error) { done <- st.Run(ctx) }(w.done)
	synctest.Wait()
}

// Stop shuts the station down cleanly.
func (w *World) Stop() {
	w.T.Helper()
	w.cancel()
	if err := <-w.done; err != nil {
		w.T.Fatalf("run station: %v", err)
	}
	if err := w.st.Close(); err != nil {
		w.T.Fatalf("close station: %v", err)
	}
	w.st = nil
}

// PowerLoss leaves the disk exactly as it is now, as if the power had been cut. The
// old process is discarded and the next Start uses the frozen disk.
func (w *World) PowerLoss() {
	w.T.Helper()
	synctest.Wait()
	frozen := w.T.TempDir()
	if err := os.CopyFS(frozen, os.DirFS(w.Cfg.DataDir)); err != nil {
		w.T.Fatalf("freeze disk: %v", err)
	}
	w.Stop()
	w.Cfg.DataDir = frozen
}

// Sleep lets the station run for d.
func (w *World) Sleep(d time.Duration) { time.Sleep(d); synctest.Wait() }

// Do sends a request to the running station and checks the answer against the contract.
func (w *World) Do(method, path string, query url.Values) (int, []byte) {
	w.T.Helper()
	u := "http://localhost" + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req := httptest.NewRequest(method, u, nil)
	rec := httptest.NewRecorder()
	w.st.Handler().ServeHTTP(rec, req)
	CheckResponse(w.T, httptest.NewRequest(method, u, nil), rec.Code, rec.Header(), rec.Body.Bytes())
	return rec.Code, rec.Body.Bytes()
}

// Get reads a resource that must exist.
func Get[T any](w *World, path string, query url.Values) T {
	w.T.Helper()
	return GetStatus[T](w, http.StatusOK, path, query)
}

// GetStatus reads a resource and requires a status.
func GetStatus[T any](w *World, status int, path string, query url.Values) T {
	w.T.Helper()
	code, body := w.Do(http.MethodGet, path, query)
	if code != status {
		w.T.Fatalf("GET %s?%s: got %d, want %d: %s", path, query.Encode(), code, status, body)
	}
	var out T
	if err := json.Unmarshal(body, &out); err != nil {
		w.T.Fatalf("GET %s: %v", path, err)
	}
	return out
}

// JournalPath is the journal file for the station's mode.
func (w *World) JournalPath() string {
	dir := "live"
	if w.Cfg.Mode == evidence.ModeSimulation {
		dir = "simulation"
	}
	return filepath.Join(w.Cfg.DataDir, dir, "journal.db")
}

// SQL runs a statement on the journal behind the station's back.
func (w *World) SQL(stmt string, args ...any) error {
	w.T.Helper()
	db, err := sql.Open("sqlite", w.JournalPath())
	if err != nil {
		w.T.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	_, err = db.Exec(stmt, args...)
	return err
}

// Dump returns the raw bytes of the journal and its write-ahead log.
func (w *World) Dump() (string, error) {
	var out []byte
	for _, suffix := range []string{"", "-wal"} {
		b, err := os.ReadFile(w.JournalPath() + suffix)
		if err != nil {
			return "", err
		}
		out = append(out, b...)
	}
	return string(out), nil
}
