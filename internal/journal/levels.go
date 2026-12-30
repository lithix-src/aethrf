package journal

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// Level is how strong a frequency was in one scan.
type Level struct {
	ObservationID string
	From, To      int64
	DB            float64 // NaN if it has no data there.
}

// Levels is how strong a frequency was over time, in scans that were made alike.
type Levels struct {
	ProfileID  string // Empty if nobody scanned it.
	ReceiverID string // The radio that made the scans.
	BinWidthHz float64
	Gains      profile.Gains
	Levels     []Level // Oldest first.
	LeftOut    int     // Scans of the frequency that were made otherwise.
	Unread     bool    // There were older ones like these, too many to read at once.
}

// mostLevels bounds how much is read at once. A scan every 30 seconds for a week is less.
const mostLevels = 25_000

const scansOf = ` FROM observations JOIN observation_spectra ON observation_id = id
	WHERE capture = 'scan' AND ended_at > ? AND started_at > ? AND started_at < ? AND start_hz <= ? AND start_hz + bin_width_hz * length(data) > ?`

// LevelsOf reads one frequency from the scans in a window that were made like the newest one
// of them. An empty profileID means any recipe.
func (r *Reader) LevelsOf(ctx context.Context, hz, from, to int64, profileID string) (l Levels, err error) {
	window := []any{from, from - longestSession.Milliseconds(), to, hz, hz}
	args, only := window, ""
	if profileID != "" {
		args, only = append(args[:5:5], profileID), " AND profile_id = ?"
	}
	var startHz, bins int64
	var serial string
	g := &l.Gains
	err = r.db.QueryRowContext(ctx, `SELECT profile_id, receiver_id, hardware_serial, lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, tuner_gain_tenths, start_hz, bin_width_hz, length(data)`+
		scansOf+only+` ORDER BY started_at DESC, seq DESC LIMIT 1`, args...).
		Scan(&l.ProfileID, &l.ReceiverID, &serial, &g.LNAGainDB, &g.VGAGainDB, &g.AmpEnabled, &g.BiasTeeEnabled, scanTuner{g}, &startHz, &l.BinWidthHz, &bins)
	if errors.Is(err, sql.ErrNoRows) {
		return l, nil
	}
	if err != nil {
		return l, err
	}
	at, reach := int64(float64(hz-startHz)/l.BinWidthHz), int64(changes.Reach(hz, l.BinWidthHz))
	first := max(0, at-reach)
	// Only these bins leave the disk. SQLite counts from 1.
	alike := scansOf + ` AND profile_id = ? AND hardware_serial = ?
			AND lna_gain_db = ? AND vga_gain_db = ? AND amp_enabled = ? AND bias_tee_enabled = ? AND tuner_gain_tenths IS ?
			AND start_hz = ? AND abs(bin_width_hz - ?) < 0.001 AND length(data) = ?`
	same := slices.Concat(window, []any{l.ProfileID, serial, g.LNAGainDB, g.VGAGainDB, g.AmpEnabled, g.BiasTeeEnabled, tunerGain(*g), startHz, l.BinWidthHz, bins})
	found, _, err := list(ctx, r.db, `SELECT id, started_at, ended_at, offset_db, scale_db, substr(data, ?, ?)`+alike+` ORDER BY started_at DESC, seq DESC LIMIT ?`,
		append([]any{first + 1, at + reach + 1 - first}, same...), mostLevels, func(rows *sql.Rows) (one Level, err error) {
			var s evidence.Spectrum
			err = rows.Scan(&one.ObservationID, &one.From, &one.To, &s.OffsetDB, &s.ScaleDB, &s.Data)
			_, _, one.DB = spectrum.Range(spectrum.Decode(s.OffsetDB, s.ScaleDB, s.Data))
			return one, err
		})
	if err != nil {
		return l, err
	}
	for i := len(found) - 1; i >= 0; i-- {
		if !math.IsNaN(found[i].DB) {
			l.Levels = append(l.Levels, found[i])
		}
	}
	all, like := 0, 0
	if err = r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+scansOf, window...).Scan(&all); err != nil {
		return l, err
	}
	err = r.db.QueryRowContext(ctx, `SELECT COUNT(*)`+alike, same...).Scan(&like)
	l.LeftOut, l.Unread = all-like, like > len(found)
	return l, err
}

// Covering returns the newest observations since a time that measured a frequency, whether
// or not their spectrum is still there.
func (r *Reader) Covering(ctx context.Context, hz, since int64, limit int) ([]Observation, error) {
	near := bands.DevicesWidthHz // What every recipe for one frequency receives at least.
	found, _, err := list(ctx, r.db, `SELECT `+observationColumns+` FROM observations WHERE started_at >= ? AND (
			COALESCE(json_extract(profile_json, '$.spectrum_sweep.start_hz') <= ? AND json_extract(profile_json, '$.spectrum_sweep.stop_hz') > ?, 0)
			OR abs(COALESCE(json_extract(profile_json, '$.broadcast_audio.frequency_hz'), json_extract(profile_json, '$.ism_sensors.frequency_hz'), -1000000000) - ?) <= ?
			OR EXISTS (SELECT 1 FROM observation_spectra WHERE observation_id = observations.id AND start_hz <= ? AND start_hz + bin_width_hz * length(data) > ?))
		ORDER BY started_at DESC, seq DESC LIMIT ?`,
		[]any{since, hz, hz, hz, near, hz, hz}, limit, func(rows *sql.Rows) (Observation, error) { return scanObservation(rows) })
	if err != nil {
		return nil, err
	}
	return found, r.attach(ctx, found)
}
