package station

import (
	"context"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/phones"
)

// Phones implements api.Source.
func (s *Station) Phones() *phones.Store { return s.phones }

// OwnPhones implements discuss.Phones.
func (s *Station) OwnPhones(ctx context.Context) ([]discuss.OwnPhone, error) {
	clients, err := s.journal.Reader().Clients(ctx)
	if err != nil {
		return nil, err
	}
	known, err := s.journal.Reader().LoginDevices(ctx)
	if err != nil {
		return nil, err
	}
	var out []discuss.OwnPhone
	for _, c := range clients {
		if d := known[c.ID]; !c.Revoked && len(d.Said.Offers) > 0 {
			one := discuss.OwnPhone{ID: c.ID, Name: c.Name, Offers: d.Said.Offers, Trusted: d.Trusted}
			for _, from := range s.Sources() {
				if from.Owner.ClientID == c.ID && from.LastReportAt.After(one.ReportedAt) {
					one.ReportedAt = from.LastReportAt
				}
			}
			out = append(out, one)
		}
	}
	return out, nil
}

// toPhone is do with what is known about the device of a login that still works.
func (s *Station) toPhone(ctx context.Context, p authority.Principal, id string, f func(disk context.Context, now time.Time, d journal.LoginDevice) error) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		c, err := s.journal.Reader().Client(disk, id)
		if err != nil {
			return err
		}
		if c.Revoked {
			return journal.ErrNotFound
		}
		d, err := s.journal.Reader().LoginDevice(disk, id)
		if err != nil {
			return err
		}
		s.forgetOldRequests(disk, now) // First, so that the end of an old search is noted before what follows.
		return refused(f(disk, now, d))
	})
}

// refused turns what a store of phones says into what a caller is told.
func refused(err error) error {
	if why, is := phones.Invalid(err); is {
		return authority.Invalid(why)
	}
	if errors.Is(err, phones.ErrUnknown) {
		return journal.ErrNotFound
	}
	if errors.Is(err, phones.ErrTooSoon) {
		return &authority.Refusal{Code: "too_many_reports", Detail: phones.ErrTooSoon.Error()}
	}
	for _, why := range []error{phones.ErrOver, phones.ErrNotOffered, phones.ErrPaused, phones.ErrBusy, phones.ErrBlind, phones.ErrTrust, phones.ErrBattery} {
		if errors.Is(err, why) {
			return authority.WrongState(why.Error())
		}
	}
	return err
}

// TrustDevice implements api.Control.
func (s *Station) TrustDevice(ctx context.Context, p authority.Principal, id string, trusted bool) error {
	return s.toPhone(ctx, p, id, func(disk context.Context, now time.Time, d journal.LoginDevice) error {
		if d.Trusted == trusted {
			return nil
		}
		if err := s.journal.TrustDevice(disk, now, p.Attribution, id, trusted); err != nil || trusted {
			return err
		}
		searched, err := s.phones.Untrust(now, id)
		return errors.Join(err, s.searchOver(disk, now, p.Attribution, id, searched))
	})
}

// searchOver notes that a search ended, if one did.
func (s *Station) searchOver(disk context.Context, now time.Time, by authority.Attribution, id string, ended bool) error {
	if !ended {
		return nil
	}
	return s.journal.DeviceSearched(disk, now, by, id, false)
}

// AskPhone implements api.Control.
func (s *Station) AskPhone(ctx context.Context, p authority.Principal, id string, w phones.Want) (r phones.Request, fresh bool, err error) {
	who := "owner"
	if p.AgentID != "" {
		who = "agent"
	}
	err = s.toPhone(ctx, p, id, func(_ context.Context, now time.Time, d journal.LoginDevice) error {
		r, fresh, err = s.phones.Ask(now, id, journal.NewRequestID(), who, w, d.Said, d.Asked, d.Trusted)
		return err
	})
	return r, fresh, err
}

// AnswerRequest implements api.Control. The phone answers for its own login.
func (s *Station) AnswerRequest(ctx context.Context, p authority.Principal, request string, a phones.Reply) (r phones.Request, err error) {
	err = s.toPhone(ctx, p, p.ClientID, func(disk context.Context, now time.Time, _ journal.LoginDevice) error {
		if !s.reports.Take(p.ID(), now) {
			return errTooManyReports
		}
		var ended bool
		r, ended, err = s.phones.Answer(now, p.ClientID, request, a)
		return errors.Join(err, s.searchOver(disk, now, p.Attribution, p.ClientID, ended))
	})
	return r, err
}

var errRootOff = authority.WrongState("a phone can be looked for only while root is on, because only root may see where it is. Turn root on first")

// KeepLastPlace implements api.Control. Whoever sends it cannot read it.
func (s *Station) KeepLastPlace(ctx context.Context, p authority.Principal, at phones.Fix) (kept phones.Kept, err error) {
	err = s.toPhone(ctx, p, p.ClientID, func(_ context.Context, now time.Time, d journal.LoginDevice) error {
		if !s.reports.Take(p.ID(), now) {
			return errTooManyReports
		}
		if !s.root.On() {
			return errRootOff
		}
		kept, err = s.phones.KeepLast(now, p.ClientID, at, d.Said, d.Trusted)
		return err
	})
	return kept, err
}

// SearchPhone implements api.Control.
func (s *Station) SearchPhone(ctx context.Context, p authority.Principal, id string, ring bool) error {
	return s.toPhone(ctx, p, id, func(disk context.Context, now time.Time, d journal.LoginDevice) error {
		if !s.root.On() {
			return errRootOff
		}
		began, err := s.phones.Search(now, id, journal.NewRequestID(), ring, d.Said, d.Trusted)
		if err != nil || !began {
			return err
		}
		return s.journal.DeviceSearched(disk, now, p.Attribution, id, true)
	})
}

// EndSearch implements api.Control.
func (s *Station) EndSearch(ctx context.Context, p authority.Principal, id string) error {
	return s.toPhone(ctx, p, id, func(disk context.Context, now time.Time, _ journal.LoginDevice) error {
		ended, err := s.phones.EndSearch(now, id)
		return errors.Join(err, s.searchOver(disk, now, p.Attribution, id, ended))
	})
}

// endSearches ends all of them, and forgets every exact place.
func (s *Station) endSearches(disk context.Context, now time.Time, by authority.Attribution) (err error) {
	for _, id := range s.phones.IDs() {
		ended, e := s.phones.EndSearch(now, id)
		err = errors.Join(err, e, s.searchOver(disk, now, by, id, ended))
	}
	return err
}

// forgetOldRequests removes requests and exact places that are too old.
func (s *Station) forgetOldRequests(ctx context.Context, now time.Time) {
	over, err := s.phones.Expire(now)
	for _, id := range over {
		err = errors.Join(err, s.searchOver(ctx, now, authority.Attribution{}, id, true))
	}
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "forget what phones were asked for", Err: err})
	}
}
