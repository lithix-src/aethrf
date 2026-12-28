package journal

import (
	"context"
	"database/sql"
	"math"
	"time"
)

// Discussion is a conversation with a model. Body belongs to internal/discuss, and is empty
// in a list.
type Discussion struct {
	ID, ClientID, Connection, ObservationID, First, State string

	Questions            int
	CreatedAt, UpdatedAt int64
	Body                 []byte
	// Of a list only: what it is about, as JSON, and where it is in the list.
	About    []byte
	Position Position
}

const discussionColumns = `id, client_id, connection, observation_id, first_question, state, questions, created_at, updated_at`

// NewDiscussionID names a discussion before it is stored.
func NewDiscussionID() string { return newID("dis") }

// PutDiscussion creates or replaces a discussion. There is no event about it, because every
// observer sees events. A request with a key is remembered with it.
func (j *Journal) PutDiscussion(ctx context.Context, now time.Time, q Request, d Discussion) error {
	return j.write(ctx, now, func(w writer) error {
		if q.Key != "" {
			if err := w.remember(q, d.ID); err != nil {
				return err
			}
		}
		return w.exec(`INSERT INTO discussions (`+discussionColumns+`, body_json) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET connection = excluded.connection, state = excluded.state, questions = excluded.questions, updated_at = excluded.updated_at,
			body_json = excluded.body_json`,
			d.ID, d.ClientID, d.Connection, d.ObservationID, d.First, d.State, d.Questions, d.CreatedAt, d.UpdatedAt, string(d.Body))
	})
}

// RemoveDiscussion deletes a discussion for good.
func (j *Journal) RemoveDiscussion(ctx context.Context, now time.Time, id string) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM discussions WHERE id = ?`, id)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		return err
	})
}

// Discussion returns one discussion.
func (r *Reader) Discussion(ctx context.Context, id string) (d Discussion, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT `+discussionColumns+`, body_json FROM discussions WHERE id = ?`, id).Scan(
		&d.ID, &d.ClientID, &d.Connection, &d.ObservationID, &d.First, &d.State, &d.Questions, &d.CreatedAt, &d.UpdatedAt, &d.Body)
	return d, missing(err)
}

// DiscussionQuery selects discussions. An empty field selects all.
type DiscussionQuery struct{ ClientID, ObservationID, State string }

// Discussions lists discussions without their bodies, last changed first.
func (r *Reader) Discussions(ctx context.Context, q DiscussionQuery, page Page) ([]Discussion, bool, error) {
	before := Position{Time: math.MaxInt64, Seq: math.MaxInt64}
	if page.Before != nil {
		before = *page.Before
	}
	return list(ctx, r.db, `SELECT `+discussionColumns+`, json_extract(body_json, '$.about'), rowid FROM discussions
		WHERE (?1 = '' OR client_id = ?1) AND (?2 = '' OR observation_id = ?2) AND (?3 = '' OR state = ?3)
		AND (updated_at, rowid) < (?4, ?5) ORDER BY updated_at DESC, rowid DESC LIMIT ?6`,
		[]any{q.ClientID, q.ObservationID, q.State, before.Time, before.Seq}, page.Limit, func(rows *sql.Rows) (d Discussion, err error) {
			err = rows.Scan(&d.ID, &d.ClientID, &d.Connection, &d.ObservationID, &d.First, &d.State, &d.Questions, &d.CreatedAt, &d.UpdatedAt, &d.About, &d.Position.Seq)
			d.Position.Time = d.UpdatedAt
			return d, err
		})
}
