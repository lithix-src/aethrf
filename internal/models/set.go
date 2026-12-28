package models

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/logs"
)

// State is a connection and its last test, which is nil if there was none.
type State struct {
	config.Connection
	// Chosen is true if the model is not the one of the configuration.
	Chosen bool
	// Moved is true if an owner set the address, and not the configuration.
	Moved bool
	Test  *Test
	stop  context.CancelFunc // Ends the test.
}

// Set holds every configured connection. It works apart from the station's loop, so that a
// model can never delay an observation.
type Set struct {
	network Network
	now     func() time.Time
	log     *logs.Log
	ctx     context.Context //nolint:containedctx // The life of the set, which outlives every request.
	stop    context.CancelFunc
	running sync.WaitGroup

	mu     sync.Mutex
	limits limits.Settings
	all    []State
	ended  bool
}

// Open connects to nothing until someone asks for it. Moved has the connections that an owner
// set, and chosen the models that someone chose, by the name of their connection.
func Open(all, moved []config.Connection, chosen map[string]string, n Network, now func() time.Time, log *logs.Log) *Set {
	s := &Set{network: n, now: now, log: log}
	s.ctx, s.stop = context.WithCancel(context.Background())
	for _, c := range all {
		one := State{Connection: c}
		if name := chosen[c.Name]; name != "" {
			one.Model, one.Chosen = name, true
		}
		s.all = append(s.all, one)
	}
	for _, c := range moved {
		s.Put(c, chosen[c.Name])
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

// Limit sets what holds from the next request on. The set began with the usual limits.
func (s *Set) Limit(to limits.Settings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limits = to
}

// limited returns a connection as the limits have it. What only the configuration can say stays.
// The caller holds the lock.
func (s *Set) limited(c State) State {
	if c.UsualTimeout {
		c.Timeout = s.limits.Time(limits.ReplySeconds)
	}
	if tokens := s.limits.Count(limits.Context); tokens != usualContext {
		c.Context = tokens
	}
	if c.Test != nil && c.Test.About != nil && c.Test.About.given != nil {
		// A test from before the limit changed. The next question gets the new context.
		test, about := *c.Test, *c.Test.About
		about.Context = *about.given
		about.Context = about.wanted(c.Context)
		test.About, c.Test = &about, &test
	}
	return c
}

// All returns every connection.
func (s *Set) All() []State {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.all)
	for i, c := range out {
		out[i] = s.limited(c)
	}
	return out
}

func (s *Set) find(name string) int {
	return slices.IndexFunc(s.all, func(c State) bool { return c.Name == name })
}

// Offers asks a server for its models. It returns false if there is no such connection.
func (s *Set) Offers(ctx context.Context, name string) (List, bool) {
	s.mu.Lock()
	i := s.find(name)
	if i < 0 || s.ended {
		s.mu.Unlock()
		return List{Asked: s.now(), Problem: &Failure{Reason: "interrupted", Detail: "The station is stopping."}}, i >= 0
	}
	conn := s.limited(s.all[i]).Connection
	s.running.Add(1)
	s.mu.Unlock()
	defer s.running.Done()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(s.ctx, cancel)()
	return NewClient(conn, s.network).Offers(ctx, s.now()), true
}

// Choose sets the model of a connection. What was known about the one before is forgotten.
func (s *Set) Choose(name, model string) (State, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(name)
	if i < 0 {
		return State{}, false
	}
	c := &s.all[i]
	s.end(i)
	c.Model, c.Chosen, c.Test, c.stop = model, true, nil, nil
	return s.limited(*c), true
}

// Test starts a test, unless one is running. It returns false if there is no such connection.
func (s *Set) Test(name string) (State, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(name)
	if i < 0 {
		return State{}, false
	}
	if c := s.all[i]; s.ended || c.Test != nil && c.Test.State == Testing {
		return s.limited(c), true
	}
	ctx, stop := context.WithCancel(s.ctx)
	t := newTest(s.now())
	s.show(i, *t)
	s.all[i].stop = stop
	client := NewClient(s.limited(s.all[i]).Connection, s.network)
	s.running.Go(func() {
		defer stop()
		client.run(ctx, t, func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			i := s.find(name) // Others may have been removed meanwhile.
			if i < 0 || ctx.Err() != nil && s.ctx.Err() == nil {
				return // Another model or address was chosen meanwhile.
			}
			if t.State != Testing {
				t.End = s.now()
				s.note(name, *t)
			}
			s.show(i, *t)
		})
	})
	return s.limited(s.all[i]), true
}

// show publishes a copy, because the test goes on. The caller holds the lock.
func (s *Set) show(i int, t Test) {
	t.Checks = slices.Clone(t.Checks)
	s.all[i].Test = &t
}

// note logs how a test ended. What the server said is not logged, because it is not ours.
func (s *Set) note(name string, t Test) {
	for _, c := range t.Checks {
		if c.State == Failed {
			s.log.Write(logs.ModelTestFailed, logs.Fields{Connection: name, Doing: c.Title, Reason: c.Reason})
			return
		}
	}
	s.log.Write(logs.ModelReady, logs.Fields{Connection: name, State: t.State})
}
