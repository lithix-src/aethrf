package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/radios"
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
		now, changed := old.replace(next, w.now)
		if !changed {
			return nil
		}
		if err := w.exec(setMetaSQL, keyAntenna, marshal(now)); err != nil {
			return err
		}
		return w.event("antenna.changed", ref{who: by, radio: radios.Main}, now.about())
	})
}

// replace returns what is connected once someone names next, and whether that is news.
func (a Antenna) replace(next finder.Antenna, now int64) (Antenna, bool) {
	if a.Name == next.Name {
		now = a.SinceMS
		if next.Kind == "" {
			next.Kind = a.Kind
		}
	}
	return Antenna{next, true, now}, !a.Named || a.Antenna != next
}

// about is what an event says of it.
func (a Antenna) about() map[string]any {
	out := map[string]any{"name": a.Name}
	if a.Kind != "" {
		out["kind"] = a.Kind
	}
	if a.ToHz != 0 {
		out["from_hz"], out["to_hz"] = a.FromHz, a.ToHz
	}
	return out
}

// Look is the newest observation of one range.
type Look struct {
	ObservationID string
	At            int64 // When it ended.
	FromHz, ToHz  int64
	ProfileID     string
}

// Looks returns the newest look at each range that a sweep covered, among the records that count.
func (r *Reader) Looks(ctx context.Context, since []Since) ([]Look, error) {
	which, args := counts(since)
	// With MAX, SQLite takes the other columns from the same row.
	found, _, err := list(ctx, r.db, `SELECT id, MAX(ended_at), profile_id, json_extract(profile_json, '$.spectrum_sweep.start_hz') AS low,
		json_extract(profile_json, '$.spectrum_sweep.stop_hz') AS high
		FROM observations WHERE `+which+` AND examined = 1 AND low IS NOT NULL GROUP BY low, high, profile_id LIMIT ?`,
		args, 1000, func(rows *sql.Rows) (l Look, err error) {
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

// Heard finds the newest signals in each range, among the records that count. Most ranges have none,
// so it goes through the signals once for all of them, and stops if it has found something for each.
func (r *Reader) Heard(ctx context.Context, since []Since, ranges [][2]int64) ([]Heard, error) {
	which, args := counts(since)
	rows, err := r.db.QueryContext(ctx, `SELECT id, ended_at, hz, above_db FROM observations JOIN signals ON observation_seq = seq
		WHERE `+which+` AND NOT `+ownLine+` ORDER BY started_at DESC, seq DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out, left, last := make([]Heard, len(ranges)), len(ranges), ""
	for rows.Next() {
		var id string
		var at, hz int64
		var above float64
		if err := rows.Scan(&id, &at, &hz, &above); err != nil {
			return nil, err
		}
		if id != last && left == 0 {
			break
		}
		last = id
		for i, in := range ranges {
			h := &out[i]
			if hz < in[0] || hz >= in[1] || h.N > 0 && h.ObservationID != id {
				continue
			}
			if h.N == 0 {
				left--
			}
			if h.N++; h.N == 1 || above > h.AboveDB {
				h.ObservationID, h.At, h.StrongestHz, h.AboveDB = id, at, hz, above
			}
		}
	}
	return out, rows.Err()
}
