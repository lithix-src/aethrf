package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
)

// many stands for the spectrum of a listening session, which averages thousands of blocks.
const many = 1000

// Averaged says how many sweeps a spectrum averages, which decides how noisy it is.
func Averaged(p profile.Profile, sweeps int) int {
	switch {
	case p.Sweep == nil:
		return many
	case sweeps > 0:
		return sweeps
	}
	return p.Sweep.Sweeps
}

func (w writer) signals(seq int64, s evidence.Spectrum, sweeps int) error {
	for _, f := range signals.Find(s, sweeps) {
		if err := w.exec(`INSERT INTO signals (observation_seq, hz, level_db, above_db) VALUES (?, ?, ?, ?)`, seq, f.Hz, f.LevelDB, f.AboveDB); err != nil {
			return err
		}
	}
	return w.exec(`UPDATE observations SET examined = 1 WHERE seq = ?`, seq)
}

const examineBatch = 50

// Examine looks for signals in the newest spectra that were stored before the station did
// that, and reports whether there are more.
func (j *Journal) Examine(ctx context.Context, now time.Time) (more bool, err error) {
	type old struct {
		seq     int64
		s       evidence.Spectrum
		sweeps  int
		profile string
	}
	found, more, err := list(ctx, j.reader.db, `SELECT seq, COALESCE(averaged_sweeps, 0), profile_json, start_hz, bin_width_hz, offset_db, scale_db, data
		FROM observations JOIN observation_spectra ON observation_id = id
		WHERE examined = 0 AND spectrum_state = 'available' ORDER BY seq DESC LIMIT ?`, nil, examineBatch, func(rows *sql.Rows) (o old, err error) {
		return o, rows.Scan(&o.seq, &o.sweeps, &o.profile, &o.s.StartHz, &o.s.BinWidthHz, &o.s.OffsetDB, &o.s.ScaleDB, &o.s.Data)
	})
	if err != nil || len(found) == 0 {
		return false, err
	}
	return more, j.write(ctx, now, func(w writer) error {
		for _, o := range found {
			var p profile.Profile
			if err := json.Unmarshal([]byte(o.profile), &p); err != nil {
				return err
			}
			if err := w.signals(o.seq, o.s, Averaged(p, o.sweeps)); err != nil {
				return err
			}
		}
		return nil
	})
}

// attachSignals adds the signals to a page of observations.
func (r *Reader) attachSignals(ctx context.Context, bySeq map[int64]*Observation, seqs []int64) error {
	rows, err := r.db.QueryContext(ctx, `SELECT observation_seq, hz, level_db, above_db FROM signals
		WHERE observation_seq IN (SELECT value FROM json_each(?)) ORDER BY observation_seq, hz`, marshal(seqs))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var seq int64
		var s signals.Signal
		if err := rows.Scan(&seq, &s.Hz, &s.LevelDB, &s.AboveDB); err != nil {
			return err
		}
		bySeq[seq].Signals = append(bySeq[seq].Signals, s)
	}
	return rows.Err()
}

// attach completes a page of observations.
func (r *Reader) attach(ctx context.Context, page []Observation) error {
	byID, bySeq, ids, seqs := map[string]*Observation{}, map[int64]*Observation{}, []string{}, []int64{}
	for i := range page {
		o := &page[i]
		byID[o.ID], bySeq[o.Position.Seq] = o, o
		ids, seqs = append(ids, o.ID), append(seqs, o.Position.Seq)
	}
	if err := r.attachRecordings(ctx, byID, ids); err != nil {
		return err
	}
	return r.attachSignals(ctx, bySeq, seqs)
}

// ofType keeps observations with a signal of a type, or with sound from one. The type
// follows from the frequency.
func (w *where) ofType(t bands.Type) {
	ranges := bands.Ranges(t)
	if t == bands.Unknown {
		ranges = bands.Plan
	}
	conds, args := []string{}, []any{}
	for _, b := range ranges {
		conds = append(conds, "f >= ? AND f < ?")
		args = append(args, b.FromHz, b.ToHz)
	}
	in := "(" + strings.Join(conds, " OR ") + ")"
	if t == bands.Unknown {
		in = "NOT " + in
	}
	w.heard(in, args...)
}

func (w *where) inRange(fromHz, toHz int64) { w.heard("f >= ? AND f < ?", fromHz, toHz) }

// heard keeps observations with a signal or sound whose frequency, f, meets a condition.
func (w *where) heard(cond string, args ...any) {
	w.add(`EXISTS (SELECT 1 FROM (SELECT hz AS f FROM signals WHERE observation_seq = observations.seq
		UNION ALL SELECT frequency_hz FROM recordings WHERE observation_id = observations.id) WHERE `+cond+`)`, args...)
}
