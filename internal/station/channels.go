package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/channels"
)

// KeepChannel implements api.Control.
func (s *Station) KeepChannel(ctx context.Context, p authority.Principal, c channels.Kept) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.KeepChannel(disk, now, p.Attribution, c)
	})
}

// ForgetChannel implements api.Control.
func (s *Station) ForgetChannel(ctx context.Context, p authority.Principal, hz int64) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.ForgetChannel(disk, now, p.Attribution, hz)
	})
}
