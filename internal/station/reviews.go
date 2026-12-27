package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// PutReview implements api.Control.
func (s *Station) PutReview(ctx context.Context, p authority.Principal, v journal.Review) (out journal.Review, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) (err error) {
		out, err = s.journal.PutReview(disk, now, p.Attribution, v)
		return err
	})
	return out, err
}

// RemoveReviews implements api.Control.
func (s *Station) RemoveReviews(ctx context.Context, p authority.Principal, observationID, highlightID string, all []journal.Review) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.RemoveReviews(disk, now, p.Attribution, observationID, highlightID, all)
	})
}
