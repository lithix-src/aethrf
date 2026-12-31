package station

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// examinePause is between two rounds of labelling older observations.
const examinePause = 50 * time.Millisecond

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
	if !s.held {
		wait = min(wait, s.untilStart(now), s.untilRefresh(now))
	}
	for _, f := range s.flights() {
		if !f.abandoned {
			wait = min(wait, max(0, time.Until(f.overdue)))
		}
		if left, _, ok := s.liveEnds(f); ok {
			wait = min(wait, max(0, left))
		}
	}
	if s.unexamined {
		wait = min(wait, examinePause)
	}
	for _, q := range s.queue {
		at, _ := deadline(q)
		wait = min(wait, max(0, at.Sub(now), time.Until(s.retryAt)))
	}
	return wait
}

// reload reads the queue again after something changed it, and stops each observation in
// flight if the journal now says so. The journal is the only truth about permissions.
func (s *Station) reload(ctx context.Context) {
	s.stale = true
	queue, err := s.journal.Reader().Queue(ctx)
	if err != nil {
		s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read the queue", Err: err})
		return
	}
	s.queue = queue
	s.stale = false
	for _, f := range s.flights() {
		if err := s.recheck(ctx, f); err != nil {
			s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read what a running job may still do", JobID: f.jobID, Err: err})
			s.stale = true
		}
	}
}

// recheck stops f if the journal says so, and learns when its permission ends.
func (s *Station) recheck(ctx context.Context, f *flight) error {
	if f.abandoned || f.stopping != "" {
		return nil
	}
	j, err := s.journal.Reader().Job(ctx, f.jobID)
	if err != nil {
		return err
	}
	if j.State == "stopping" {
		s.stopFlight(f, j.Reason)
		return nil
	}
	if f.live && f.grantID != "" {
		g, err := s.journal.Reader().Grant(ctx, f.grantID)
		if err != nil {
			return err
		}
		f.expires = time.UnixMilli(g.ExpiresAt)
	}
	return nil
}

// stopFlight tells the receiver to stop. The job ends when it has.
func (s *Station) stopFlight(f *flight, reason string) {
	if !f.abandoned && f.stopping == "" {
		f.stopping = reason
		f.cancel()
		f.overdue = time.Now().Add(receiverGrace)
		s.showWork(f.radio)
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

// startDue gives every free radio to whoever has waited longest for one like it.
func (s *Station) startDue(ctx, disk context.Context) {
	now := s.wall()
	for _, d := range s.duties {
		// The clock went back. Waiting for it to catch up could take years.
		if d.next.Sub(now) > d.Cadence {
			d.next = now
		}
	}
	for started := true; started; {
		started = !s.held && ctx.Err() == nil && !time.Now().Before(s.pausedUntil) && s.startNext(ctx, disk, now)
	}
	s.refresh(ctx, disk, now)
}

// startNext starts the first in line that has a free radio. Who waits for a busy one holds up
// nobody behind them. It returns false if there is nobody.
func (s *Station) startNext(ctx, disk context.Context, now time.Time) bool {
	free := s.space()
	for _, w := range s.line(now) {
		at, ok := free.give(w)
		if !ok {
			continue
		}
		if w.duty != nil {
			s.startDuty(ctx, disk, now, at.radio, w.duty)
		} else {
			s.startJob(ctx, disk, now, at, w.job)
		}
		return true
	}
	return false
}

func (s *Station) startDuty(ctx, disk context.Context, now time.Time, r *radio, d *duty) {
	// Slots stay on their grid. Run the latest one and count the others: a station that
	// was away for a week must not observe a week's worth at once.
	slot := journal.Slot{Duty: d.Duty, ReceiverID: r.id, Missed: int64(now.Sub(d.next) / d.Cadence), MissedReason: "receiver_busy"}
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
	s.launch(ctx, now, &flight{radio: r, jobID: id, dutyID: d.ID, profile: d.profile, source: evidence.ProfileDefault})
}

// startJob starts a waiting job, or cancels it if the config changed while it waited.
func (s *Station) startJob(ctx, disk context.Context, now time.Time, at place, q journal.Queued) {
	p, source, why := s.recipe(q)
	var err error
	if why != "" {
		err = s.journal.Withdraw(disk, now, q.ID, why)
	} else {
		err = s.startTogether(disk, now, q.ID, at)
	}
	if err != nil {
		s.evidenceWritten(fmt.Errorf("start job: %w", err))
		s.pausedUntil, s.stale = time.Now().Add(writeRetry), true
		return
	}
	s.queue = slices.DeleteFunc(slices.Clone(s.queue), func(o journal.Queued) bool { return o.ID == q.ID })
	if why != "" {
		return
	}
	s.launch(ctx, now, &flight{
		radio: at.radio, most: at.left, jobID: q.ID, profile: p, source: source, live: q.Overrides != nil && q.Overrides.Live, expires: q.Expires, grantID: q.Who.GrantID, who: q.Who,
	})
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

// launch hands a radio to a job that the journal already calls running.
func (s *Station) launch(ctx context.Context, now time.Time, f *flight) {
	f.started, f.mono = now, time.Now()
	f.limit = f.profile.MaxDuration
	allowed := f.limit
	if f.live {
		// It ends by being asked to, at the limit or at a shutdown, so that nothing is lost.
		f.limit, f.finish = s.Limits().Time(limits.LiveSession), make(chan struct{})
		if f.most > 0 {
			f.limit = min(f.limit, f.most)
		}
		if s.search != nil && s.search.jobID == f.jobID {
			f.limit, f.search = min(f.limit, searchTime), s.search
		}
		allowed, ctx = f.limit+receiverGrace, context.WithoutCancel(ctx)
	}
	f.overdue = f.mono.Add(allowed + receiverGrace)
	attempt, cancel := context.WithTimeout(ctx, allowed)
	f.cancel = cancel
	s.share(f)
	f.radio.flights = append(slices.Clone(f.radio.flights), f)
	s.showWork(f.radio)
	if f.profile.Sweep != nil && !f.live {
		s.show(f.radio.id, func(r *api.Receiver) { r.SweepsDone, r.SweepsTotal = 0, f.profile.Sweep.Sweeps })
	}
	s.openSession(f)
	req := receiver.Request{JobID: f.jobID, Profile: f.profile, Serial: f.radio.serial, Key: s.keyOf(f.radio), Others: s.others(f.radio), Live: f.live, Finish: f.finish, Registered: s.mine, Progress: func(done int) {
		s.show(f.radio.id, func(r *api.Receiver) {
			if r.ActiveJobID == f.jobID {
				r.SweepsDone = min(done, r.SweepsTotal)
			}
		})
	}}
	f.since = f.started
	if on := f.radio.on; on != nil {
		req.CenterHz, f.since = on.piece.CenterHz, on.began
	}
	if f.session != nil {
		req.Stream, req.Decoded = f.session, f.session.Decoded
	}
	if f.search != nil {
		req.Pressed = s.hear(f.search)
	}
	go func() {
		defer cancel()
		e, err := f.radio.rx.Observe(attempt, req)
		select {
		case s.results <- result{f, e, err, errors.Is(attempt.Err(), context.DeadlineExceeded)}:
		case <-s.done: // The station has given it up and ended.
		}
	}()
}
