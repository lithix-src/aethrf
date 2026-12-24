package station

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// flight is the one observation that may be using the receiver.
type flight struct {
	jobID     string
	duty      *duty
	started   time.Time // Wall clock.
	mono      time.Time
	overdue   *time.Timer
	abandoned bool // The job has already been failed, and a late result is ignored.
}

type result struct {
	evidence evidence.Evidence
	err      error
	timedOut bool
}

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

func (s *Station) untilDue() time.Duration {
	if d := s.nextDuty(); d != nil && s.flight == nil {
		return max(0, d.next.Sub(s.wall()), time.Until(s.settledAt))
	}
	return farAway
}

// startDue starts the next duty if it is due and the receiver is free.
func (s *Station) startDue(ctx, disk context.Context) {
	if s.flight != nil || ctx.Err() != nil || time.Now().Before(s.settledAt) {
		return
	}
	now := s.wall()
	for _, d := range s.duties {
		// The clock went back. Waiting for it to catch up could take years.
		if d.next.Sub(now) > d.Cadence {
			d.next = now
		}
	}
	d := s.nextDuty()
	if d == nil || d.next.After(now) {
		return
	}
	// Slots stay on their grid. Run the latest one and count the others: a station that
	// was away for a week must not observe a week's worth at once.
	slot := journal.Slot{Duty: d.Duty, Missed: int64(now.Sub(d.next) / d.Cadence), MissedReason: "receiver_busy"}
	if d.next.Before(s.offlineUntil) {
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
	s.flight = &flight{
		jobID: id, duty: d, started: now, mono: time.Now(),
		overdue: time.NewTimer(d.profile.MaxDuration + receiverGrace),
	}
	s.update(func(l *liveState) { l.receiver.ActiveJobID = id })
	go func() {
		attempt, cancel := context.WithTimeout(ctx, d.profile.MaxDuration)
		defer cancel()
		e, err := s.opts.Receiver.Observe(attempt, receiver.Request{JobID: id, Profile: d.profile})
		s.results <- result{e, err, errors.Is(attempt.Err(), context.DeadlineExceeded)}
	}()
}

// land records how the observation in flight ended.
func (s *Station) land(ctx context.Context, r result) {
	f := s.flight
	s.flight = nil
	f.overdue.Stop()
	s.update(func(l *liveState) { l.receiver.ActiveJobID = "" })
	if f.abandoned {
		s.settledAt = time.Now().Add(receiverSettle)
		s.log.Warn("receiver returned long after its deadline, result ignored", "job", f.jobID)
		return
	}
	if r.err != nil {
		s.fault(ctx, f, classify(r))
		return
	}
	now := s.wall()
	if err := s.checkEvidence(f, r.evidence, now); err != nil {
		s.log.Error("evidence rejected", "job", f.jobID, "err", err)
		if err := s.journal.Reject(ctx, now, f.jobID, f.duty.ID, err.Error()); err != nil {
			s.evidenceWritten(fmt.Errorf("record rejected evidence: %w", err))
		}
		return
	}
	s.update(func(l *liveState) {
		if l.receiver.State != "ok" {
			l.receiver.SinceMS = r.evidence.StartedAt.UnixMilli()
		}
		l.receiver = api.Receiver{State: "ok", SinceMS: l.receiver.SinceMS, Serial: r.evidence.HardwareSerial}
	})
	err := s.journal.Record(ctx, now, s.opts.Config.StationID, f.jobID, f.duty.ID, f.duty.profile, evidence.ProfileDefault, r.evidence)
	s.evidenceWritten(err)
	if err != nil {
		if err := s.journal.Abandon(ctx, now, f.jobID, err.Error()); err != nil {
			s.log.Error("could not close the job either; the next one will", "job", f.jobID, "err", err)
		}
	}
}

// giveUp fails an observation whose receiver ignored its deadline. The receiver still
// counts as busy, because it is: nothing else may start until it returns.
func (s *Station) giveUp(ctx context.Context) {
	s.flight.abandoned = true
	s.fault(ctx, s.flight, &evidence.Fault{
		Kind: evidence.HardwareFault, Reason: evidence.ReasonUnresponsive,
		Detail: "receiver did not return after its deadline",
	})
}

func (s *Station) fault(ctx context.Context, f *flight, fault *evidence.Fault) {
	state := "error"
	if fault.Kind == evidence.ReceiverUnavailable {
		state = "unavailable"
	}
	s.update(func(l *liveState) {
		r := &l.receiver
		if r.State != state || r.Reason != fault.Reason {
			s.log.Warn("receiver fault", "state", state, "reason", fault.Reason, "detail", fault.Detail)
			r.SinceMS = f.started.UnixMilli()
		}
		r.State, r.Reason, r.Detail = state, fault.Reason, fault.Detail
	})
	if err := s.journal.Fail(ctx, s.wall(), f.started, f.jobID, f.duty.ID, fault); err != nil {
		s.evidenceWritten(fmt.Errorf("record fault: %w", err))
	}
}

// classify turns a receiver's error into a fault without blaming hardware for more
// than the receiver itself did.
func classify(r result) *evidence.Fault {
	var f *evidence.Fault
	switch {
	case errors.As(r.err, &f):
		return f
	case r.timedOut:
		return &evidence.Fault{Kind: evidence.HardwareFault, Reason: evidence.ReasonTimeout, Detail: "observation exceeded its max_duration"}
	default:
		return &evidence.Fault{Kind: evidence.ReceiverUnavailable, Reason: evidence.ReasonAdapterError, Detail: r.err.Error()}
	}
}

// checkEvidence refuses evidence that cannot be true. now is when it arrived.
func (s *Station) checkEvidence(f *flight, e evidence.Evidence, now time.Time) error {
	const slack = time.Second
	took := e.EndedAt.Sub(e.StartedAt)
	switch {
	case e.Mode != s.opts.Config.Mode:
		return fmt.Errorf("mode is %s, station mode is %s", e.Mode, s.opts.Config.Mode)
	case e.HardwareSerial == "":
		return errors.New("no hardware serial")
	case e.EndedAt.Before(e.StartedAt):
		return errors.New("it ends before it starts")
	case e.StartedAt.Before(f.started.Add(-slack)) || e.EndedAt.After(now.Add(slack)):
		return errors.New("it lies outside the time the receiver was in use")
	case took > time.Since(f.mono)+slack:
		return errors.New("it claims more time than passed; the host may have been suspended")
	case e.Spectrum != nil && (len(e.Spectrum.Data) == 0 || e.Spectrum.BinWidthHz <= 0 || e.Spectrum.ScaleDB <= 0):
		return errors.New("the spectrum is empty or has no scale")
	case len(e.AppliedGains.Validate()) > 0:
		return fmt.Errorf("applied gains are impossible: %w", errors.Join(e.AppliedGains.Validate()...))
	}
	return nil
}
