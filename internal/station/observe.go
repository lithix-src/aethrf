package station

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// flight is the one observation that may be using the receiver.
type flight struct {
	jobID     string
	profile   profile.Profile
	dutyID    string // Empty for a commissioned job.
	source    evidence.ConfigSource
	started   time.Time // Wall clock.
	mono      time.Time
	overdue   *time.Timer
	cancel    context.CancelFunc
	stopping  string // Why the receiver was told to stop. Its output no longer counts.
	abandoned bool   // The job has already been ended, and a late result is ignored.

	limit     time.Duration // How long it may take.
	live      bool          // It has no end of its own.
	finish    chan struct{} // Closed to end a live session and keep what it measured.
	finishing string        // Why it was closed.
	expires   time.Time     // When the permission behind it ends. Zero means never.
	grantID   string
	search    *search       // It looks for an owner's remote, and ends without watchers too.
	session   *live.Session // Nil if nobody can watch.
}

type result struct {
	evidence evidence.Evidence
	err      error
	timedOut bool
}

// land records how the observation in flight ended.
func (s *Station) land(ctx context.Context, r result) {
	f := s.flight
	s.flight = nil
	f.overdue.Stop()
	defer s.closeSession(ctx, f)
	s.update(func(l *liveState) {
		l.receiver.ActiveJobID, l.receiver.StopRequested, l.session = "", false, nil
		l.receiver.SweepsDone, l.receiver.SweepsTotal = 0, 0
	})
	if f.abandoned {
		s.settledAt = time.Now().Add(receiverSettle)
		s.log.Write(logs.ReceiverLate, logs.Fields{JobID: f.jobID, ProfileID: f.profile.ID})
		return
	}
	if f.stopping != "" {
		// Whatever it returned came after the permission ended, so it is not looked at.
		if err := s.journal.Stopped(ctx, s.wall(), f.jobID, f.stopping); err != nil {
			s.evidenceWritten(fmt.Errorf("record the end of a stopped job: %w", err))
		}
		return
	}
	if r.err != nil {
		s.fault(ctx, f, classify(r))
		return
	}
	now := s.wall()
	r.evidence.Capture = evidence.Scan
	if f.live {
		r.evidence.Capture, r.evidence.EndedBecause = evidence.Live, f.finishing
	}
	if f.session != nil {
		r.evidence.Recordings = f.session.Recordings()
	}
	if err := s.checkEvidence(f, r.evidence, now); err != nil {
		s.log.Write(logs.EvidenceRejected, logs.Fields{JobID: f.jobID, ProfileID: f.profile.ID, Detail: err.Error()})
		if err := s.journal.Reject(ctx, now, f.jobID, err.Error()); err != nil {
			s.evidenceWritten(fmt.Errorf("record rejected evidence: %w", err))
		}
		return
	}
	serial := r.evidence.HardwareSerial
	if s.expected != "" && serial != s.expected {
		// The receiver was asked for one board and used another.
		s.fault(ctx, f, &evidence.Fault{
			Kind: evidence.HardwareFault, Reason: evidence.ReasonIdentityMismatch, Found: serial,
			Detail: fmt.Sprintf("this station uses receiver %s, but the evidence is from %s", s.expected, serial),
		})
		return
	}
	s.expectFirst(ctx, now, serial)
	s.update(func(l *liveState) {
		if l.receiver.State != "ok" {
			if l.receiver.State != "unknown" {
				s.log.Write(logs.ReceiverRecovered, logs.Fields{ProfileID: f.profile.ID, DutyID: f.dutyID})
			}
			l.receiver.SinceMS = r.evidence.StartedAt.UnixMilli()
		}
		l.receiver = api.Receiver{State: "ok", SinceMS: l.receiver.SinceMS, Serial: serial, Expected: s.expected}
	})
	err := s.journal.Record(ctx, now, s.opts.Config.StationID, f.jobID, f.dutyID, f.profile, f.source, r.evidence)
	s.evidenceWritten(err)
	if err != nil {
		if err := s.journal.Abandon(ctx, now, f.jobID, err.Error()); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "end the job. The next one does it", JobID: f.jobID, Err: err})
		}
	} else if len(r.evidence.Recordings) > 0 {
		// Sound is large, so its limit cannot wait for the next cleanup.
		if err := s.journal.PruneAudio(ctx, now, s.keep); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "keep recorded sound within its limit", Err: err})
		}
	}
}

// expectFirst makes the first receiver that works the station's own. Simulation has none.
func (s *Station) expectFirst(ctx context.Context, now time.Time, serial string) {
	if s.expected != "" || s.opts.Config.Mode != evidence.ModeHackRF {
		return
	}
	if err := s.journal.ExpectSerial(ctx, now, authority.Attribution{}, serial); err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "remember the receiver", Err: err})
		return
	}
	s.expected = serial
}

// giveUp fails an observation whose receiver ignored its deadline or a stop. The receiver still
// counts as busy, because it is: nothing else may start until it returns.
func (s *Station) giveUp(ctx context.Context) {
	s.flight.abandoned = true
	s.flight.cancel()
	defer s.closeSession(ctx, s.flight)
	s.fault(ctx, s.flight, &evidence.Fault{
		Kind: evidence.HardwareFault, Reason: evidence.ReasonUnresponsive,
		Detail: "receiver did not return after its deadline or after it was told to stop",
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
			s.log.Write(logs.ReceiverFault, logs.Fields{State: state, Reason: fault.Reason, Detail: fault.Detail, ProfileID: f.profile.ID, DutyID: f.dutyID})
			r.SinceMS = f.started.UnixMilli()
		}
		r.State, r.Reason, r.Detail, r.Found = state, fault.Reason, fault.Detail, fault.Found
	})
	if f.dutyID == "" && f.stopping == "" {
		s.log.Write(logs.JobFailed, logs.Fields{JobID: f.jobID, ProfileID: f.profile.ID, Reason: fault.Reason, Detail: fault.Detail})
	}
	if err := s.journal.Fail(ctx, s.wall(), f.started, f.jobID, f.stopping != "", fault); err != nil {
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
	case f.live && f.finishing == "":
		return errors.New("a live session ended without being told to")
	case f.profile.Audio != nil && !f.live && len(e.Recordings) == 0:
		return errors.New("there is no sound")
	case (f.profile.Reading() != nil) != (e.Decoded != nil):
		return errors.New("it does not say which messages were read, or says so without being asked")
	case len(e.AppliedGains.Validate()) > 0:
		return fmt.Errorf("applied gains are impossible: %w", errors.Join(e.AppliedGains.Validate()...))
	}
	return nil
}
