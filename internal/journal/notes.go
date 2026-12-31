package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// MostNotes is how many one holder can have.
const MostNotes = 50

// ErrManyNotes means that a holder has as many notes as they can.
var ErrManyNotes = errors.New("there are as many notes as there can be")

// Note is what a person asked the local agent to remember. It is no evidence.
type Note struct {
	ID, Text             string
	CreatedAt, ChangedAt int64
}

// Holder is whose notes someone has. All owners share theirs, because one owner has several devices.
func Holder(p authority.Principal) string {
	if p.Kind == authority.Owner {
		return authority.SocketClientID
	}
	return p.ClientID
}

func notesOf(ctx context.Context, q querier, holder string) ([]Note, error) {
	out, _, err := list(ctx, q, `SELECT id, text, created_at, changed_at FROM notes WHERE holder = ? ORDER BY changed_at DESC, rowid DESC LIMIT ?`,
		[]any{holder}, MostNotes, func(rows *sql.Rows) (n Note, err error) {
			return n, rows.Scan(&n.ID, &n.Text, &n.CreatedAt, &n.ChangedAt)
		})
	return out, err
}

// Notes returns those of a holder, last changed first.
func (r *Reader) Notes(ctx context.Context, holder string) ([]Note, error) {
	return notesOf(ctx, r.db, holder)
}

// PutNote keeps a text. If the same words are there already, it returns that note and added is false.
func (j *Journal) PutNote(ctx context.Context, now time.Time, holder, text string) (n Note, added bool, err error) {
	err = j.write(ctx, now, func(w writer) error {
		all, err := notesOf(ctx, w.tx, holder)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(all, func(one Note) bool { return strings.EqualFold(one.Text, text) }); i >= 0 {
			n = all[i]
			return nil
		}
		if len(all) >= MostNotes {
			return ErrManyNotes
		}
		n, added = Note{newID("note"), text, w.now, w.now}, true
		return w.exec(`INSERT INTO notes (id, holder, text, created_at, changed_at) VALUES (?, ?, ?, ?, ?)`, n.ID, holder, n.Text, n.CreatedAt, n.ChangedAt)
	})
	return n, added, err
}

// ChangeNote corrects the text of a note.
func (j *Journal) ChangeNote(ctx context.Context, now time.Time, holder, id, text string) (n Note, err error) {
	err = j.write(ctx, now, func(w writer) error {
		return missing(w.tx.QueryRowContext(ctx, `UPDATE notes SET text = ?, changed_at = ? WHERE id = ? AND holder = ? RETURNING id, text, created_at, changed_at`,
			text, w.now, id, holder).Scan(&n.ID, &n.Text, &n.CreatedAt, &n.ChangedAt))
	})
	return n, err
}

// RemoveNote deletes a note for good.
func (j *Journal) RemoveNote(ctx context.Context, now time.Time, holder, id string) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM notes WHERE id = ? AND holder = ?`, id, holder)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		return err
	})
}

// RemoveNotes deletes all notes of a holder for good.
func (j *Journal) RemoveNotes(ctx context.Context, now time.Time, holder string) error {
	return j.write(ctx, now, func(w writer) error { return w.exec(`DELETE FROM notes WHERE holder = ?`, holder) })
}

// Earlier returns the newest discussions of a holder that have ended, with their bodies, but for one.
func (r *Reader) Earlier(ctx context.Context, holder, except string, limit int) ([]Discussion, error) {
	out, _, err := list(ctx, r.db, `SELECT id, updated_at, body_json FROM discussions
		WHERE (client_id = ?1 OR ?1 = '`+authority.SocketClientID+`' AND client_id IN (SELECT id FROM clients WHERE kind = 'owner'))
		AND id <> ?2 AND state <> 'answering' ORDER BY updated_at DESC, rowid DESC LIMIT ?3`,
		[]any{holder, except}, limit, func(rows *sql.Rows) (d Discussion, err error) {
			return d, rows.Scan(&d.ID, &d.UpdatedAt, &d.Body)
		})
	return out, err
}

// EventsOf returns the newest events of some types since a time, newest first. It is only for types that
// every observer sees, and leaves out who caused them.
func (r *Reader) EventsOf(ctx context.Context, since int64, limit int, types ...string) ([]Event, error) {
	raw, err := json.Marshal(types)
	if err != nil {
		return nil, err
	}
	out, _, err := list(ctx, r.db, `SELECT type, occurred_at, data FROM events WHERE type IN (SELECT value FROM json_each(?)) AND occurred_at > ?
		ORDER BY occurred_at DESC, seq DESC LIMIT ?`, []any{string(raw), since}, limit, func(rows *sql.Rows) (e Event, err error) {
		var data string
		err = rows.Scan(&e.Type, &e.OccurredAt, &data)
		e.Data = json.RawMessage(data)
		return e, err
	})
	return out, err
}

// HeardOf sums up all looks for one kind of sender since a time.
type HeardOf struct {
	Looks, With, Most int   // With counts the looks in which someone was heard, and Most is the most in one.
	LastLook, LastAt  int64 // When the newest look ended, and the newest one in which someone was heard.
}

// HeardSince counts them for each kind.
func (r *Reader) HeardSince(ctx context.Context, kind string, since int64) (h HeardOf, err error) {
	err = r.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(decoded_count > 0), 0), COALESCE(MAX(decoded_count), 0),
		COALESCE(MAX(ended_at), 0), COALESCE(MAX(CASE WHEN decoded_count > 0 THEN ended_at END), 0)
		FROM observations WHERE decoded_kind = ? AND started_at > ?`, kind, since).Scan(&h.Looks, &h.With, &h.Most, &h.LastLook, &h.LastAt)
	return h, err
}
