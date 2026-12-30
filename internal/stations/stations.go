// Package stations reads what other stations of the owner recorded. It asks them when somebody
// looks, keeps nothing of their answers, and cannot start anything there.
package stations

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/models"
)

// Why a station could not be asked.
const (
	NotReached       = "not_reached"
	NotPrivate       = "not_private"
	OtherCertificate = "other_certificate"
	LoginRefused     = "login_refused"
	LoginMayDoMore   = "login_may_do_more"
	OtherMode        = "other_mode"
	Itself           = "itself"
	NotUnderstood    = "not_understood"
)

// Failure says why a station could not be asked. It holds neither its address nor its login.
type Failure struct{ Reason, Detail string }

func (f *Failure) Error() string { return f.Reason + ": " + f.Detail }

// What the last request to a station found.
const (
	NotAsked = "not_asked"
	Reached  = "reached"
	Failed   = "failed"
)

// State is a station and what is known about it since ours started.
type State struct {
	journal.OtherStation
	State     string
	Last      Failure // Empty unless the state is Failed.
	Asked     time.Time
	Answered  time.Time
	StationID string // What it calls itself.
	Version   string
}

// Own is what a station has to be compared with.
type Own struct {
	Mode    evidence.Mode
	Journal string // Its ID.
}

// Set holds every station that an owner added.
type Set struct {
	network models.Network
	own     Own
	now     func() time.Time
	log     *logs.Log

	mu  sync.Mutex
	all []*other
}

// other is one of them. Set.mu guards state.
type other struct {
	state State
	way   *models.Pinned
	// gate lets one request at a time look at the login. Its owner may use the fields below.
	gate    chan struct{}
	checked time.Time // By the clock that never steps. Zero if it has to be looked at.
	looks   int       // Under Set.mu.
	result  error
}

// Open connects to nothing.
func Open(all []journal.OtherStation, own Own, n models.Network, now func() time.Time, log *logs.Log) *Set {
	s := &Set{network: n, own: own, now: now, log: log}
	for _, one := range all {
		s.all = append(s.all, s.make(one))
	}
	return s
}

func (s *Set) make(one journal.OtherStation) *other {
	return &other{state: State{OtherStation: one, State: NotAsked}, way: models.NewPinned(s.network, one.Address, one.Fingerprint, one.Login), gate: make(chan struct{}, 1)}
}

// Close ends every connection that nobody uses.
func (s *Set) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.all {
		o.way.Close()
	}
}

// All returns every station. It asks none of them.
func (s *Set) All() []State {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]State, 0, len(s.all))
	for _, o := range s.all {
		out = append(out, o.state)
	}
	return out
}

func (s *Set) index(id string) int {
	return slices.IndexFunc(s.all, func(o *other) bool { return o.state.ID == id })
}

func (s *Set) find(id string) *other {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(id); i >= 0 {
		return s.all[i]
	}
	return nil
}

// Find returns one station.
func (s *Set) Find(id string) (State, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(id); i >= 0 {
		return s.all[i].state, true
	}
	return State{}, false
}

// Tried is a station that can be used, but is not in the set yet.
type Tried struct{ o *other }

// Try asks a station once, and says whether it can be used.
func (s *Set) Try(ctx context.Context, one journal.OtherStation) (Tried, error) {
	ctx, cancel := context.WithTimeout(ctx, answerTime)
	defer cancel()
	o := s.make(one)
	if err := s.check(ctx, o); err != nil {
		o.way.Close()
		return Tried{}, err
	}
	return Tried{o}, nil
}

// Put adds a station that was tried, or takes the place of the one with its ID.
func (s *Set) Put(t Tried, one journal.OtherStation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.o.state.OtherStation = one
	if i := s.index(one.ID); i >= 0 {
		s.all[i].way.Close()
		s.all[i] = t.o
		return
	}
	s.all = append(s.all, t.o)
}

// Rename changes only the name.
func (s *Set) Rename(id, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(id); i >= 0 {
		s.all[i].state.Name = name
	}
}

// Remove forgets a station.
func (s *Set) Remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(id); i >= 0 {
		s.all[i].way.Close()
		s.all = slices.Delete(s.all, i, i+1)
	}
}

// note keeps how a request ended, and logs when that changed. Whoever gave up waiting says nothing
// about the station.
func (s *Set) note(ctx context.Context, o *other, err error) {
	var f *Failure
	if err != nil && (!errors.As(err, &f) || errors.Is(context.Cause(ctx), context.Canceled)) {
		return
	}
	s.mu.Lock()
	before := o.state
	o.state.Asked, o.state.Last = s.now(), Failure{}
	if f == nil {
		o.state.State, o.state.Answered = Reached, o.state.Asked
	} else {
		o.state.State, o.state.Last = Failed, *f
	}
	listed := s.index(o.state.ID) >= 0 && s.all[s.index(o.state.ID)] == o
	after := o.state
	s.mu.Unlock()
	switch {
	case !listed:
	case f != nil && (before.State != Failed || before.Last.Reason != f.Reason):
		s.log.Write(logs.OtherStationFailed, logs.Fields{OtherID: after.ID, Reason: f.Reason})
	case f == nil && before.State == Failed:
		s.log.Write(logs.OtherStationReady, logs.Fields{OtherID: after.ID})
	}
}
