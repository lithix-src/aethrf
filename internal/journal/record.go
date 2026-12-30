package journal

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// SyncDuties makes the active config duties match cfg and returns when each is next
// due. History of removed duties stays. Duties managed through the API are left alone.
func (j *Journal) SyncDuties(ctx context.Context, now time.Time, cfg []config.Duty) (map[string]time.Time, error) {
	due := map[string]time.Time{}
	err := j.write(ctx, now, func(w writer) error {
		keep := map[string]bool{}
		for _, d := range cfg {
			keep[d.ID] = true
			next, err := w.syncDuty(d, "config", configFile)
			if err != nil {
				return err
			}
			due[d.ID] = time.UnixMilli(next)
		}
		active, _, err := list(ctx, w.tx, `SELECT id, profile_id, cadence_ms FROM duties WHERE source = 'config' AND state = 'active' ORDER BY id LIMIT ?`, nil, math.MaxInt32,
			func(rows *sql.Rows) (config.Duty, error) {
				var d config.Duty
				var ms int64
				err := rows.Scan(&d.ID, &d.ProfileID, &ms)
				d.Cadence = time.Duration(ms) * time.Millisecond
				return d, err
			})
		if err != nil {
			return err
		}
		for _, d := range active {
			if keep[d.ID] {
				continue
			}
			if err := w.exec(`UPDATE duties SET state = 'retired' WHERE id = ?`, d.ID); err != nil {
				return err
			}
			if err := w.dutyEvent("duty.retired", d, configFile); err != nil {
				return err
			}
		}
		return nil
	})
	return due, err
}

// configFile attributes a change to nobody: it came from the config file.
var configFile = authority.Attribution{}

func (w writer) dutyEvent(kind string, d config.Duty, by authority.Attribution) error {
	return w.event(kind, ref{duty: d.ID, who: by}, map[string]any{"profile_id": d.ProfileID, "cadence_seconds": d.Cadence.Seconds()})
}

// syncDuty makes a duty active as d describes it, owned by the config or by the API.
func (w writer) syncDuty(d config.Duty, owner string, by authority.Attribution) (int64, error) {
	var profileID, state, source, radio string
	var cadence, next int64
	err := w.tx.QueryRowContext(w.ctx, `SELECT profile_id, cadence_ms, state, source, next_due_at, COALESCE(receiver_id, '') FROM duties WHERE id = ?`, d.ID).
		Scan(&profileID, &cadence, &state, &source, &next, &radio)
	if errors.Is(err, sql.ErrNoRows) {
		err := w.exec(`INSERT INTO duties (id, profile_id, cadence_ms, source, state, next_due_at, receiver_id) VALUES (?, ?, ?, ?, 'active', ?, ?)`,
			d.ID, d.ProfileID, d.Cadence.Milliseconds(), owner, w.now, null(d.ReceiverID))
		if err != nil {
			return 0, err
		}
		return w.now, w.dutyEvent("duty.registered", d, by)
	}
	if err != nil {
		return 0, err
	}
	if state == "retired" {
		next = w.now // Coming back is a fresh start, not a run of missed slots.
	}
	if profileID == d.ProfileID && cadence == d.Cadence.Milliseconds() && state == "active" && source == owner && radio == d.ReceiverID {
		return next, nil
	}
	err = w.exec(`UPDATE duties SET profile_id = ?, cadence_ms = ?, source = ?, state = 'active', next_due_at = ?, receiver_id = ? WHERE id = ?`,
		d.ProfileID, d.Cadence.Milliseconds(), owner, next, null(d.ReceiverID), d.ID)
	if err != nil {
		return 0, err
	}
	return next, w.dutyEvent("duty.updated", d, by)
}

// Slot is one run of a standing duty.
type Slot struct {
	Duty         config.Duty
	ReceiverID   string // The radio that does it. Empty means main.
	ScheduledFor time.Time
	Next         time.Time
	Missed       int64
	MissedReason string
}

// closeLeftovers ends a job that a failed write left open. A radio does one thing at a time, so
// whatever it still seems to do when the next one starts is over.
func (w writer) closeLeftovers(receiverID string) error {
	return w.exec(`UPDATE jobs SET state = CASE state WHEN 'stopping' THEN 'cancelled' ELSE 'failed' END,
		reason = COALESCE(reason, 'journal_write_failed'), ended_at = MAX(started_at, ?) WHERE state IN ('running', 'stopping') AND `+unfinished+` AND receiver_id = ?`, w.now, receiverID)
}

// StartJob records that the receiver is about to be used for a duty, before it is.
func (j *Journal) StartJob(ctx context.Context, now time.Time, s Slot) (string, error) {
	id, radio := newID("job"), cmp.Or(s.ReceiverID, radios.Main)
	err := j.write(ctx, now, func(w writer) error {
		if err := w.closeLeftovers(radio); err != nil {
			return err
		}
		if s.Missed > 0 {
			err := w.event("duty.slots_missed", ref{duty: s.Duty.ID}, map[string]any{
				"count": s.Missed, "reason": s.MissedReason,
				"first_slot": Stamp(s.ScheduledFor.Add(-time.Duration(s.Missed) * s.Duty.Cadence).UnixMilli()),
			})
			if err != nil {
				return err
			}
		}
		err := w.exec(`INSERT INTO jobs (id, kind, state, duty_id, profile_id, requested_at, scheduled_for, started_at, receiver_id) VALUES (?, 'standing_duty', 'running', ?, ?, ?, ?, ?, ?)`,
			id, s.Duty.ID, s.Duty.ProfileID, w.now, s.ScheduledFor.UnixMilli(), w.now, radio)
		if err != nil {
			return err
		}
		return w.exec(`UPDATE duties SET next_due_at = ? WHERE id = ?`, s.Next.UnixMilli(), s.Duty.ID)
	})
	return id, err
}

// Record stores evidence, marks its job done and ends any open fault, all at once.
func (j *Journal) Record(ctx context.Context, now time.Time, stationID, jobID, dutyID string, p profile.Profile, src evidence.ConfigSource, e evidence.Evidence) error {
	snapshot, err := json.Marshal(p)
	if err != nil {
		return err
	}
	id, state := newID("obs"), coverage.Observed
	if j.mode == evidence.ModeSimulation {
		state = coverage.Simulation
	}
	start, end := e.StartedAt.UnixMilli(), e.EndedAt.UnixMilli()
	var peakDB, peakHz, medianDB any
	if e.Summary != nil {
		peakDB, peakHz, medianDB = e.Summary.PeakDB, e.Summary.PeakHz, e.Summary.MedianDB
	}
	var sweeps any
	if e.Sweeps > 0 {
		sweeps = e.Sweeps
	}
	spectrum := "none"
	if e.Spectrum != nil {
		spectrum = "available"
	}
	var kind, messages, count, once any
	if d := e.Decoded; d != nil {
		kind, messages, count, once = p.Reads(), d.Messages, d.Count(), d.HeardOnce
	}
	var said any
	if e.StationText != nil {
		said = marshal(e.StationText)
	}
	var alerts any
	if e.Alerts != nil {
		alerts = marshal(e.Alerts)
	}
	var tv any
	if e.Television != nil {
		tv = marshal(e.Television)
	}
	g := e.AppliedGains
	return j.write(ctx, now, func(w writer) error {
		about, err := w.usedBy(jobID)
		if err != nil {
			return err
		}
		about.observation = id
		var seq int64
		err = w.tx.QueryRowContext(ctx, `INSERT INTO observations (id, job_id, duty_id, station_id, hardware_serial, mode, profile_id, profile_json,
				lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, tuner_gain_tenths, config_source, started_at, ended_at, recorded_at,
				peak_db, peak_hz, median_db, spectrum_state, capture, averaged_sweeps, dropouts,
				decoded_kind, decoded_messages, decoded_count, decoded_once,
				receiver_id, receiver_kind, station_text, television, alerts, reception_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, COALESCE((SELECT kind FROM receivers WHERE id = ?), 'hackrf'), ?, ?, ?, (SELECT reception_id FROM jobs WHERE id = ?)) RETURNING seq`,
			id, jobID, null(dutyID), stationID, e.HardwareSerial, e.Mode, p.ID, string(snapshot),
			g.LNAGainDB, g.VGAGainDB, g.AmpEnabled, g.BiasTeeEnabled, tunerGain(g), src, start, end, w.now,
			peakDB, peakHz, medianDB, spectrum, cmp.Or(e.Capture, evidence.Scan), sweeps, e.Dropouts,
			kind, messages, count, once, about.radio, about.radio, said, tv, alerts, jobID).Scan(&seq)
		if err != nil {
			return err
		}
		if s := e.Spectrum; s != nil {
			err := w.exec(`INSERT INTO observation_spectra (observation_id, start_hz, bin_width_hz, encoding, offset_db, scale_db, data) VALUES (?, ?, ?, ?, ?, ?, ?)`,
				id, s.StartHz, s.BinWidthHz, evidence.EncodingQ8, s.OffsetDB, s.ScaleDB, s.Data)
			if err != nil {
				return err
			}
			if err := w.signals(seq, *s, Averaged(p, e.Sweeps)); err != nil {
				return err
			}
		}
		if d := e.Decoded; d != nil {
			if err := w.decoded(seq, *d); err != nil {
				return err
			}
		}
		for _, r := range e.Recordings {
			if err := w.recording(id, r); err != nil {
				return err
			}
		}
		for _, v := range e.Videos {
			if err := w.video(id, v); err != nil {
				return err
			}
		}
		for _, p := range e.Pictures {
			if err := w.picture(id, p); err != nil {
				return err
			}
		}
		err = w.exec(`INSERT INTO coverage_intervals (state, duty_id, observation_id, started_at, ended_at, receiver_id) VALUES (?, ?, ?, ?, ?, ?)`,
			state, null(dutyID), id, start, end, about.radio)
		if err != nil {
			return err
		}
		if err := w.exec(`UPDATE jobs SET state = 'succeeded', reason = ?, observation_id = ?, ended_at = ? WHERE id = ?`, null(e.EndedBecause), id, w.now, jobID); err != nil {
			return err
		}
		if err := w.exec(`UPDATE duties SET last_observed_at = ? WHERE id = ?`, end, dutyID); err != nil {
			return err
		}
		n, err := w.closeFaultOf(about.radio, start)
		if err != nil {
			return err
		}
		if n > 0 {
			data := map[string]any{}
			var remote bool
			if err := w.tx.QueryRowContext(ctx, `SELECT receiver_kind = ? FROM observations WHERE seq = ?`, radios.RTLTCP, seq).Scan(&remote); err != nil {
				return err
			}
			if !remote { // Then it is an address, and no serial.
				data["hardware_serial"] = e.HardwareSerial
			}
			if err := w.event("receiver.recovered", about, data); err != nil {
				return err
			}
		}
		about.radio = "" // The record says it.
		return w.event("observation.recorded", about, map[string]any{"profile_id": p.ID})
	})
}

const closeFaultSQL = `UPDATE coverage_intervals SET ended_at = MAX(started_at, ?) WHERE ended_at IS NULL`

// closeFaults ends what is wrong with every radio.
func (w writer) closeFaults(at int64) error { return w.exec(closeFaultSQL, at) }

func (w writer) closeFaultOf(radio string, at int64) (int64, error) {
	return w.changed(closeFaultSQL+` AND receiver_id = ?`, at, radio)
}

// Fail ends a job with a receiver fault. The fault begins at since, the start of the
// failed attempt. An identical fault that is already open simply continues. A job that
// was told to stop ends as cancelled: the fault is the receiver's, not the job's.
func (j *Journal) Fail(ctx context.Context, now, since time.Time, jobID string, stopped bool, f *evidence.Fault) error {
	return j.write(ctx, now, func(w writer) error {
		end := func() error { return w.endJob(jobID, f.Reason, f.Detail) }
		if stopped {
			end = func() error { return w.endStopped(jobID, "", f.Detail) }
		}
		if err := end(); err != nil {
			return err
		}
		about, err := w.usedBy(jobID)
		if err != nil {
			return err
		}
		var same int
		err = w.tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM coverage_intervals WHERE ended_at IS NULL AND state = ? AND reason = ? AND receiver_id = ?`, f.Kind, f.Reason, about.radio).Scan(&same)
		if err != nil || same > 0 {
			return err
		}
		if _, err := w.closeFaultOf(about.radio, since.UnixMilli()); err != nil {
			return err
		}
		err = w.exec(`INSERT INTO coverage_intervals (state, reason, detail, started_at, receiver_id) VALUES (?, ?, ?, ?, ?)`,
			f.Kind, f.Reason, null(f.Detail), since.UnixMilli(), about.radio)
		if err != nil {
			return err
		}
		return w.event("receiver.fault", about, map[string]any{"state": f.Kind, "reason": f.Reason, "detail": f.Detail})
	})
}

// FailAlone ends one of several broadcasts that a radio receives. The radio goes on, so it has no fault.
func (j *Journal) FailAlone(ctx context.Context, now time.Time, jobID string, f *evidence.Fault) error {
	return j.write(ctx, now, func(w writer) error { return w.endJob(jobID, f.Reason, f.Detail) })
}

// endJob fails a job. Whoever commissioned it gets an event; a duty has its own.
func (w writer) endJob(id, reason, detail string) error {
	err := w.exec(`UPDATE jobs SET state = 'failed', reason = ?, detail = ?, ended_at = MAX(started_at, ?) WHERE id = ?`, reason, null(detail), w.now, id)
	if err != nil {
		return err
	}
	about, err := w.jobRef(id)
	if err != nil || about.duty != "" {
		return err
	}
	return w.event("job.failed", about, map[string]any{"reason": reason})
}

// Reject ends a job whose evidence is inconsistent. Nothing of the evidence is kept,
// and the receiver is not blamed.
func (j *Journal) Reject(ctx context.Context, now time.Time, jobID, detail string) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.endJob(jobID, "invalid_evidence", detail); err != nil {
			return err
		}
		about, err := w.jobRef(jobID)
		if err != nil {
			return err
		}
		return w.event("observation.rejected", about, map[string]any{"detail": detail})
	})
}

// Abandon ends a job whose evidence could not be written.
func (j *Journal) Abandon(ctx context.Context, now time.Time, jobID, detail string) error {
	return j.write(ctx, now, func(w writer) error { return w.endJob(jobID, "journal_write_failed", detail) })
}
