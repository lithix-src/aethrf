package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/limits"
)

// Limits are those in force. Whatever has begun keeps the ones it began with.
func (s *Station) Limits() limits.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.live.limits
}

func (s *Station) loadLimits(ctx context.Context) error {
	in, err := s.journal.Reader().Limits(ctx, s.opts.Config.LimitSettings())
	if err != nil {
		return err
	}
	if wrong := in.Check(); wrong != nil {
		// Another version of the station may allow less than the one that stored them.
		s.log.Warn("the limits that an owner chose are not allowed any more, so those of the configuration hold", "err", wrong)
		in = s.opts.Config.LimitSettings()
	}
	s.applyLimits(in)
	return nil
}

func (s *Station) applyLimits(in limits.Settings) {
	s.update(func(l *liveState) { l.limits = in })
	s.models.Limit(in)
}

// SetLimits implements api.Control.
func (s *Station) SetLimits(ctx context.Context, p authority.Principal, to limits.Settings) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.SetLimits(disk, now, p.Attribution, s.opts.Config.LimitSettings(), to); err != nil {
			return err
		}
		s.applyLimits(to)
		return nil
	})
}
