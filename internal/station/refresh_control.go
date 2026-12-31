package station

import (
	"context"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/refresh"
)

// StartRefresh implements api.Control.
func (s *Station) StartRefresh(ctx context.Context, p authority.Principal, kinds []refresh.Kind, moved bool) (started bool, declined string, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if moved && !p.May(authority.ManageStation) {
			return authority.Forbidden("saying that the station moved takes manage, because it changes the lists for everyone")
		}
		next := s.newRound(now, kinds, &p)
		if !slices.ContainsFunc(next.Steps, func(o refresh.Step) bool { return o.State == refresh.Waiting || o.Reason != "forbidden" }) {
			return authority.Forbidden("this credential includes none of the recipes of a refresh")
		}
		if s.held {
			declined = "emergency_stop"
			return nil
		}
		if !slices.ContainsFunc(next.Steps, func(o refresh.Step) bool { return o.State == refresh.Waiting }) {
			declined = "adapter_unavailable"
			return nil
		}
		if moved {
			if err := s.moved(disk, p.Attribution, now, now); err != nil {
				return err
			}
		}
		if now := s.fresh.round; !now.Over() {
			if !now.Requested && p.GrantID == "" {
				now.TakeOver(next)
				s.fresh.by = p
			}
			s.showRefresh(s.wall())
			return nil
		}
		if p.GrantID != "" {
			g, err := s.journal.Reader().Grant(disk, p.GrantID)
			if err != nil {
				return err
			}
			if g.JobsUsed >= g.MaxJobs {
				return journal.ErrBudget
			}
		}
		s.fresh.round, s.fresh.by, started = next, p, true
		s.showRefresh(now)
		return nil
	})
	return started, declined, err
}

// StopRefresh implements api.Control.
func (s *Station) StopRefresh(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		r := s.fresh.round
		if r.Over() {
			return nil
		}
		if !p.Owns(r.Who) {
			return authority.Forbidden("this refresh belongs to someone else")
		}
		err := s.leaveRound(disk, now, "cancel_requested")
		s.showRefresh(now)
		return err
	})
}

// leaveRound ends the round in progress, with its step.
func (s *Station) leaveRound(ctx context.Context, now time.Time, reason string) error {
	if f := s.stepFlight(); f != nil {
		if err := s.journal.Withdraw(ctx, now, f.jobID, reason); err != nil {
			return err
		}
		s.reload(ctx)
	}
	s.endRound(now, reason)
	return nil
}

// SetRefresh implements api.Control.
func (s *Station) SetRefresh(ctx context.Context, p authority.Principal, every time.Duration) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.SetRefresh(disk, now, p.Attribution, s.opts.Config.Refresh.Every, every); err != nil {
			return err
		}
		s.fresh.every, s.fresh.notBefore, s.fresh.stale = every, time.Time{}, true
		if r := s.fresh.round; every == 0 && !r.Over() && !r.Requested {
			if err := s.leaveRound(disk, now, "cancel_requested"); err != nil {
				return err
			}
		}
		s.showRefresh(now)
		return nil
	})
}

// Moved says that the station is at another place since a moment, which may have passed. Nothing older counts
// as arriving here any more, and it looks at everything soon. An earlier or the same moment changes nothing.
func (s *Station) Moved(ctx context.Context, p authority.Principal, since time.Time) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error { return s.moved(disk, p.Attribution, now, since) })
}

func (s *Station) moved(ctx context.Context, by authority.Attribution, now, since time.Time) error {
	if since.After(now) {
		since = now
	}
	last, err := s.journal.Reader().MovedAt(ctx)
	if err != nil || since.UnixMilli() <= last {
		return err
	}
	if err := s.journal.Moved(ctx, now, by, since); err != nil {
		return err
	}
	s.update(func(l *liveState) { l.movedMS = since.UnixMilli() })
	if err := s.leavePlace(ctx, now, since, by); err != nil {
		return err
	}
	if !s.fresh.round.Over() {
		if err := s.leaveRound(ctx, now, refresh.MovedOn); err != nil {
			return err
		}
	}
	s.fresh.stale, s.fresh.notBefore = true, time.Time{}
	return nil
}
