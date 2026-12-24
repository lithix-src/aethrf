// Package station runs the observation station: it schedules standing duties, records
// what happened, and accounts for the time when nothing did.
//
// One goroutine, in Run, owns all scheduling state and is the only one that writes to
// the journal. The receiver runs in a second goroutine and reports back on a channel.
package station

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Options configures a Station.
type Options struct {
	Config   config.Config
	Receiver receiver.Receiver
	Version  string
	Logger   *slog.Logger
	// Now is the wall clock. It defaults to time.Now.
	Now func() time.Time
}

// Station owns the receiver and the journal.
type Station struct {
	opts    Options
	log     *slog.Logger
	lock    *dirLock
	journal *journal.Journal
	handler http.Handler

	// Owned by the Run goroutine.
	duties       []*duty
	flight       *flight
	results      chan result
	lastWall     time.Time
	lastMono     time.Time
	offlineUntil time.Time
	settledAt    time.Time // No observation starts before it.

	mu   sync.Mutex // Guards live, which the API reads.
	live liveState
}

type duty struct {
	config.Duty
	profile profile.Profile
	next    time.Time
}

type liveState struct {
	session                string
	startedMS, heartbeatMS int64
	receiver               api.Receiver
	evidenceErr, beatErr   error
}

// Open locks the data directory, opens the journal, and records how the previous
// session ended. The receiver is not touched until Run.
func Open(ctx context.Context, opts Options) (*Station, error) {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	cfg := opts.Config
	if m := opts.Receiver.Mode(); m != cfg.Mode {
		return nil, fmt.Errorf("station mode is %s but its receiver is %s", cfg.Mode, m)
	}
	lock, err := lockDir(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	j, err := journal.Open(ctx, cfg.DataDir, cfg.Mode)
	if err != nil {
		return nil, errors.Join(err, lock.release())
	}
	s := &Station{opts: opts, log: opts.Logger, lock: lock, journal: j, results: make(chan result, 1)}
	if err := s.begin(ctx); err != nil {
		return nil, errors.Join(err, s.Close())
	}
	s.handler = api.New(cfg, opts.Version, j.Reader(), s, opts.Logger)
	return s, nil
}

func (s *Station) begin(ctx context.Context) error {
	now := s.wall()
	offlineUntil, err := s.journal.Begin(ctx, now, s.opts.Version)
	if err != nil {
		return fmt.Errorf("begin session: %w", err)
	}
	due, err := s.journal.SyncDuties(ctx, now, s.opts.Config.Duties)
	if err != nil {
		return fmt.Errorf("sync duties: %w", err)
	}
	profiles := map[string]profile.Profile{}
	for _, p := range s.opts.Config.Profiles {
		profiles[p.ID] = p
	}
	for _, d := range s.opts.Config.Duties {
		p, ok := profiles[d.ProfileID]
		if !ok {
			return fmt.Errorf("duty %s uses unknown profile %s", d.ID, d.ProfileID)
		}
		s.duties = append(s.duties, &duty{Duty: d, profile: p, next: due[d.ID]})
	}
	s.offlineUntil, s.lastWall, s.lastMono = offlineUntil, now, time.Now()
	s.live.receiver.State = "unknown"
	s.newSession(now)
	s.log.Info("station started", "station", s.opts.Config.StationID, "mode", s.opts.Config.Mode,
		"duties", len(s.duties), "was_offline", !offlineUntil.IsZero())
	return nil
}

func (s *Station) newSession(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live.session = s.journal.SessionID()
	s.live.startedMS, s.live.heartbeatMS = now.UnixMilli(), now.UnixMilli()
}

// Handler serves the read API.
func (s *Station) Handler() http.Handler { return s.handler }

// Close releases the journal and the data directory. Call it after Run returns.
func (s *Station) Close() error { return errors.Join(s.journal.Close(), s.lock.release()) }

// wall is the wall clock without Go's monotonic reading, which would hide clock steps.
func (s *Station) wall() time.Time { return s.opts.Now().Round(0) }

// Live implements api.Source.
func (s *Station) Live() api.Live {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := api.Live{
		NowMS: s.wall().UnixMilli(), SessionID: s.live.session, StartedMS: s.live.startedMS,
		HeartbeatMS: s.live.heartbeatMS, Receiver: s.live.receiver, Classes: s.opts.Receiver.Classes(),
	}
	if err := errors.Join(s.live.evidenceErr, s.live.beatErr); err != nil {
		l.JournalDetail = err.Error()
	}
	return l
}

func (s *Station) update(f func(l *liveState)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.live)
}

// evidenceWritten notes whether evidence reached the disk. Only the next successful
// evidence write clears a failure: a heartbeat that works does not bring data back.
func (s *Station) evidenceWritten(err error) {
	if err != nil {
		s.log.Error("could not record evidence", "err", err)
	}
	s.update(func(l *liveState) { l.evidenceErr = err })
}
