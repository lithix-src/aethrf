package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Decoded sums up what a decoder read for an observation.
type Decoded struct {
	Kind      string `json:"kind"`
	Messages  int    `json:"messages"`
	Count     int    `json:"count"` // Senders that are listed.
	HeardOnce int    `json:"heard_once"`
	// Groups counts sensors, remotes and others. Nil for anything but devices.
	Groups map[string]int `json:"groups,omitempty"`
}

func (w writer) decoded(seq int64, d evidence.Decoded) error {
	items := make([]any, 0, d.Count())
	for _, a := range d.Aircraft {
		items = append(items, a)
	}
	for _, s := range d.Ships {
		items = append(items, s)
	}
	for _, one := range d.Devices {
		items = append(items, one)
	}
	for i, one := range items {
		if err := w.exec(`INSERT INTO decoded_items (observation_seq, place, data) VALUES (?, ?, ?)`, seq, i, marshal(one)); err != nil {
			return err
		}
	}
	return nil
}

// DecodedItems returns what each sender in a record said, last heard first. It is
// ErrNotFound for a record that was not made to read messages of that kind.
func (r *Reader) DecodedItems(ctx context.Context, id, kind string) ([]json.RawMessage, error) {
	var seq int64
	err := r.db.QueryRowContext(ctx, `SELECT seq FROM observations WHERE id = ? AND decoded_kind = ?`, id, kind).Scan(&seq)
	if err != nil {
		return nil, missing(err)
	}
	const all = 1_000_000 // A decoder lists far fewer.
	out, _, err := list(ctx, r.db, `SELECT data FROM decoded_items WHERE observation_seq = ? ORDER BY place LIMIT ?`, []any{seq}, all,
		func(rows *sql.Rows) (json.RawMessage, error) {
			var s string
			err := rows.Scan(&s)
			return json.RawMessage(s), err
		})
	return out, err
}

// Reading is a record that was made to read messages.
type Reading struct {
	ObservationID string
	At            int64 // When it ended.
	Count         int
}

// Readings returns the newest record of a kind among those that count, and the newest one that has
// something in it. Either is empty if there is none. For devices, which are read on several
// frequencies, only the records of that one count.
func (r *Reader) Readings(ctx context.Context, kind string, frequencyHz int64, since []Since) (newest, full Reading, err error) {
	which, args := counts(since)
	for _, q := range []struct {
		least int
		into  *Reading
	}{{0, &newest}, {1, &full}} {
		found, _, err := list(ctx, r.db, `SELECT id, ended_at, decoded_count FROM observations
			WHERE decoded_kind = ? AND `+which+` AND decoded_count >= ?
				AND COALESCE(json_extract(profile_json, '$.ism_sensors.frequency_hz'), 0) = ? ORDER BY started_at DESC, seq DESC LIMIT ?`,
			slices.Concat([]any{kind}, args, []any{q.least, frequencyHz}), 1, func(rows *sql.Rows) (one Reading, err error) {
				return one, rows.Scan(&one.ObservationID, &one.At, &one.Count)
			})
		if err != nil {
			return newest, full, err
		}
		if len(found) > 0 {
			*q.into = found[0]
		}
	}
	return newest, full, nil
}
