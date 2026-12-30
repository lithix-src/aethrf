package journal

import (
	"context"
	"database/sql"
)

// Duty is one stored standing duty.
type Duty struct {
	ID             string
	ProfileID      string
	CadenceMS      int64
	Source         string
	State          string
	NextDueAt      int64
	LastObservedAt *int64
	ReceiverID     string // The radio that someone chose. Empty means that nobody did.
}

// Duties lists every duty, active ones first.
func (r *Reader) Duties(ctx context.Context) ([]Duty, error) {
	out, _, err := list(ctx, r.db, `SELECT id, profile_id, cadence_ms, source, state, next_due_at, last_observed_at, COALESCE(receiver_id, '') FROM duties ORDER BY state, id LIMIT ?`,
		nil, 1_000_000, func(rows *sql.Rows) (Duty, error) {
			var d Duty
			err := rows.Scan(&d.ID, &d.ProfileID, &d.CadenceMS, &d.Source, &d.State, &d.NextDueAt, &d.LastObservedAt, &d.ReceiverID)
			return d, err
		})
	return out, err
}
