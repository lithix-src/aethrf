package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

// Heard finds the newest signals in a range, among the records that count.
func (r *Reader) Heard(ctx context.Context, since []Since, fromHz, toHz int64) (h Heard, err error) {
	which, args := counts(since)
	var seq int64
	err = r.db.QueryRowContext(ctx, `SELECT seq, id, ended_at FROM observations WHERE `+which+`
		AND EXISTS (SELECT 1 FROM signals WHERE observation_seq = seq AND hz >= ? AND hz < ? AND NOT `+ownLine+`)
		ORDER BY started_at DESC, seq DESC LIMIT 1`, append(args, fromHz, toHz)...).Scan(&seq, &h.ObservationID, &h.At)
	if errors.Is(err, sql.ErrNoRows) {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	return h, r.db.QueryRowContext(ctx, `SELECT COUNT(*), hz, MAX(above_db) FROM signals WHERE observation_seq = ? AND hz >= ? AND hz < ? AND NOT `+ownLine,
		seq, fromHz, toHz).Scan(&h.N, &h.StrongestHz, &h.AboveDB)
}
