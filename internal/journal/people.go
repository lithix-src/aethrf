package journal

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Names, numbers and places of people are never in the journal: see internal/whereabouts.

// Why someone does not share any more.
const (
	EndedByPerson = "stopped"
	EndedByOwner  = "ended_by_owner"
	EndedByTime   = "time_over"
)

// PersonAsked notes that a link was made.
func (j *Journal) PersonAsked(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.people(ctx, now, "people.asked", by, map[string]any{"person_id": id})
}

// PersonAgreed notes that someone agreed on their own phone.
func (j *Journal) PersonAgreed(ctx context.Context, now time.Time, id string) error {
	return j.people(ctx, now, "people.agreed", authority.Attribution{}, map[string]any{"person_id": id})
}

// PersonEnded notes that a link leads nowhere any more.
func (j *Journal) PersonEnded(ctx context.Context, now time.Time, by authority.Attribution, id, reason string) error {
	return j.people(ctx, now, "people.ended", by, map[string]any{"person_id": id, "reason": reason})
}

func (j *Journal) people(ctx context.Context, now time.Time, kind string, by authority.Attribution, data map[string]any) error {
	return j.write(ctx, now, func(w writer) error { return w.event(kind, ref{who: by}, data) })
}

// NewPersonID names someone in a way that says nothing about them.
func NewPersonID() string { return newID("per") }
