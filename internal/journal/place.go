package journal

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// The place itself is never in the journal: see internal/whereabouts.

// PlaceShared notes that someone began to say where we are.
func (j *Journal) PlaceShared(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		return w.event("place.shared", ref{who: by}, map[string]any{})
	})
}

// StationPlaced notes that someone said where the station is. Never where.
func (j *Journal) StationPlaced(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		return w.event("place.station_set", ref{who: by}, map[string]any{})
	})
}

// StationUnplaced notes that it is not known any more: someone asked for that, or the station moved.
func (j *Journal) StationUnplaced(ctx context.Context, now time.Time, by authority.Attribution, reason string) error {
	return j.write(ctx, now, func(w writer) error {
		return w.event("place.station_forgotten", ref{who: by}, map[string]any{"reason": reason})
	})
}

// PlaceForgotten notes that it is not known any more. by is nobody if it was too old.
func (j *Journal) PlaceForgotten(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		reason := "requested"
		if by == (authority.Attribution{}) {
			reason = "too_old"
		}
		return w.event("place.forgotten", ref{who: by}, map[string]any{"reason": reason})
	})
}
