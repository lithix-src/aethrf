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
	Capture       evidence.Capture
}

// Spectra lists the retained spectra of one profile, newest first, and whether there are
// more.
func (r *Reader) Spectra(ctx context.Context, f ObservationFilter, p Page) ([]TimedSpectrum, bool, error) {
	w := f.where(p)
	return list(ctx, r.db, `SELECT seq, id, started_at, ended_at, lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, config_source, capture,
			start_hz, bin_width_hz, offset_db, scale_db, data
		FROM observations JOIN observation_spectra ON observation_id = id`+w.String()+` ORDER BY started_at DESC, seq DESC LIMIT ?`,
		w.args, p.Limit, func(rows *sql.Rows) (TimedSpectrum, error) {
			var s TimedSpectrum
			g := &s.Gains
			err := rows.Scan(&s.Position.Seq, &s.ObservationID, &s.StartedAt, &s.EndedAt, &g.LNAGainDB, &g.VGAGainDB, &g.AmpEnabled, &g.BiasTeeEnabled,
				&s.ConfigSource, &s.Capture, &s.StartHz, &s.BinWidthHz, &s.OffsetDB, &s.ScaleDB, &s.Data)
			s.Position.Time = s.StartedAt
			return s, err
		})
}

// recentRuns bounds how far back LastRun looks.
const recentRuns = 500

// LastRun returns how long the receiver was in use for the last observation with these
// settings, or 0 if there is no recent one. Gains do not matter, but the amplifier and the
// bias-tee cost an extra sweep, and are close enough.
func (r *Reader) LastRun(ctx context.Context, p profile.Profile) (time.Duration, error) {
	var ms int64
	var s profile.Sweep
	seconds := 0
	if p.Sweep != nil {
		s = *p.Sweep
	} else {
		seconds = p.Audio.Seconds
	}
	err := r.db.QueryRowContext(ctx, `SELECT j.ended_at - j.started_at FROM
			(SELECT * FROM observations WHERE profile_id = ? AND capture = 'scan' ORDER BY started_at DESC LIMIT ?) o JOIN jobs j ON j.id = o.job_id
		WHERE COALESCE(json_extract(profile_json, '$.broadcast_audio.seconds'), 0) = ?
			AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.start_hz'), 0) = ? AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.stop_hz'), 0) = ?
			AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.bin_width_hz'), 0) = ? AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.sweeps'), 0) = ?
		ORDER BY o.started_at DESC LIMIT 1`,
		p.ID, recentRuns, seconds, s.StartHz, s.StopHz, s.BinWidthHz, s.Sweeps).Scan(&ms)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return time.Duration(ms) * time.Millisecond, err
}
