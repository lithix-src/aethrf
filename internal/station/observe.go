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
	"github.com/lithix-src/aetherrf/internal/radios"
)

// flight is an observation that is using a radio. Several can only do so together if they are
// broadcasts, see shared.
type flight struct {
	radio     *radio
	jobID     string
	profile   profile.Profile
	dutyID    string // Empty for a commissioned job.
	source    evidence.ConfigSource
	started   time.Time // Wall clock.
	mono      time.Time
	overdue   time.Time // When to give the radio up.
	cancel    context.CancelFunc
	stopping  string // Why the receiver was told to stop. Its output no longer counts.
	abandoned bool   // The job has already been ended, and a late result is ignored.

	since     time.Time     // When its radio began with this, for itself or for one that it joined.
	most      time.Duration // The longest that it can go on with others. Zero if it is the first.
	limit     time.Duration // How long it may take.
	live      bool          // It has no end of its own.
	finish    chan struct{} // Closed to end a live session and keep what it measured.
	finishing string        // Why it was closed.
	expires   time.Time     // When the permission behind it ends. Zero means never.
	grantID   string
	who       authority.Attribution
	search    *search       // It looks for an owner's remote, and ends without watchers too.
	session   *live.Session // Nil if nobody can watch.
}

type result struct {
	flight   *flight
	evidence evidence.Evidence
	err      error
	timedOut bool
}

// land records how an observation in flight ended.
func (s *Station) land(ctx context.Context, r result) {
	f := r.flight
	f.radio.leave(f)
	defer s.closeSession(ctx, f)
	s.showWork(f.radio)
	s.update(func(l *liveState) { delete(l.sessions, f.jobID) })
	if f.abandoned {
		f.radio.settledAt = time.Now().Add(receiverSettle)
		s.log.Write(logs.ReceiverLate, logs.Fields{ReceiverID: f.radio.id, JobID: f.jobID, ProfileID: f.profile.ID})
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
		r.evidence.Recordings, r.evidence.StationText = f.session.Recordings(), f.session.StationText()
		r.evidence.Videos, r.evidence.Television = f.session.Videos(), f.session.Watched()
		r.evidence.Pictures, r.evidence.Alerts = f.session.Pictures(), f.session.Warnings()
	}
	if err := s.checkEvidence(f, r.evidence, now); err != nil {
		s.log.Write(logs.EvidenceRejected, logs.Fields{ReceiverID: f.radio.id, JobID: f.jobID, ProfileID: f.profile.ID, Detail: err.Error()})
		if err := s.journal.Reject(ctx, now, f.jobID, err.Error()); err != nil {
			s.evidenceWritten(fmt.Errorf("record rejected evidence: %w", err))
		}
		return
	}
	serial := r.evidence.HardwareSerial
	if f.radio.serial != "" && serial != f.radio.serial {
		// The receiver was asked for one board and used another.
		s.fault(ctx, f, &evidence.Fault{
			Kind: evidence.HardwareFault, Reason: evidence.ReasonIdentityMismatch, Found: serial,
			Detail: fmt.Sprintf("this station uses receiver %s, but the evidence is from %s", f.radio.serial, serial),
		})
		return
	}
	s.expectFirst(ctx, now, f.radio, serial)
	s.show(f.radio.id, func(l *api.Receiver) {
		if l.State != "ok" {
			if l.State != "unknown" {
				s.log.Write(logs.ReceiverRecovered, logs.Fields{ReceiverID: f.radio.id, ProfileID: f.profile.ID, DutyID: f.dutyID})
			}
			l.SinceMS = r.evidence.StartedAt.UnixMilli()
		}
		l.State, l.Reason, l.Detail, l.Found, l.Serial, l.Expected = "ok", "", "", "", serial, f.radio.serial
	})
	err := s.journal.Record(ctx, now, s.opts.Config.StationID, f.jobID, f.dutyID, f.profile, f.source, r.evidence)
	s.evidenceWritten(err)
	if err != nil {
		if err := s.journal.Abandon(ctx, now, f.jobID, err.Error()); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "end the job. The next one does it", JobID: f.jobID, Err: err})
		}
	} else if len(r.evidence.Recordings)+len(r.evidence.Videos) > 0 {
		// Sound and video are large, so their limits cannot wait for the next cleanup.
		if err := s.journal.PruneMedia(ctx, now, s.keep); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "keep recorded sound and video within their limits", Err: err})
		}
	}
}

// expectFirst makes the first receiver that works the station's own. Simulation has none.
// Only main can be unknown: every other radio was registered with its serial.
func (s *Station) expectFirst(ctx context.Context, now time.Time, r *radio, serial string) {
	if r.serial != "" || s.opts.Config.Mode != evidence.ModeHackRF {
		return
	}
	if err := s.journal.ExpectSerial(ctx, now, authority.Attribution{}, serial); err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "remember the receiver", Err: err})
		return
	}
	s.knowMain(serial)
}

// knowMain notes the only serial that is accepted as main.
func (s *Station) knowMain(serial string) {
	s.radios[0].serial = serial
	s.update(func(l *liveState) { l.radios[0].Serial, l.radios[0].Expected = serial, serial })
}

// giveUp fails every observation whose receiver ignored its deadline or a stop. The receiver still
// counts as busy, because it is: nothing else may start on it until it returns.
func (s *Station) giveUp(ctx context.Context) {
	for _, f := range s.flights() {
		if f.abandoned || time.Now().Before(f.overdue) {
			continue
		}
		f.abandoned = true
		f.cancel()
		s.fault(ctx, f, &evidence.Fault{
			Kind: evidence.HardwareFault, Reason: evidence.ReasonUnresponsive,
			Detail: "receiver did not return after its deadline or after it was told to stop",
		})
		s.closeSession(ctx, f)
	}
}

func (s *Station) fault(ctx context.Context, f *flight, fault *evidence.Fault) {
	if fault.Alone {
		s.log.Write(logs.JobFailed, logs.Fields{ReceiverID: f.radio.id, JobID: f.jobID, ProfileID: f.profile.ID, Reason: fault.Reason, Detail: fault.Detail})
		if err := s.journal.FailAlone(ctx, s.wall(), f.jobID, fault); err != nil {
			s.evidenceWritten(fmt.Errorf("record the end of a broadcast: %w", err))
		}
		return
	}
	state := "error"
	if fault.Kind == evidence.ReceiverUnavailable {
		state = "unavailable"
	}
	serials := []string{f.radio.serial, fault.Found}
	s.show(f.radio.id, func(r *api.Receiver) {
		if r.State != state || r.Reason != fault.Reason {
			s.log.Write(logs.ReceiverFault, logs.Fields{
				ReceiverID: f.radio.id, State: state, Reason: fault.Reason, Detail: fault.Detail, ProfileID: f.profile.ID, DutyID: f.dutyID, Serials: serials,
			})
			r.SinceMS = f.since.UnixMilli()
		}
		r.State, r.Reason, r.Detail, r.Found = state, fault.Reason, fault.Detail, fault.Found
	})
	if f.dutyID == "" && f.stopping == "" {
		s.log.Write(logs.JobFailed, logs.Fields{ReceiverID: f.radio.id, JobID: f.jobID, ProfileID: f.profile.ID, Reason: fault.Reason, Detail: fault.Detail, Serials: serials})
	}
	if err := s.journal.Fail(ctx, s.wall(), f.since, f.jobID, f.stopping != "", fault); err != nil {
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
	case (f.profile.TV != nil) != (e.Television != nil):
		return errors.New("it does not say what a television channel sent, or says so without being asked")
	case f.profile.SSTV == nil && len(e.Pictures) > 0:
		return errors.New("it has pictures that nobody asked for")
	case (f.profile.Reading() != nil) != (e.Decoded != nil):
		return errors.New("it does not say which messages were read, or says so without being asked")
	case e.AppliedGains.Tuner != (f.radio.kind == radios.RTLSDR):
		return errors.New("its gains are those of another kind of radio")
	case len(e.AppliedGains.Validate()) > 0:
		return fmt.Errorf("applied gains are impossible: %w", errors.Join(e.AppliedGains.Validate()...))
	}
	return nil
}
