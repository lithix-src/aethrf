package station

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

// Sources implements api.Source.
func (s *Station) Sources() []mesh.Source { return s.mesh.Sources(s.wall()) }

// owned says why p may not change a source, if so.
func (s *Station) owned(p authority.Principal, id string) error {
	one, known := s.mesh.Get(id)
	if !known {
		return journal.ErrNotFound
	}
	if !p.Owns(one.Owner) {
		return authority.Forbidden("this source belongs to another login")
	}
	return nil
}

// JoinMesh implements api.Control.
func (s *Station) JoinMesh(ctx context.Context, p authority.Principal, id, name, kind string, simulated bool) (out mesh.Source, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		err := s.owned(p, id)
		fresh := errors.Is(err, journal.ErrNotFound)
		if err != nil && !fresh {
			return err
		}
		if fresh && !p.Has(authority.Observe) && slices.ContainsFunc(s.mesh.Sources(now), func(one mesh.Source) bool { return p.Owns(one.Owner) }) {
			return authority.WrongState("a login that can only report is one device, and it takes part already")
		}
		madeUp := s.opts.Config.Mode == evidence.ModeSimulation
		if simulated && !madeUp {
			return authority.Invalid("this station is live, and takes no findings that are made up")
		}
		out, err = s.mesh.Join(now, id, name, kind, madeUp, p.Attribution)
		if errors.Is(err, mesh.ErrFull) {
			return authority.WrongState("as many sources as fit take part. End one first")
		}
		if err != nil || !fresh {
			return err
		}
		return s.journal.SourceJoined(disk, now, p.Attribution, id, kind)
	})
	return out, err
}

// ReportFindings implements api.Control. It starts nothing, and is in neither the journal nor the log.
func (s *Station) ReportFindings(ctx context.Context, p authority.Principal, id string, foundAt time.Time, place *whereabouts.Point, found []mesh.Finding) (out mesh.Source, err error) {
	err = s.do(ctx, p, func(_ context.Context, now time.Time) error {
		if err := s.owned(p, id); err != nil {
			return err
		}
		if !mesh.OnTime(now, foundAt) {
			return authority.Invalid("found_at must be in the last 24 hours, and not in the future")
		}
		if !s.reports.Take(p.ID(), now) {
			return errTooManyReports
		}
		out, err = s.mesh.Report(now, id, foundAt, place, found)
		return err
	})
	return out, err
}

// DescribeDevice implements api.Control.
func (s *Station) DescribeDevice(ctx context.Context, p authority.Principal, said mesh.Said) (asked mesh.Asked, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if !s.reports.Take(p.ID(), now) {
			return errTooManyReports
		}
		asked, err = s.journal.DeviceSaid(disk, now, p.ClientID, said)
		return err
	})
	return asked, err
}

// AskDevice implements api.Control.
func (s *Station) AskDevice(ctx context.Context, p authority.Principal, clientID string, asked mesh.Asked) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		c, err := s.journal.Reader().Client(disk, clientID)
		if err != nil {
			return err
		}
		if c.Revoked {
			return journal.ErrNotFound
		}
		return s.journal.AskDevice(disk, now, p.Attribution, clientID, asked)
	})
}

var errTooManyReports = &authority.Refusal{Code: "too_many_reports", Detail: "this login reports more than 60 times a minute. Wait a moment"}

// LeaveMesh implements api.Control.
func (s *Station) LeaveMesh(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.owned(p, id); err != nil {
			return err
		}
		if err := s.mesh.Leave(id); err != nil {
			return err
		}
		return s.journal.SourceLeft(disk, now, p.Attribution, id)
	})
}

// dropSourcesOf removes what a client and its agents reported.
func (s *Station) dropSourcesOf(ctx context.Context, now time.Time, by authority.Attribution, clientID string) (err error) {
	for _, one := range s.mesh.Sources(now) {
		if one.Owner.ClientID == clientID {
			err = errors.Join(err, s.mesh.Leave(one.ID), s.journal.SourceLeft(ctx, now, by, one.ID))
		}
	}
	return err
}

// forgetOldFindings removes what no source repeated for a week.
func (s *Station) forgetOldFindings(ctx context.Context) {
	now := s.wall()
	gone, err := s.mesh.Expire(now)
	for _, one := range gone {
		err = errors.Join(err, s.journal.SourceLeft(ctx, now, authority.Attribution{}, one.ID))
	}
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "forget findings that are too old", Err: err})
	}
}
