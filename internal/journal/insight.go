package journal

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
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
	return list(ctx, r.db, `SELECT seq, id, started_at, ended_at, lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, tuner_gain_tenths, config_source, capture,
			start_hz, bin_width_hz, offset_db, scale_db, data
		FROM observations JOIN observation_spectra ON observation_id = id`+w.String()+` ORDER BY started_at DESC, seq DESC LIMIT ?`,
		w.args, p.Limit, func(rows *sql.Rows) (TimedSpectrum, error) {
			var s TimedSpectrum
			g := &s.Gains
			err := rows.Scan(&s.Position.Seq, &s.ObservationID, &s.StartedAt, &s.EndedAt, &g.LNAGainDB, &g.VGAGainDB, &g.AmpEnabled, &g.BiasTeeEnabled, scanTuner{g},
				&s.ConfigSource, &s.Capture, &s.StartHz, &s.BinWidthHz, &s.OffsetDB, &s.ScaleDB, &s.Data)
			s.Position.Time = s.StartedAt
			return s, err
		})
}

// Alike returns the scans before o that were made like it: the same recipe, range, bins,
// gains and board. They are the newest ones, oldest first, and have been examined.
func (r *Reader) Alike(ctx context.Context, o Observation, s evidence.Spectrum, since int64, limit int) ([]Observation, []evidence.Spectrum, error) {
	type pair struct {
		o Observation
		s evidence.Spectrum
	}
	g := o.Gains
	found, _, err := list(ctx, r.db, `SELECT seq, id, hardware_serial, profile_json, started_at, ended_at, COALESCE(averaged_sweeps, 0),
			start_hz, bin_width_hz, offset_db, scale_db, data
		FROM observations JOIN observation_spectra ON observation_id = id
		WHERE profile_id = (SELECT profile_id FROM observations WHERE id = ?) AND (started_at, seq) < (?, ?) AND started_at >= ? AND capture = 'scan' AND examined = 1
			AND hardware_serial = ? AND lna_gain_db = ? AND vga_gain_db = ? AND amp_enabled = ? AND bias_tee_enabled = ? AND tuner_gain_tenths IS ?
			AND start_hz = ? AND abs(bin_width_hz - ?) < 0.001 AND length(data) = ?
		ORDER BY started_at DESC, seq DESC LIMIT ?`,
		[]any{o.ID, o.StartedAt, o.Position.Seq, since, o.HardwareSerial, g.LNAGainDB, g.VGAGainDB, g.AmpEnabled, g.BiasTeeEnabled, tunerGain(g), s.StartHz, s.BinWidthHz, len(s.Data)},
		limit, func(rows *sql.Rows) (p pair, err error) {
			var recipe string
			err = rows.Scan(&p.o.Position.Seq, &p.o.ID, &p.o.HardwareSerial, &recipe, &p.o.StartedAt, &p.o.EndedAt, &p.o.Sweeps,
				&p.s.StartHz, &p.s.BinWidthHz, &p.s.OffsetDB, &p.s.ScaleDB, &p.s.Data)
			p.o.Gains, p.o.Profile = g, []byte(recipe)
			return p, err
		})
	if err != nil {
		return nil, nil, err
	}
	about, power := make([]Observation, len(found)), make([]evidence.Spectrum, len(found))
	bySeq, seqs := map[int64]*Observation{}, []int64{}
	for i, p := range found {
		at := len(found) - 1 - i
		about[at], power[at] = p.o, p.s
		bySeq[p.o.Position.Seq], seqs = &about[at], append(seqs, p.o.Position.Seq)
	}
	return about, power, r.attachSignals(ctx, bySeq, seqs)
}

// recentRuns bounds how far back LastRun looks.
const recentRuns = 500

// LastRun returns how long the receiver was in use for the last observation with these
// settings, or 0 if there is no recent one. Gains do not matter, but the amplifier and the
// bias-tee cost an extra sweep, and are close enough.
func (r *Reader) LastRun(ctx context.Context, p profile.Profile, kind radios.Kind) (time.Duration, error) {
	var ms int64
	var s profile.Sweep
	seconds := p.Seconds()
	if p.Sweep != nil {
		s = *p.Sweep
	}
	err := r.db.QueryRowContext(ctx, `SELECT j.ended_at - j.started_at FROM
			(SELECT * FROM observations WHERE profile_id = ? AND receiver_kind = ? AND capture = 'scan' ORDER BY started_at DESC LIMIT ?) o JOIN jobs j ON j.id = o.job_id
		WHERE COALESCE(json_extract(profile_json, '$.broadcast_audio.seconds'), json_extract(profile_json, '$.broadcast_tv.seconds'), json_extract(profile_json, '$.iss_sstv.seconds'), json_extract(profile_json, '$.aviation_adsb.seconds'), json_extract(profile_json, '$.maritime_ais.seconds'),
				json_extract(profile_json, '$.ism_sensors.seconds'), 0) = ?
			AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.start_hz'), 0) = ? AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.stop_hz'), 0) = ?
			AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.bin_width_hz'), 0) = ? AND COALESCE(json_extract(profile_json, '$.spectrum_sweep.sweeps'), 0) = ?
		ORDER BY o.started_at DESC LIMIT 1`,
		p.ID, kind, recentRuns, seconds, s.StartHz, s.StopHz, s.BinWidthHz, s.Sweeps).Scan(&ms)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return time.Duration(ms) * time.Millisecond, err
}
