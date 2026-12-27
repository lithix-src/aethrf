package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/finder"
)

const keyAntenna = "antenna"

// Antenna is what is connected, as far as anyone said.
type Antenna struct {
	finder.Antenna
	// Named is false while the station only assumes the usual one.
	Named bool `json:"named"`
	// SinceMS is when it replaced another one, or 0.
	SinceMS int64 `json:"since_ms"`
}

// Antenna returns the antenna in force.
func (r *Reader) Antenna(ctx context.Context) (Antenna, error) { return antenna(ctx, r.db) }

func antenna(ctx context.Context, q rowQuerier) (Antenna, error) {
	raw, err := text(ctx, q, keyAntenna)
	if err != nil || raw == "" {
		return Antenna{Antenna: finder.UsualAntenna}, err
	}
	var a Antenna
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return a, err
	}
	if a.Name == finder.UsualAntenna.Name && a.Kind == "" {
		a.Kind = finder.UsualAntenna.Kind // It was named before kinds existed.
	}
	return a, nil
}

// SetAntenna notes which antenna is connected from now on. The same name means the
// same antenna, confirmed or described better, and casts no doubt on what it received so far.
func (j *Journal) SetAntenna(ctx context.Context, now time.Time, by authority.Attribution, next finder.Antenna) error {
	return j.write(ctx, now, func(w writer) error {
		old, err := antenna(ctx, w.tx)
		if err != nil {
			return err
		}
		since := now.UnixMilli()
		if old.Name == next.Name {
			since = old.SinceMS
			if next.Kind == "" {
				next.Kind = old.Kind
			}
		}
		if old.Named && old.Antenna == next {
			return nil
		}
		if err := w.exec(setMetaSQL, keyAntenna, marshal(Antenna{next, true, since})); err != nil {
			return err
		}
		about := map[string]any{"name": next.Name}
		if next.Kind != "" {
			about["kind"] = next.Kind
		}
		if next.ToHz != 0 {
			about["from_hz"], about["to_hz"] = next.FromHz, next.ToHz
		}
		return w.event("antenna.changed", ref{who: by}, about)
	})
}

// Look is the newest observation of one range.
type Look struct {
	ObservationID string
	At            int64 // When it ended.
	FromHz, ToHz  int64
	ProfileID     string
}

// Looks returns the newest look at each range that a sweep covered since a time.
func (r *Reader) Looks(ctx context.Context, sinceMS int64) ([]Look, error) {
	// With MAX, SQLite takes the other columns from the same row.
	found, _, err := list(ctx, r.db, `SELECT id, MAX(ended_at), profile_id, json_extract(profile_json, '$.spectrum_sweep.start_hz') AS low,
		json_extract(profile_json, '$.spectrum_sweep.stop_hz') AS high
		FROM observations WHERE started_at >= ? AND examined = 1 AND low IS NOT NULL GROUP BY low, high, profile_id LIMIT ?`,
		[]any{sinceMS}, 1000, func(rows *sql.Rows) (l Look, err error) {
			return l, rows.Scan(&l.ObservationID, &l.At, &l.ProfileID, &l.FromHz, &l.ToHz)
		})
	return found, err
}

// Heard is the newest observation with signals in a range, or nothing if N is 0.
type Heard struct {
	ObservationID string
	At            int64
	N             int
	StrongestHz   int64
	AboveDB       float64
}

// Heard finds the newest signals in a range since a time.
func (r *Reader) Heard(ctx context.Context, sinceMS, fromHz, toHz int64) (h Heard, err error) {
	var seq int64
	err = r.db.QueryRowContext(ctx, `SELECT seq, id, ended_at FROM observations WHERE started_at >= ?
		AND EXISTS (SELECT 1 FROM signals WHERE observation_seq = seq AND hz >= ? AND hz < ? AND NOT `+ownLine+`)
		ORDER BY started_at DESC, seq DESC LIMIT 1`, sinceMS, fromHz, toHz).Scan(&seq, &h.ObservationID, &h.At)
	if errors.Is(err, sql.ErrNoRows) {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	return h, r.db.QueryRowContext(ctx, `SELECT COUNT(*), hz, MAX(above_db) FROM signals WHERE observation_seq = ? AND hz >= ? AND hz < ? AND NOT `+ownLine,
		seq, fromHz, toHz).Scan(&h.N, &h.StrongestHz, &h.AboveDB)
}
