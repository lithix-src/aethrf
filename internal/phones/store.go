package phones

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/mesh"
)

const suffix = ".json"

// phone is what is on the disk for one login.
type phone struct {
	Requests []Request `json:"requests"`
	Place    *Kept     `json:"place,omitempty"`
}

// Kept is the last exact place, and where it comes from.
type Kept struct {
	Fix
	Low    bool      `json:"low"`
	KeptAt time.Time `json:"kept_at"`
}

// Until is when it is forgotten.
func (k Kept) Until() time.Time { return k.KeptAt.Add(Remembered) }

// Store has a file for each phone, which only the station can read.
type Store struct {
	dir   string
	mu    sync.Mutex
	all   map[string]phone
	waits map[string]chan struct{}
}

// Open reads what is in the directory. A file that cannot be understood is as good as none.
func Open(dir string) (*Store, error) {
	s := &Store{dir: dir, all: map[string]phone{}, waits: map[string]chan struct{}{}}
	files, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	for _, f := range files {
		name := filepath.Join(dir, f.Name())
		raw, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var one phone
		if id, ok := strings.CutSuffix(f.Name(), suffix); ok && json.Unmarshal(raw, &one) == nil {
			s.all[id] = one
		} else if err := os.Remove(name); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// at is a phone as it is now: what ran out has ended, and what is too old is gone.
func (s *Store) at(now time.Time, id string) phone {
	one := s.all[id]
	one.Requests = slices.Clone(one.Requests)
	for i := range one.Requests {
		if r := &one.Requests[i]; r.Open && !now.Before(r.Until) {
			r.end(r.Until, Ended, TooLate)
		}
	}
	one.Requests = slices.DeleteFunc(one.Requests, func(r Request) bool { return !r.Open && now.Sub(r.StateAt) >= Remembered })
	if one.Place != nil && !now.Before(one.Place.Until()) {
		one.Place = nil
	}
	return one
}

// List returns what was asked of a phone, newest first.
func (s *Store) List(now time.Time, id string) []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := s.at(now, id).Requests
	slices.Reverse(all)
	return all
}

// Pending returns what a phone is to do, oldest first, and whether any of it is new to it.
func (s *Store) Pending(now time.Time, id string) (open []Request, unread bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pending(now, id)
}

func (s *Store) pending(now time.Time, id string) (open []Request, unread bool) {
	open = slices.DeleteFunc(s.at(now, id).Requests, func(r Request) bool { return !r.Open })
	return open, slices.ContainsFunc(open, func(r Request) bool { return r.Unread })
}

// Wait returns once there is something new for a phone, after long, or when another one waits for the same phone.
func (s *Store) Wait(ctx context.Context, now time.Time, id string, long time.Duration) {
	s.mu.Lock()
	if _, unread := s.pending(now, id); unread {
		s.mu.Unlock()
		return
	}
	s.wake(id)
	mine := make(chan struct{})
	s.waits[id] = mine
	s.mu.Unlock()
	timer := time.NewTimer(long)
	defer timer.Stop()
	select {
	case <-mine:
		return
	case <-ctx.Done():
	case <-timer.C:
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.waits[id] == mine {
		delete(s.waits, id)
	}
}

// Listening reports whether a phone waits for a request at this moment, so that it gets one at once.
func (s *Store) Listening(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.waits[id] != nil
}

// Request returns one that was asked for.
func (s *Store) Request(now time.Time, id, request string) (Request, bool) {
	all := s.List(now, id)
	i := slices.IndexFunc(all, func(r Request) bool { return r.ID == request })
	if i < 0 {
		return Request{ID: request}, false
	}
	return all[i], true
}

func (s *Store) wake(id string) {
	if c, ok := s.waits[id]; ok {
		close(c)
		delete(s.waits, id)
	}
}

// Ask adds a request. fresh is false if a look that is open or new enough is the answer already.
func (s *Store) Ask(now time.Time, id, request, whom string, w Want, d mesh.Said, asked mesh.Asked, trusted bool) (r Request, fresh bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one := s.at(now, id)
	yes, tap := offers(d, trusted, w.Kind)
	switch {
	case !yes:
		return r, false, ErrNotOffered
	case d.Paused || asked.Paused:
		return r, false, ErrPaused
	}
	r = Request{ID: request, Kind: w.Kind, Tap: tap, For: whom, MadeAt: now, Until: now.Add(lasts), Show: w.Show, Ask: w.Ask, State: Waiting, Open: true, Unread: true}
	if w.Kind == Look {
		able := able(d, asked)
		if w.Look != nil {
			able = slices.DeleteFunc(slices.Clone(w.Look.Senses), func(name string) bool { return !slices.Contains(able, name) })
		}
		if len(able) == 0 {
			return r, false, ErrBlind
		}
		for _, old := range slices.Backward(one.Requests) {
			enough := old.Open || old.State == Done && now.Sub(old.LookedAt) < lookAgain
			if old.Kind == Look && enough && !slices.ContainsFunc(able, func(name string) bool { return !slices.Contains(old.Look.Senses, name) }) {
				return old, false, nil
			}
		}
		r.Look = &LookFor{Senses: able, NewerThan: now.Add(-lookAgain)}
	}
	if err := room(one); err != nil {
		return r, false, err
	}
	one.Requests = append(one.Requests, r)
	return r, true, s.tell(id, one)
}

// able are the senses with which a device can look now.
func able(d mesh.Said, asked mesh.Asked) (out []string) {
	for _, one := range d.Senses {
		if one.State != "off" && slices.Contains(Lookable, one.Sense) && !slices.Contains(asked.Off, one.Sense) {
			out = append(out, one.Sense)
		}
	}
	return out
}

func room(one phone) error {
	open := 0
	for _, r := range one.Requests {
		if r.Open {
			open++
		}
	}
	if open >= mostOpen {
		return ErrBusy
	}
	return nil
}

// tell keeps a phone, and wakes it.
func (s *Store) tell(id string, one phone) error {
	if err := s.keep(id, one); err != nil {
		return err
	}
	s.wake(id)
	return nil
}

// Search begins to look for a phone, or goes on with it. fresh is true if it began.
func (s *Store) Search(now time.Time, id, request string, ring bool, d mesh.Said, trusted bool) (fresh bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if yes, tap := offers(d, true, Find); !yes || tap {
		return false, ErrNotOffered
	} else if !trusted {
		return false, ErrTrust
	}
	one := s.at(now, id)
	i := searching(one)
	if fresh = i < 0; fresh {
		i = len(one.Requests)
		one.Requests = append(one.Requests, Request{ID: request, Kind: Find, For: "owner", MadeAt: now, Until: now.Add(searches), State: Waiting, Open: true, Unread: true,
			Find: &Search{EverySeconds: int(placeEvery / time.Second)}})
	}
	if ring {
		find := *one.Requests[i].Find
		find.Ring++
		one.Requests[i].Find, one.Requests[i].Unread = &find, true
	}
	if !fresh && !ring {
		return false, nil
	}
	return fresh, s.tell(id, one)
}

func searching(one phone) int {
	return slices.IndexFunc(one.Requests, func(r Request) bool { return r.Kind == Find && r.Open })
}

// Found returns the search that runs or was the last, and the last exact place.
func (s *Store) Found(now time.Time, id string) (last *Request, place *Kept) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one := s.at(now, id)
	for _, r := range one.Requests {
		if r.Kind == Find {
			last = &r
		}
	}
	return last, one.Place
}

// EndSearch ends it and forgets the exact place. ended is true if one ran.
func (s *Store) EndSearch(now time.Time, id string) (ended bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one := s.at(now, id)
	i := searching(one)
	if i >= 0 {
		one.Requests[i].end(now, Ended, TakenBack)
	} else if one.Place == nil {
		return false, nil
	}
	one.Place = nil
	return i >= 0, s.tell(id, one)
}

// Untrust ends everything that is open, because the trust behind it ended, and forgets the exact place.
func (s *Store) Untrust(now time.Time, id string) (searched bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, known := s.all[id]; !known {
		return false, nil
	}
	one := s.at(now, id)
	searched = searching(one) >= 0
	for i := range one.Requests {
		if r := &one.Requests[i]; r.Open {
			r.end(now, Ended, TrustEnded)
		}
	}
	one.Place = nil
	return searched, s.tell(id, one)
}

// IDs returns the logins of all phones that something is kept for.
func (s *Store) IDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.all))
}

// Drop forgets a phone whose login ended.
func (s *Store) Drop(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(filepath.Join(s.dir, id+suffix)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	delete(s.all, id)
	s.wake(id)
	return nil
}

// Expire removes what is too old, on the disk too, and returns the phones whose search ran out.
func (s *Store) Expire(now time.Time) (ended []string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, old := range s.all {
		one := s.at(now, id)
		if searching(old) >= 0 && searching(one) < 0 {
			ended = append(ended, id)
		}
		if marshal(one) != marshal(old) {
			err = errors.Join(err, s.keep(id, one))
		}
	}
	return ended, err
}

func marshal(one phone) string {
	raw, err := json.Marshal(one)
	if err != nil {
		panic(err) // It has only plain values.
	}
	return string(raw)
}

// keep writes a phone. It is on the disk whole or not at all.
func (s *Store) keep(id string, one phone) error {
	if len(one.Requests) > mostKept {
		one.Requests = slices.Delete(one.Requests, 0, len(one.Requests)-mostKept)
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, id+".*") // Only the station can read it. Open removes one that was left over.
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.WriteString(marshal(one))
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), filepath.Join(s.dir, id+suffix)); err != nil {
		return err
	}
	s.all[id] = one
	return nil
}
