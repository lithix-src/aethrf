package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/logs"
)

// openSession lets others watch f. A scheduled or commissioned scan of a band is over
// before anyone could, so it has no session.
func (s *Station) openSession(f *flight) {
	if !f.live && f.profile.Seconds() == 0 {
		return
	}
	o := live.Options{JobID: f.jobID, EndsAt: f.started.Add(f.limit), Open: f.live, Unattended: s.Limits().Time(limits.LiveUnattended), MostRecorded: s.Limits().Time(limits.Recording), MostVideo: s.Limits().Time(limits.VideoRecording), Changed: s.attendance, Now: s.wall}
	if f.profile.Audio != nil {
		o.FrequencyHz = f.profile.Audio.FrequencyHz
	}
	if f.profile.TV != nil {
		o.TelevisionHz = f.profile.TV.FrequencyHz
	}
	if f.profile.SSTV != nil {
		o.PicturesHz = f.profile.SSTV.FrequencyHz
	}
	o.Reads = f.profile.Reads()
	f.session = live.New(o)
	s.update(func(l *liveState) { l.sessions[f.jobID] = f.session })
}

// Session implements api.Source.
func (s *Station) Session(jobID string) *live.Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.live.sessions[jobID]
}

// closeSession tells the watchers how f ended, as the journal has it.
func (s *Station) closeSession(ctx context.Context, f *flight) {
	if f.session == nil {
		return
	}
	end := live.End{State: "failed", Reason: "journal_write_failed"}
	if j, err := s.journal.Reader().Job(ctx, f.jobID); err != nil {
		s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read how a live job ended", JobID: f.jobID, Err: err})
	} else if j.EndedAt != nil {
		end = live.End{State: j.State, Reason: j.Reason, ObservationID: j.ObservationID}
	}
	f.session.Close(end)
}

// liveEnds returns how long a live session may still go on, and what ends it then.
func (s *Station) liveEnds(f *flight) (wait time.Duration, why string, ok bool) {
	if !f.live || f.finishing != "" || f.stopping != "" || f.abandoned {
		return 0, "", false
	}
	wait, why = f.limit-time.Since(f.mono), "live_time_limit"
	if !f.expires.IsZero() {
		if left := f.expires.Sub(s.wall()); left < wait {
			wait, why = left, "grant_expired"
		}
	}
	if at, alone := f.session.AbandonedAt(); alone && f.search == nil {
		if left := time.Until(at); left < wait {
			wait, why = left, "live_unattended"
		}
	}
	return wait, why, true
}

// endLive finishes every live session whose time is up.
func (s *Station) endLive() {
	for _, f := range s.flights() {
		if wait, why, ok := s.liveEnds(f); ok && wait <= 0 {
			s.finishFlight(f, why)
		}
	}
}

// finishFlight asks the receiver for what it has measured so far. That is kept, unlike
// after stopFlight.
func (s *Station) finishFlight(f *flight, reason string) {
	if !f.live || f.abandoned || f.finishing != "" || f.stopping != "" {
		return
	}
	f.finishing = reason
	close(f.finish)
	f.overdue = time.Now().Add(receiverGrace)
	s.show(f.radio.id, func(r *api.Receiver) { r.StopRequested = true })
}

// ownLive returns a live job that the caller may steer.
func (s *Station) ownLive(ctx context.Context, p authority.Principal, id string) (journal.Job, error) {
	j, err := s.journal.Reader().Job(ctx, id)
	switch {
	case err != nil:
		return j, err
	case !p.Sees(j.Who):
		return j, journal.ErrNotFound
	case !p.Owns(j.Who):
		return j, authority.Forbidden("this job belongs to someone else")
	case !j.Overrides.Live:
		return j, authority.WrongState("only a live session can do that; this job ends by itself")
	}
	return j, nil
}

// Finish implements api.Control.
func (s *Station) Finish(ctx context.Context, p authority.Principal, id string) (j journal.Job, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if j, err = s.ownLive(disk, p, id); err != nil {
			return err
		}
		f := s.flightOf(id)
		switch {
		case j.State == "running" && f != nil:
			s.finishFlight(f, "live_finished")
			return nil
		case j.State == "stopping":
			return nil
		case j.State != "queued":
			return authority.WrongState("the session already ended as " + j.State)
		}
		// It has measured nothing yet, so there is nothing to keep.
		if err := s.journal.Withdraw(disk, now, id, "live_finished"); err != nil {
			return err
		}
		s.reload(disk)
		j, err = s.journal.Reader().Job(disk, id)
		return err
	})
	return j, err
}

// SetRecording implements api.Control.
func (s *Station) SetRecording(ctx context.Context, p authority.Principal, id string, on bool) error {
	return s.do(ctx, p, func(disk context.Context, _ time.Time) error {
		j, err := s.ownLive(disk, p, id)
		if err != nil {
			return err
		}
		f := s.flightOf(id)
		if j.State != "running" || f == nil || f.finishing != "" {
			return authority.WrongState("the session is not running")
		}
		if !f.session.Record(on) {
			return authority.WrongState("there is no sound or television to record, or this session already holds all it can")
		}
		return nil
	})
}

var _ api.Control = (*Station)(nil)
