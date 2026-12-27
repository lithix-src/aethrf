package journal

import (
	"context"
	"database/sql"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// ReviewReach is how far apart two records can be for a review of one to hold for the other.
const ReviewReach = 7 * 24 * time.Hour

// Review says that someone looked at a highlight.
type Review struct {
	ObservationID string
	HighlightID   string
	Kind          string
	Subject       string // What it was about, besides a frequency.
	FrequencyHz   int64
	Note          string
	ReviewedAt    int64
}

// Reviews returns those that were made on a record or on others of the same recipe near it in
// time: its own first, and then the latest.
func (r *Reader) Reviews(ctx context.Context, o Observation) ([]Review, error) {
	reach := ReviewReach.Milliseconds()
	out, _, err := list(ctx, r.db, `SELECT observation_id, highlight_id, kind, subject, frequency_hz, note, reviewed_at
		FROM reviews JOIN observations ON id = observation_id
		WHERE profile_id = (SELECT profile_id FROM observations WHERE id = ?) AND started_at BETWEEN ? AND ?
		ORDER BY observation_id = ? DESC, reviewed_at DESC, observation_id, highlight_id LIMIT ?`,
		[]any{o.ID, o.StartedAt - reach, o.StartedAt + reach, o.ID}, math.MaxInt32, func(rows *sql.Rows) (v Review, err error) {
			return v, rows.Scan(&v.ObservationID, &v.HighlightID, &v.Kind, &v.Subject, &v.FrequencyHz, &v.Note, &v.ReviewedAt)
		})
	return out, err
}

// PutReview keeps a review, in place of an earlier one of the same highlight. The event about
// it does not hold the note.
func (j *Journal) PutReview(ctx context.Context, now time.Time, by authority.Attribution, v Review) (Review, error) {
	v.ReviewedAt = now.UnixMilli()
	return v, j.write(ctx, now, func(w writer) error {
		// Retention may have removed the record since it was read.
		n, err := w.changed(`INSERT INTO reviews (observation_id, highlight_id, kind, subject, frequency_hz, note, reviewed_at)
			SELECT id, ?, ?, ?, ?, ?, ? FROM observations WHERE id = ?
			ON CONFLICT DO UPDATE SET note = excluded.note, reviewed_at = excluded.reviewed_at`,
			v.HighlightID, v.Kind, v.Subject, v.FrequencyHz, v.Note, w.now, v.ObservationID)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return w.event("highlight.reviewed", ref{observation: v.ObservationID, who: by}, map[string]any{"highlight_id": v.HighlightID, "kind": v.Kind})
	})
}

// RemoveReviews takes back the reviews that hold for one highlight of a record.
func (j *Journal) RemoveReviews(ctx context.Context, now time.Time, by authority.Attribution, observationID, highlightID string, all []Review) error {
	return j.write(ctx, now, func(w writer) error {
		removed := int64(0)
		for _, v := range all {
			n, err := w.changed(`DELETE FROM reviews WHERE observation_id = ? AND highlight_id = ?`, v.ObservationID, v.HighlightID)
			if err != nil {
				return err
			}
			removed += n
		}
		if removed == 0 {
			return ErrNotFound
		}
		return w.event("highlight.review_removed", ref{observation: observationID, who: by}, map[string]any{"highlight_id": highlightID})
	})
}
