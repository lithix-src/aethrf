package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// unfinished is said beside a more exact condition, because SQLite uses the index of these few
// jobs only for a query that has the index's own words.
const unfinished = `state IN ('queued', 'running', 'stopping')`

// ErrBudget means a grant has no jobs left.
var ErrBudget = errors.New("the grant has no jobs left")

// Commission is a request for one observation.
type Commission struct {
	Request     Request
	Who         authority.Attribution
	ProfileID   string
	ParentJobID string
	// Depth is how many jobs in a row led to it, and InterpretationID what recommended it, if anything.
	Depth            int
	InterpretationID string
	Overrides        *profile.Overrides
	ReceiverID       string // Empty if any radio may do it.
	StartWithin      time.Duration
	RefreshID        string // Set for a step of a refresh.
	// Declined says why the job is refused. If it is set, the job is recorded as
	// declined, never queued, and uses no budget.
	Declined string
}

// Commission records a job, its idempotency key and its cost to the budget, at once.
func (j *Journal) Commission(ctx context.Context, now time.Time, c Commission) (string, error) {
	id := newID("job")
	err := j.write(ctx, now, func(w writer) error {
		state, kind, cost, ended, data := "queued", "job.queued", 1, any(nil), map[string]any{"profile_id": c.ProfileID}
		if c.Declined != "" {
			state, kind, cost, ended, data = "declined", "job.declined", 0, w.now, map[string]any{"reason": c.Declined}
		}
		if c.Who.GrantID != "" {
			n, err := w.changed(`UPDATE grants SET jobs_used = jobs_used + ? WHERE id = ? AND jobs_used < max_jobs`, cost, c.Who.GrantID)
			if err != nil {
				return err
			}
			if n == 0 {
				return ErrBudget
			}
		}
		var overrides any
		if c.Overrides != nil {
			overrides = marshal(c.Overrides)
		}
		err := w.exec(`INSERT INTO jobs (id, kind, state, profile_id, requested_at, waiting_since, start_by, ended_at, reason, overrides,
				receiver_id, parent_job_id, follow_up_depth, interpretation_id, client_id, grant_id, agent_id, team_id, run_id, refresh_id)
			VALUES (?, 'commissioned', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, state, c.ProfileID, w.now, w.now, now.Add(c.StartWithin).UnixMilli(), ended, null(c.Declined), overrides, null(c.ReceiverID), null(c.ParentJobID), c.Depth, null(c.InterpretationID),
			null(c.Who.ClientID), null(c.Who.GrantID), null(c.Who.AgentID), null(c.Who.TeamID), null(c.Who.RunID), null(c.RefreshID))
		if err != nil {
			return err
		}
		if c.Request.Key != "" { // A step has none, because the refresh can be repeated.
			if err := w.remember(c.Request, id); err != nil {
				return err
			}
		}
		return w.event(kind, ref{job: id, who: c.Who}, data)
	})
	return id, err
}

// Queued is a commissioned job that waits for the receiver.
type Queued struct {
	ID        string
	ProfileID string
	Overrides *profile.Overrides
	// ReceiverID is the only radio that may do it. Empty means any.
	ReceiverID string
	Who        authority.Attribution
	Since      time.Time
	StartBy    time.Time
	// Expires is when the permission behind the job ends. Zero means never.
	Expires time.Time
	// ByOwner is true if the owner asked for it directly, not through a grant.
	ByOwner bool
}

// Queue lists the waiting jobs, first in line first.
func (r *Reader) Queue(ctx context.Context) ([]Queued, error) {
	out, _, err := list(ctx, r.db, `SELECT j.id, j.profile_id, COALESCE(j.overrides, ''), COALESCE(j.receiver_id, ''), COALESCE(j.client_id, ''), COALESCE(j.grant_id, ''),
			j.waiting_since, j.start_by, COALESCE(g.expires_at, 0),
			j.grant_id IS NULL AND (j.client_id = '`+authority.SocketClientID+`' OR COALESCE(c.kind, '') = 'owner')
		FROM jobs AS j LEFT JOIN grants AS g ON g.id = j.grant_id LEFT JOIN clients AS c ON c.id = j.client_id
		WHERE j.state = 'queued' AND j.`+unfinished+` ORDER BY j.waiting_since, j.seq LIMIT ?`, nil, math.MaxInt32,
		func(rows *sql.Rows) (Queued, error) {
			var q Queued
			var overrides string
			var since, startBy, expires int64
			err := rows.Scan(&q.ID, &q.ProfileID, &overrides, &q.ReceiverID, &q.Who.ClientID, &q.Who.GrantID, &since, &startBy, &expires, &q.ByOwner)
			q.Since, q.StartBy = time.UnixMilli(since), time.UnixMilli(startBy)
			if expires != 0 {
				q.Expires = time.UnixMilli(expires)
			}
			if err == nil && overrides != "" {
				err = json.Unmarshal([]byte(overrides), &q.Overrides)
			}
			return q, err
		})
	return out, err
}

// StartQueued records that a radio is about to be used for a waiting job.
func (j *Journal) StartQueued(ctx context.Context, now time.Time, id, receiverID string) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.closeLeftovers(receiverID); err != nil {
			return err
		}
		n, err := w.changed(`UPDATE jobs SET state = 'running', started_at = ?, receiver_id = ? WHERE id = ? AND state = 'queued'`, w.now, receiverID, id)
		if err == nil && n == 0 {
			err = errors.New("the job is no longer waiting")
		}
		return err
	})
}

// Join records that a waiting job is about to be received together with others that a radio receives
// already. The first time, that gives the reception its ID, which all of them get.
func (j *Journal) Join(ctx context.Context, now time.Time, id, receiverID, receptionID string, others []string) (string, error) {
	if receptionID == "" {
		receptionID = newID("rcp")
	}
	return receptionID, j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`UPDATE jobs SET state = 'running', started_at = ?, receiver_id = ?, reception_id = ? WHERE id = ? AND state = 'queued'`, w.now, receiverID, receptionID, id)
		if err == nil && n == 0 {
			err = errors.New("the job is no longer waiting")
		}
		for _, o := range others {
			if err == nil {
				err = w.exec(`UPDATE jobs SET reception_id = ? WHERE id = ?`, receptionID, o)
			}
		}
		return err
	})
}

// Expire ends a waiting job that could not start in time.
func (j *Journal) Expire(ctx context.Context, now time.Time, id, reason string) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(`UPDATE jobs SET state = 'expired', reason = ?, ended_at = ? WHERE id = ?`, reason, w.now, id); err != nil {
			return err
		}
		about, err := w.jobRef(id)
		if err != nil {
			return err
		}
		return w.event("job.expired", about, map[string]any{"reason": reason})
	})
}

// Withdraw cancels a waiting job, or marks a running one as stopping. Other jobs do not
// change.
func (j *Journal) Withdraw(ctx context.Context, now time.Time, id, reason string) error {
	return j.write(ctx, now, func(w writer) error { return w.withdraw(reason, `id = ?`, id) })
}

// Stopped ends a job after the receiver obeyed a stop.
func (j *Journal) Stopped(ctx context.Context, now time.Time, id, reason string) error {
	return j.write(ctx, now, func(w writer) error { return w.endStopped(id, reason, "") })
}

func (w writer) withdraw(reason, cond string, args ...any) error {
	for _, step := range []struct{ from, to, event string }{
		{"queued", "cancelled", "job.cancelled"}, {"running", "stopping", "job.stopping"},
	} {
		jobs, err := w.jobRefs(`state = '`+step.from+`' AND `+unfinished+` AND `+cond, args...)
		if err != nil {
			return err
		}
		for _, r := range jobs {
			var ended any
			if step.to == "cancelled" {
				ended = w.now
			}
			if err := w.exec(`UPDATE jobs SET state = ?, reason = ?, ended_at = ? WHERE id = ?`, step.to, reason, ended, r.job); err != nil {
				return err
			}
			if err := w.event(step.event, r, map[string]any{"reason": reason}); err != nil {
				return err
			}
		}
	}
	return nil
}

// endStopped cancels a job that was running. The reason is only used if none was stored
// when it was told to stop.
func (w writer) endStopped(id, reason, detail string) error {
	var why string
	err := w.tx.QueryRowContext(w.ctx, `UPDATE jobs SET state = 'cancelled', reason = COALESCE(reason, ?), detail = ?, ended_at = MAX(started_at, ?)
		WHERE id = ? RETURNING COALESCE(reason, '')`, null(reason), null(detail), w.now, id).Scan(&why)
	if err != nil {
		return err
	}
	about, err := w.jobRef(id)
	if err != nil {
		return err
	}
	return w.event("job.cancelled", about, map[string]any{"reason": why})
}

func (w writer) jobRefs(cond string, args ...any) ([]ref, error) {
	out, _, err := list(w.ctx, w.tx, `SELECT id, COALESCE(duty_id, ''), `+whoColumns+` FROM jobs WHERE `+cond+` ORDER BY seq LIMIT ?`, args, math.MaxInt32,
		func(rows *sql.Rows) (r ref, err error) {
			return r, rows.Scan(&r.job, &r.duty, &r.who.ClientID, &r.who.GrantID, &r.who.AgentID, &r.who.TeamID, &r.who.RunID)
		})
	return out, err
}

// jobRef names a job, its duty and its attribution for an event.
func (w writer) jobRef(id string) (ref, error) {
	found, err := w.jobRefs(`id = ?`, id)
	if err == nil && len(found) == 0 {
		err = ErrNotFound
	}
	if err != nil {
		return ref{}, err
	}
	return found[0], nil
}
