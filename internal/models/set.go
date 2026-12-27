package models

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

// State is a connection and its last test, which is nil if there was none.
type State struct {
	config.Connection
	Test *Test
}

// Set holds every configured connection. It works apart from the station's loop, so that a
// model can never delay an observation.
type Set struct {
	network Network
	now     func() time.Time
	log     *slog.Logger
	ctx     context.Context //nolint:containedctx // The life of the set, which outlives every request.
	stop    context.CancelFunc
	running sync.WaitGroup

	mu    sync.Mutex
	all   []State
	ended bool
}

// Open connects to nothing until someone asks for it.
func Open(all []config.Connection, n Network, now func() time.Time, log *slog.Logger) *Set {
	s := &Set{network: n, now: now, log: log}
	s.ctx, s.stop = context.WithCancel(context.Background())
	for _, c := range all {
		s.all = append(s.all, State{Connection: c})
	}
	return s
}

// Close ends what is running, and waits for it.
func (s *Set) Close() {
	s.mu.Lock()
	s.ended = true
	s.mu.Unlock()
	s.stop()
	s.running.Wait()
}

// All returns every connection.
func (s *Set) All() []State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.all)
}

// Test starts a test, unless one is running. It returns false if there is no such connection.
func (s *Set) Test(name string) (State, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.all, func(c State) bool { return c.Name == name })
	if i < 0 {
		return State{}, false
	}
	if c := s.all[i]; s.ended || c.Test != nil && c.Test.State == Testing {
		return c, true
	}
	t := newTest(s.now())
	s.show(i, *t)
	s.running.Go(func() {
		client := NewClient(s.all[i].Connection, s.network) // Its configuration never changes.
		client.run(s.ctx, t, func() {
			if t.State != Testing {
				t.End = s.now()
				s.log.Info("tested a connection", "name", name, "result", t.State)
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			s.show(i, *t)
		})
	})
	return s.all[i], true
}

// show publishes a copy, because the test goes on. The caller holds the lock.
func (s *Set) show(i int, t Test) {
	t.Checks = slices.Clone(t.Checks)
	s.all[i].Test = &t
}
