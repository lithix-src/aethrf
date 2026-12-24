package journal

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// TimedSpectrum is a spectrum with what is needed to draw it in a waterfall.
type TimedSpectrum struct {
	evidence.Spectrum
	Position      Position
	ObservationID string
	StartedAt     int64
	EndedAt       int64
	Gains         profile.Gains
	ConfigSource  evidence.ConfigSource
}

// Spectra lists the retained spectra of one profile, newest first, and whether there are
// more.
func (r *Reader) Spectra(ctx context.Context, f ObservationFilter, p Page) ([]TimedSpectrum, bool, error) {
	w := f.where(p)
	return list(ctx, r.db, `SELECT seq, id, started_at, ended_at, lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, config_source,
			start_hz, bin_width_hz, offset_db, scale_db, data
		FROM observations JOIN observation_spectra ON observation_id = id`+w.String()+` ORDER BY started_at DESC, seq DESC LIMIT ?`,
		w.args, p.Limit, func(rows *sql.Rows) (TimedSpectrum, error) {
			var s TimedSpectrum
			g := &s.Gains
			err := rows.Scan(&s.Position.Seq, &s.ObservationID, &s.StartedAt, &s.EndedAt, &g.LNAGainDB, &g.VGAGainDB, &g.AmpEnabled, &g.BiasTeeEnabled,
				&s.ConfigSource, &s.StartHz, &s.BinWidthHz, &s.OffsetDB, &s.ScaleDB, &s.Data)
			s.Position.Time = s.StartedAt
			return s, err
		})
}

// recentRuns bounds how far back LastRun looks.
const recentRuns = 500

// LastRun returns how long the receiver was in use for the last observation with these
// settings, or 0 if there is no recent one. Gains do not matter, but the amplifier and the
// bias-tee cost an extra sweep, and are close enough.
func (r *Reader) LastRun(ctx context.Context, id string, s profile.Sweep) (time.Duration, error) {
	var ms int64
	err := r.db.QueryRowContext(ctx, `SELECT j.ended_at - j.started_at FROM
			(SELECT * FROM observations WHERE profile_id = ? ORDER BY started_at DESC LIMIT ?) o JOIN jobs j ON j.id = o.job_id
		WHERE json_extract(profile_json, '$.spectrum_sweep.start_hz') = ? AND json_extract(profile_json, '$.spectrum_sweep.stop_hz') = ?
			AND json_extract(profile_json, '$.spectrum_sweep.bin_width_hz') = ? AND json_extract(profile_json, '$.spectrum_sweep.sweeps') = ?
		ORDER BY o.started_at DESC LIMIT 1`,
		id, recentRuns, s.StartHz, s.StopHz, s.BinWidthHz, s.Sweeps).Scan(&ms)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return time.Duration(ms) * time.Millisecond, err
}
