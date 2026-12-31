package station

import (
	"context"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// People implements api.Source.
func (s *Station) People() []whereabouts.Person { return s.people.List(s.wall()) }

// Sharing implements discuss.Station.
func (s *Station) Sharing() (names []string) {
	for _, one := range s.People() {
		if one.Link != nil && one.Link.Place != nil {
			names = append(names, one.Name)
		}
	}
	return names
}

// Door implements api.Source.
func (s *Station) Door() string {
	switch {
	case s.opts.Config.Network.GuestListen == "":
		return "none"
	case s.LinkInUse():
		return "open"
	}
	return "closed"
}

// LinkInUse reports whether anyone may still come through the door.
func (s *Station) LinkInUse() bool {
	for _, one := range s.People() {
		if one.Link != nil {
			return true
		}
	}
	return false
}

// AddPerson implements api.Control.
func (s *Station) AddPerson(ctx context.Context, p authority.Principal, name, number string) (whereabouts.Person, error) {
	one := whereabouts.Person{ID: journal.NewPersonID(), Name: name, Number: number}
	err := s.do(ctx, p, func(context.Context, time.Time) error { return known(s.people.Add(one)) })
	return one, err
}

// RemovePerson implements api.Control.
func (s *Station) RemovePerson(ctx context.Context, p authority.Principal, id string) error {
	return s.endLink(ctx, p, id, func() error { return s.people.Remove(id) })
}

// AskPerson implements api.Control.
func (s *Station) AskPerson(ctx context.Context, p authority.Principal, id, from string, long time.Duration) (url string, stale time.Time, err error) {
	n := s.opts.Config.Network
	if n.GuestListen == "" {
		return "", stale, &authority.Refusal{Code: "invalid_state", Reason: "no_door", Detail: "the station has no address for links yet: run task phone:links"}
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		secret, ends, err := s.people.Ask(id, from, long, now)
		if err != nil {
			return known(err)
		}
		// Behind the #, so that neither the message's preview nor anything on the way gets it.
		url, stale = n.GuestAddress+"/share#"+secret, ends
		return s.journal.PersonAsked(disk, now, p.Attribution, id)
	})
	return url, stale, err
}

// EndLink implements api.Control.
func (s *Station) EndLink(ctx context.Context, p authority.Principal, id string) error {
	return s.endLink(ctx, p, id, func() error { return nil })
}

func (s *Station) endLink(ctx context.Context, p authority.Principal, id string, then func() error) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		was, err := s.people.End(id)
		if err == nil {
			err = then()
		}
		if err != nil || !was {
			return known(err)
		}
		return s.journal.PersonEnded(disk, now, p.Attribution, id, journal.EndedByOwner)
	})
}

// known turns what went wrong into what the API says.
func known(err error) error {
	switch {
	case errors.Is(err, whereabouts.ErrNobody):
		return journal.ErrNotFound
	case errors.Is(err, whereabouts.ErrTooMany):
		return authority.WrongState("there are 50 people already")
	}
	return err
}

// endOldLinks forgets those whose time is over.
func (s *Station) endOldLinks(ctx context.Context) error {
	now := s.wall()
	ended, err := s.people.Expire(now)
	for _, id := range ended {
		err = errors.Join(err, s.journal.PersonEnded(ctx, now, authority.Attribution{}, id, journal.EndedByTime))
	}
	return err
}

// ShownLink implements guest.Station.
func (s *Station) ShownLink(secret string) (whereabouts.Link, error) {
	return s.people.Held(secret, s.wall())
}

// Agree implements guest.Station.
func (s *Station) Agree(ctx context.Context, secret string) (key string, ends time.Time, err error) {
	id := ""
	err = s.forGuest(ctx, func(disk context.Context, now time.Time) (err error) {
		if id, key, ends, err = s.people.Agree(secret, now); err != nil {
			return err
		}
		return s.journal.PersonAgreed(disk, now, id)
	})
	return key, ends, err
}

// TellPlace implements guest.Station.
func (s *Station) TellPlace(key string, at whereabouts.Place) error {
	return s.people.Tell(key, at, s.wall())
}

// StopSharing implements guest.Station.
func (s *Station) StopSharing(ctx context.Context, secret string) error {
	return s.forGuest(ctx, func(disk context.Context, now time.Time) error {
		id, err := s.people.Stop(secret, now)
		if err != nil {
			return err
		}
		return s.journal.PersonEnded(disk, now, authority.Attribution{}, id, journal.EndedByPerson)
	})
}

// forGuest runs f in the station's own loop, for someone who has a link and no login.
func (s *Station) forGuest(ctx context.Context, f func(disk context.Context, now time.Time) error) error {
	return s.do(ctx, authority.SocketOwner(), f)
}

// EndOldLinks is for the door, which looks more often than the station tidies up.
func (s *Station) EndOldLinks(ctx context.Context) {
	if !s.people.AnyOver(s.wall()) {
		return
	}
	err := s.do(ctx, authority.SocketOwner(), func(disk context.Context, _ time.Time) error { return s.endOldLinks(disk) })
	if err != nil && ctx.Err() == nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "end a link whose time is over", Err: err})
	}
}
