package phones

import (
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/mesh"
)

// Answer keeps what a phone says about a request. The same again changes nothing. ended is true if that ended a search.
func (s *Store) Answer(now time.Time, id, request string, a Reply) (r Request, ended bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	one := s.at(now, id)
	i := slices.IndexFunc(one.Requests, func(r Request) bool { return r.ID == request })
	if i < 0 {
		return r, false, ErrUnknown
	}
	r = one.Requests[i]
	if !r.Open {
		if r.State == a.State && r.State != Ended && r.Reason == a.Reason && r.Answer == a.Answer {
			return r, false, nil // Its reply was lost.
		}
		return r, false, ErrOver
	}
	if err := a.check(now, r); err != nil {
		return r, false, invalid{err}
	}
	r.State, r.StateAt, r.Reason, r.Unread = a.State, now, a.Reason, false
	switch {
	case a.State == Taken:
		r.Rang = max(r.Rang, a.Rang)
		if a.Found != nil {
			if r.FirstAt.IsZero() {
				r.FirstAt, r.Until = now, now.Add(afterFirst)
			}
			if one.Place == nil || !a.Found.FoundAt.Before(one.Place.FoundAt) {
				one.Place = &Kept{Fix: *a.Found, KeptAt: now}
			}
		}
	case r.Kind == Find && a.State == Cannot && slices.Contains(forAWhile, a.Reason):
		// The phone goes on trying.
	default:
		if a.LookedAt != nil {
			r.LookedAt = *a.LookedAt
		}
		r.Answer, r.Open = a.Answer, false
		ended = r.Kind == Find
	}
	one.Requests[i] = r
	return r, ended, s.keep(id, one)
}

// KeepLast keeps where a phone is before its battery is empty. The same again answers the same.
func (s *Store) KeepLast(now time.Time, id string, f Fix, d mesh.Said, trusted bool) (Kept, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if yes, _ := offers(d, trusted, Find); !yes {
		return Kept{}, ErrNotOffered
	}
	if err := f.Check(now); err != nil {
		return Kept{}, invalid{err}
	}
	one := s.at(now, id)
	old := one.Place
	switch {
	case !trusted:
		return Kept{}, ErrTrust
	case f.Battery == nil || *f.Battery > LowBattery:
		return Kept{}, ErrBattery
	case old != nil && old.Low && old.FoundAt.Equal(f.FoundAt):
		return *old, nil
	case old != nil && old.Low && now.Sub(old.KeptAt) < lastAgain:
		return Kept{}, ErrTooSoon
	}
	one.Place = &Kept{Fix: f, Low: true, KeptAt: now}
	return *one.Place, s.keep(id, one)
}

type invalid struct{ error }

// Invalid says what is wrong with what a phone sent, if that is why it was not taken.
func Invalid(err error) (string, bool) {
	var bad invalid
	if !errors.As(err, &bad) {
		return "", false
	}
	return bad.Error(), true
}
