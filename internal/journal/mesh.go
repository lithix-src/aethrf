package journal

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// What sources find is never in the journal: see internal/mesh.

// SourceJoined notes that a source takes part.
func (j *Journal) SourceJoined(ctx context.Context, now time.Time, by authority.Attribution, id, kind string) error {
	return j.write(ctx, now, func(w writer) error {
		return w.event("source.joined", ref{who: by}, map[string]any{"source_id": id, "kind": kind})
	})
}

// SourceLeft notes that a source and all that it reported is gone. by is nobody if it was silent for too long.
func (j *Journal) SourceLeft(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		reason := "requested"
		if by == (authority.Attribution{}) {
			reason = "too_old"
		}
		return w.event("source.left", ref{who: by}, map[string]any{"source_id": id, "reason": reason})
	})
}
