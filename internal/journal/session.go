package journal

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"
)

// Reasons for offline time and interrupted jobs.
const (
	PlannedShutdown   = "planned_shutdown"
	UncleanShutdown   = "unclean_shutdown"
	TimeDiscontinuity = "time_discontinuity"
	clockRegressed    = "clock_regressed"
)

// Begin starts a session. It first settles whatever the previous session left behind:
// it interrupts its running jobs, closes its open fault, and records the gap from its
// last proof of life until now. It returns the end of that gap, or the zero time.
func (j *Journal) Begin(ctx context.Context, now time.Time, version string) (time.Time, error) {
	offlineUntil := time.Time{}
	err := j.write(ctx, now, func(w writer) error {
		var id, seen int64
		var ended sql.NullInt64
		var reason sql.NullString
		err := w.tx.QueryRowContext(ctx, `SELECT id, last_seen_at, ended_at, end_reason FROM station_sessions ORDER BY id DESC LIMIT 1`).
			Scan(&id, &seen, &ended, &reason)
		switch {
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return err
		default:
			last, why := ended.Int64, reason.String
			if !ended.Valid {
				last, why = seen, UncleanShutdown
				if err := w.settle(id, last, why); err != nil {
					return err
				}
			}
			switch {
			case w.now < last:
				if err := w.event("clock.regressed", ref{}, map[string]any{"before": Stamp(last), "after": Stamp(w.now)}); err != nil {
					return err
				}
			case w.now > last:
				if err := w.gap(last, why); err != nil {
					return err
				}
				offlineUntil = now
			}
		}
		return j.insertSession(w, version)
	})
	return offlineUntil, err
}

func (j *Journal) insertSession(w writer, version string) error {
	err := w.tx.QueryRowContext(w.ctx, `INSERT INTO station_sessions (started_at, last_seen_at, version) VALUES (?, ?, ?) RETURNING id`,
		w.now, w.now, version).Scan(&j.session)
	if err != nil {
		return err
	}
	err = w.exec(`INSERT INTO station_meta (key, value) VALUES ('first_started_at', ?)
		ON CONFLICT DO UPDATE SET value = excluded.value WHERE CAST(excluded.value AS INTEGER) < CAST(value AS INTEGER)`, itoa(w.now))
	if err != nil {
		return err
	}
	return w.event("station.started", ref{}, map[string]any{"version": version, "mode": j.mode})
}

// settle ends a session at a known time and leaves nothing of it open.
func (w writer) settle(session, at int64, reason string) error {
	cut, _, err := list(w.ctx, w.tx, `SELECT id, COALESCE(duty_id, '') FROM jobs WHERE state IN ('running', 'stopping') LIMIT ?`, nil, math.MaxInt32,
		func(rows *sql.Rows) (r ref, err error) { return r, rows.Scan(&r.job, &r.duty) })
	if err != nil {
		return err
	}
	for _, r := range cut {
		if err := w.exec(`UPDATE jobs SET state = 'interrupted', reason = ?, ended_at = MAX(started_at, ?) WHERE id = ?`, reason, at, r.job); err != nil {
			return err
		}
		if err := w.event("job.interrupted", r, map[string]any{"reason": reason}); err != nil {
			return err
		}
	}
	if err := w.closeFault(at); err != nil {
		return err
	}
	return w.exec(`UPDATE station_sessions SET ended_at = ?, end_reason = ? WHERE id = ?`, at, reason, session)
}

func (w writer) gap(from int64, reason string) error {
	err := w.exec(`INSERT INTO coverage_intervals (state, reason, started_at, ended_at) VALUES ('station_offline', ?, ?, ?)`,
		reason, from, w.now)
	if err != nil {
		return err
	}
	return w.event("coverage.gap", ref{}, map[string]any{"reason": reason, "from": Stamp(from), "to": Stamp(w.now)})
}

// End closes the session on a clean shutdown.
func (j *Journal) End(ctx context.Context, now time.Time) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.settle(j.session, w.now, PlannedShutdown); err != nil {
			return err
		}
		return w.event("station.stopped", ref{}, map[string]any{})
	})
}

// Heartbeat records that the station is alive at now.
func (j *Journal) Heartbeat(ctx context.Context, now time.Time) error {
	return j.write(ctx, now, func(writer) error { return nil })
}

// Discontinuity records that the wall clock passed from since to now without the
// station running: the host slept, the process was frozen, or the clock was set.
func (j *Journal) Discontinuity(ctx context.Context, since, now time.Time) error {
	return j.write(ctx, now, func(w writer) error { return w.gap(since.UnixMilli(), TimeDiscontinuity) })
}

// Regressed starts a new session after the wall clock went back. Rows from before and
// after may now overlap, and the length of the step is not an outage.
func (j *Journal) Regressed(ctx context.Context, before, now time.Time, version string) error {
	return j.write(ctx, now, func(w writer) error {
		// A fault that is still open goes on in the new session.
		if err := w.exec(`CREATE TEMP TABLE IF NOT EXISTS open_fault AS SELECT state, reason, detail, duty_id FROM coverage_intervals WHERE ended_at IS NULL`); err != nil {
			return err
		}
		if err := w.closeFault(before.UnixMilli()); err != nil {
			return err
		}
		if err := w.exec(`INSERT INTO coverage_intervals (state, reason, detail, duty_id, started_at) SELECT state, reason, detail, duty_id, ? FROM open_fault`, w.now); err != nil {
			return err
		}
		if err := w.exec(`DROP TABLE open_fault`); err != nil {
			return err
		}
		if err := w.exec(`UPDATE station_sessions SET ended_at = ?, end_reason = ? WHERE id = ?`, before.UnixMilli(), clockRegressed, j.session); err != nil {
			return err
		}
		if err := w.event("clock.regressed", ref{}, map[string]any{"before": Stamp(before.UnixMilli()), "after": Stamp(w.now)}); err != nil {
			return err
		}
		return j.insertSession(w, version)
	})
}

// SessionID names the current session.
func (j *Journal) SessionID() string { return "ses_" + itoa(j.session) }
