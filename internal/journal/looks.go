package journal

import (
	"context"
	"database/sql"
)

// LastLook is the newest observation of one range, with where its spectrum starts and ends.
type LastLook struct {
	Observation
	StartHz, StopHz int64
}

// mostLastLooks bounds how many ranges are read. A station has a few recipes.
const mostLastLooks = 200

// LastLooks returns the newest examined observation of each radio, recipe and range in a
// window, newest first.
func (r *Reader) LastLooks(ctx context.Context, from, to int64) ([]LastLook, error) {
	type span struct{ start, stop int64 }
	spans := map[int64]span{}
	var seqs []int64
	_, _, err := list(ctx, r.db, `SELECT seq, start_hz, stop_hz FROM (
			SELECT seq, started_at, start_hz, CAST(start_hz + bin_width_hz * length(data) AS INTEGER) AS stop_hz,
				ROW_NUMBER() OVER (PARTITION BY receiver_id, profile_id, start_hz, length(data) ORDER BY started_at DESC, seq DESC) AS nth
			FROM observations JOIN observation_spectra ON observation_id = id
			WHERE examined = 1 AND ended_at > ? AND started_at > ? AND started_at < ?)
		WHERE nth = 1 ORDER BY started_at DESC, seq DESC LIMIT ?`, []any{from, from - longestSession.Milliseconds(), to}, mostLastLooks, func(rows *sql.Rows) (seq int64, err error) {
		var s span
		err = rows.Scan(&seq, &s.start, &s.stop)
		spans[seq], seqs = s, append(seqs, seq)
		return seq, err
	})
	if err != nil || len(seqs) == 0 {
		return nil, err
	}
	found, _, err := list(ctx, r.db, `SELECT `+observationColumns+` FROM observations WHERE seq IN (SELECT value FROM json_each(?))
		ORDER BY started_at DESC, seq DESC LIMIT ?`, []any{marshal(seqs)}, len(seqs), func(rows *sql.Rows) (Observation, error) { return scanObservation(rows) })
	if err != nil {
		return nil, err
	}
	if err := r.attach(ctx, found); err != nil {
		return nil, err
	}
	out := make([]LastLook, 0, len(found))
	for _, o := range found {
		s := spans[o.Position.Seq]
		out = append(out, LastLook{o, s.start, s.stop})
	}
	return out, nil
}

// LastReading returns the newest observation in a window that listened for messages of a kind,
// or nil if none did.
func (r *Reader) LastReading(ctx context.Context, kind string, from, to int64) (*Observation, error) {
	found, _, err := list(ctx, r.db, `SELECT `+observationColumns+` FROM observations WHERE decoded_kind = ? AND ended_at > ? AND started_at > ? AND started_at < ?
		ORDER BY started_at DESC, seq DESC LIMIT ?`, []any{kind, from, from - longestSession.Milliseconds(), to}, 1, func(rows *sql.Rows) (Observation, error) { return scanObservation(rows) })
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}
