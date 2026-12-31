package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// Place implements api.Source.
func (s *Station) Place() (whereabouts.Place, bool) { return s.place.Get(s.wall()) }

// PlaceKnown implements discuss.Station.
func (s *Station) PlaceKnown() bool { _, known := s.Place(); return known }

// SharePlace implements api.Control. Following someone is one event, and none has the place.
func (s *Station) SharePlace(ctx context.Context, p authority.Principal, at whereabouts.Place) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		before, known := s.place.Get(now)
		at.SharedAt, at.SharedBy = now, p.ClientID
		if err := s.place.Set(at); err != nil {
			return err
		}
		if known && before.SharedBy == at.SharedBy {
			return nil
		}
		return s.journal.PlaceShared(disk, now, p.Attribution)
	})
}

// ForgetPlace implements api.Control.
func (s *Station) ForgetPlace(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		was, err := s.place.Forget()
		if err != nil || !was {
			return err
		}
		return s.journal.PlaceForgotten(disk, now, p.Attribution)
	})
}

// forgetOldPlace removes one that nobody renewed.
func (s *Station) forgetOldPlace(ctx context.Context) {
	now := s.wall()
	was, err := s.place.Expire(now)
	if err == nil && was {
		err = s.journal.PlaceForgotten(ctx, now, authority.Attribution{})
	}
	if err == nil {
		err = s.endOldLinks(ctx)
	}
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "forget a place that is too old", Err: err})
	}
}

// StationPlace implements api.Source.
func (s *Station) StationPlace() (whereabouts.Place, bool) { return s.stands.Get(s.wall()) }

// PlaceStation implements api.Control. The place is in no event.
func (s *Station) PlaceStation(ctx context.Context, p authority.Principal, at whereabouts.Place) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		at.SharedAt, at.SharedBy = now, p.ClientID
		if err := s.stands.Set(at); err != nil {
			return err
		}
		return s.journal.StationPlaced(disk, now, p.Attribution)
	})
}

// UnplaceStation implements api.Control.
func (s *Station) UnplaceStation(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.unplace(disk, now, p.Attribution, "requested")
	})
}

// leavePlace forgets where the station was before it moved.
func (s *Station) leavePlace(ctx context.Context, now, since time.Time, by authority.Attribution) error {
	if at, known := s.stands.Get(now); !known || at.SharedAt.After(since) {
		return nil
	}
	return s.unplace(ctx, now, by, "moved")
}

func (s *Station) unplace(ctx context.Context, now time.Time, by authority.Attribution, reason string) error {
	was, err := s.stands.Forget()
	if err != nil || !was {
		return err
	}
	return s.journal.StationUnplaced(ctx, now, by, reason)
}
