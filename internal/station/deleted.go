package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// DeleteRecording implements api.Control.
func (s *Station) DeleteRecording(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.DeleteSound(disk, now, p.Attribution, id)
	})
}

// DeleteVideo implements api.Control.
func (s *Station) DeleteVideo(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.DeleteVideo(disk, now, p.Attribution, id)
	})
}
