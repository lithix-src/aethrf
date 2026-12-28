package station

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// examinePause is between two rounds of labelling older observations.
const examinePause = 50 * time.Millisecond

// nextDuty returns the duty that is due first. Ties go to the one listed first in the
// config, so the order is always the same.
func (s *Station) nextDuty() *duty {
	var first *duty
	for _, d := range s.duties {
		if first == nil || d.next.Before(first.next) {
			first = d
		}
	}
	return first
}

// deadline is when a waiting job must be given up, and why.
func deadline(q journal.Queued) (time.Time, string) {
	if !q.Expires.IsZero() && q.Expires.Before(q.StartBy) {
		return q.Expires, "grant_expired"
	}
	return q.StartBy, "start_deadline_passed"
}

// untilDue is how long the station can sleep before something has to be decided.
func (s *Station) untilDue() time.Duration {
	wait, now := farAway, s.wall()
	if s.stale {
		wait = max(0, time.Until(s.retryAt))
	}
	if d := s.nextDuty(); s.flight == nil && !s.held && (d != nil || len(s.queue) > 0) {
		start := time.Duration(0)
		if len(s.queue) == 0 {
			start = d.next.Sub(now)
		}
		wait = min(wait, max(0, start, time.Until(s.settledAt)))
	}
	if s.unexamined {
		wait = min(wait, examinePause)
	}
	if left, _, ok := s.liveEnds(); ok {
		wait = min(wait, max(0, left))
	}
	for _, q := range s.queue {
		at, _ := deadline(q)
		wait = min(wait, max(0, at.Sub(now), time.Until(s.retryAt)))
	}
	return wait
}

// reload reads the queue again after something changed it, and stops the observation in
// flight if the journal now says so. The journal is the only truth about permissions.
func (s *Station) reload(ctx context.Context) {
	s.stale = true
	queue, err := s.journal.Reader().Queue(ctx)
	if err != nil {
		s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read the queue", Err: err})
		return
	}
	s.queue = queue
	if s.flight == nil || s.flight.abandoned || s.flight.stopping != "" {
		s.stale = false
		return
	}
	j, err := s.journal.Reader().Job(ctx, s.flight.jobID)
	if err != nil {
		s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read the running job", Err: err})
		return
	}
	if f := s.flight; f.live && f.grantID != "" {
		g, err := s.journal.Reader().Grant(ctx, f.grantID)
		if err != nil {
			s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read the grant behind a live session", Err: err})
			return
		}
		f.expires = time.UnixMilli(g.ExpiresAt)
	}
	s.stale = false
	if j.State == "stopping" {
		s.stopFlight(j.Reason)
	}
}

// stopFlight tells the receiver to stop. The job ends when it has.
func (s *Station) stopFlight(reason string) {
	if f := s.flight; f != nil && !f.abandoned && f.stopping == "" {
		f.stopping = reason
		f.cancel()
		f.overdue.Reset(receiverGrace)
		s.update(func(l *liveState) { l.receiver.StopRequested = true })
	}
}

// expire gives up waiting jobs whose time or permission has run out.
func (s *Station) expire(ctx context.Context) {
	if time.Now().Before(s.retryAt) {
		return
	}
	if s.stale {
		s.retryAt = time.Now().Add(writeRetry)
		s.reload(ctx)
	}
	now, changed := s.wall(), false
	for _, q := range s.queue {
		at, why := deadline(q)
		if now.Before(at) {
			continue
		}
		end := s.journal.Expire
		if why == "grant_expired" {
			end = s.journal.Withdraw
		}
		if err := end(ctx, now, q.ID, why); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "end a job that waited too long", JobID: q.ID, Err: err})
			s.retryAt = time.Now().Add(writeRetry)
			break
		}
		s.log.Write(logs.JobExpired, logs.Fields{JobID: q.ID, ProfileID: q.ProfileID, Reason: why})
		changed = true
	}
	if changed {
		s.reload(ctx)
	}
}

// startDue starts whoever has waited longest, if the receiver is free. A duty waits
// since its slot, and a job since it was requested. A tie goes to the duty.
func (s *Station) startDue(ctx, disk context.Context) {
	now := s.wall()
	for _, d := range s.duties {
		// The clock went back. Waiting for it to catch up could take years.
		if d.next.Sub(now) > d.Cadence {
			d.next = now
		}
	}
	for s.flight == nil && !s.held && ctx.Err() == nil && !time.Now().Before(s.settledAt) {
		d := s.nextDuty()
		if len(s.queue) > 0 && (d == nil || d.next.After(s.queue[0].Since)) {
			if s.startJob(ctx, disk, now, s.queue[0]) {
				continue // That job could not run after all. Look at the next one.
			}
			return
		}
		if d != nil && !d.next.After(now) {
			s.startDuty(ctx, disk, now, d)
		}
		return
	}
}

func (s *Station) startDuty(ctx, disk context.Context, now time.Time, d *duty) {
	// Slots stay on their grid. Run the latest one and count the others: a station that
	// was away for a week must not observe a week's worth at once.
	slot := journal.Slot{Duty: d.Duty, Missed: int64(now.Sub(d.next) / d.Cadence), MissedReason: "receiver_busy"}
	switch {
	case d.next.Before(s.heldUntil):
		slot.MissedReason = "emergency_stop"
	case d.next.Before(s.offlineUntil):
		slot.MissedReason = "station_offline"
	}
	slot.ScheduledFor = d.next.Add(time.Duration(slot.Missed) * d.Cadence)
	slot.Next = slot.ScheduledFor.Add(d.Cadence)
	d.next = slot.Next

	id, err := s.journal.StartJob(disk, now, slot)
	if err != nil {
		// Without a journal there is no point in observing. Try again at the next slot.
		s.evidenceWritten(fmt.Errorf("start job: %w", err))
		return
	}
	s.launch(ctx, now, &flight{jobID: id, dutyID: d.ID, profile: d.profile, source: evidence.ProfileDefault})
}

// startJob starts a waiting job. It returns true if the job was cancelled instead,
// because the config changed while it waited.
func (s *Station) startJob(ctx, disk context.Context, now time.Time, q journal.Queued) (cancelled bool) {
	p, source, why := s.recipe(q)
	var err error
	if why != "" {
		err = s.journal.Withdraw(disk, now, q.ID, why)
	} else {
		err = s.journal.StartQueued(disk, now, q.ID)
	}
	if err != nil {
		s.evidenceWritten(fmt.Errorf("start job: %w", err))
		s.settledAt, s.stale = time.Now().Add(writeRetry), true
		return false
	}
	s.queue = s.queue[1:]
	if why != "" {
		return true
	}
	s.launch(ctx, now, &flight{
		jobID: q.ID, profile: p, source: source, live: q.Overrides != nil && q.Overrides.Live, expires: q.Expires, grantID: q.Who.GrantID,
	})
	return false
}

// recipe builds what a waiting job will run from the profiles the station has now.
func (s *Station) recipe(q journal.Queued) (p profile.Profile, source evidence.ConfigSource, why string) {
	p, ok := s.profiles[q.ProfileID]
	if !ok {
		return p, "", "profile_unavailable"
	}
	if q.Overrides == nil {
		return p, evidence.ProfileDefault, ""
	}
	manual := q.Overrides.Manual()
	if manual && !q.ByOwner && !s.opts.Config.Policy.AllowManualOverrides {
		return p, "", "override_not_allowed"
	}
	p, err := p.With(*q.Overrides)
	if err != nil {
		return p, "", "profile_unavailable"
	}
	if manual {
		return p, evidence.ManualOverride, ""
	}
	return p, evidence.ProfileDefault, ""
}

// launch hands the receiver to a job that the journal already calls running.
func (s *Station) launch(ctx context.Context, now time.Time, f *flight) {
	f.started, f.mono = now, time.Now()
	f.limit = f.profile.MaxDuration
	allowed := f.limit
	if f.live {
		// It ends by being asked to, at the limit or at a shutdown, so that nothing is lost.
		f.limit, f.finish = s.opts.Config.Live.MaxSession, make(chan struct{})
		if s.search != nil && s.search.jobID == f.jobID {
			f.limit, f.search = min(f.limit, searchTime), s.search
		}
		allowed, ctx = f.limit+receiverGrace, context.WithoutCancel(ctx)
	}
	f.overdue = time.NewTimer(allowed + receiverGrace)
	attempt, cancel := context.WithTimeout(ctx, allowed)
	f.cancel = cancel
	s.flight = f
	s.update(func(l *liveState) {
		l.receiver.ActiveJobID, l.receiver.SweepsDone = f.jobID, 0
		if f.profile.Sweep != nil && !f.live {
			l.receiver.SweepsTotal = f.profile.Sweep.Sweeps
		}
	})
	s.openSession(f)
	req := receiver.Request{JobID: f.jobID, Profile: f.profile, Serial: s.expected, Live: f.live, Finish: f.finish, Registered: s.mine, Progress: func(done int) {
		s.update(func(l *liveState) {
			if l.receiver.ActiveJobID == f.jobID {
				l.receiver.SweepsDone = min(done, l.receiver.SweepsTotal)
			}
		})
	}}
	if f.session != nil {
		req.Stream, req.Decoded = f.session, f.session.Decoded
	}
	if f.search != nil {
		req.Pressed = s.hear(f.search)
	}
	go func() {
		defer cancel()
		e, err := s.opts.Receiver.Observe(attempt, req)
		s.results <- result{e, err, errors.Is(attempt.Err(), context.DeadlineExceeded)}
	}()
}
