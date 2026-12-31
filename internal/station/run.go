package station

import (
	"context"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/logs"
)

const (
	// A step of the wall clock smaller than this is ordinary drift or NTP slewing.
	regressTolerance = time.Second
	skipTolerance    = 5 * time.Second
	// How long the receiver may take to return after its deadline or a shutdown.
	receiverGrace = 5 * time.Second
	// A receiver that hung gets this long to settle before the next observation, so that
	// a device that is still resetting is not opened again at once.
	receiverSettle = 30 * time.Second
	// Sleep for this long when nothing is due. The heartbeat always comes sooner.
	farAway = time.Hour
	// Wait this long after the journal refused a write before trying the same one again.
	writeRetry = 5 * time.Second
)

// Run performs standing duties and commissioned jobs until ctx ends, then closes the
// session cleanly. It can be called once.
func (s *Station) Run(ctx context.Context) error {
	defer close(s.done)
	// Writes must finish even while the station is shutting down.
	disk := context.WithoutCancel(ctx)
	heartbeat := time.NewTicker(s.opts.Config.Heartbeat)
	defer heartbeat.Stop()
	retention := time.NewTicker(s.opts.Config.Retention.Interval)
	defer retention.Stop()
	due := time.NewTimer(farAway)
	defer due.Stop()

	voice := make(chan struct{})
	speaking, hush := context.WithCancel(ctx)
	go func() { defer close(voice); s.speech.Run(speaking) }()
	defer func() { hush(); <-voice }()

	s.prune(disk)
	for {
		s.checkClock(disk)
		s.expire(disk)
		s.endLive()
		s.giveUp(disk)
		s.startDue(ctx, disk)
		due.Reset(s.untilDue())
		select {
		case <-ctx.Done():
			return s.shutdown(disk)
		case <-heartbeat.C:
			s.checkClock(disk)
			s.beat(disk)
			s.forgetSearch()
		case <-retention.C:
			s.prune(disk)
		case r := <-s.results:
			s.land(disk, r)
		case do := <-s.commands:
			s.checkClock(disk)
			do(disk)
		case <-s.attendance:
		case <-s.found:
			s.endSearch()
		case <-due.C:
			s.examine(disk)
		}
	}
}

func (s *Station) beat(ctx context.Context) {
	now := s.wall()
	err := s.journal.Heartbeat(ctx, now)
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "record the heartbeat", Err: err})
	}
	s.update(func(l *liveState) {
		if l.beatErr = err; err == nil {
			l.heartbeatMS = now.UnixMilli()
		}
	})
}

func (s *Station) prune(ctx context.Context) {
	s.forgetOldPlace(ctx)
	s.forgetOldFindings(ctx)
	s.forgetOldRequests(ctx, s.wall())
	if err := s.journal.EndUnusedCodes(ctx, s.wall()); err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "end codes that nobody used", Err: err})
	}
	if err := s.journal.Prune(ctx, s.wall(), s.keep); err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "remove what is older than its limit", Err: err})
	}
}

// examine looks for signals in a few older spectra that nobody has searched yet. It takes
// little at a time, so that evidence never waits for it.
func (s *Station) examine(ctx context.Context) {
	if !s.unexamined {
		return
	}
	more, err := s.journal.Examine(ctx, s.wall())
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "label older observations. It goes on after a restart", Err: err})
	}
	s.unexamined = more && err == nil
}

// checkClock compares the wall clock with the time that really passed since the last
// check. A jump forward is time nobody watched. A jump back starts a new session.
func (s *Station) checkClock(ctx context.Context) {
	now, mono := s.wall(), time.Now()
	last, passed := s.lastWall, mono.Sub(s.lastMono)
	s.lastWall, s.lastMono = now, mono
	moved := now.Sub(last)
	switch {
	case moved < -regressTolerance:
		s.log.Write(logs.ClockWentBack, logs.Fields{From: logs.Stamp(last), To: logs.Stamp(now)})
		if err := s.journal.Regressed(ctx, last, now, passed-moved, s.opts.Version); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "record that the clock went back", Err: err})
			return
		}
		s.newSession(now)
		s.offlineUntil, s.heldUntil = time.Time{}, time.Time{}
		s.reload(ctx) // Deadlines moved back with the clock.
	case moved-passed > skipTolerance, moved > 3*s.opts.Config.Heartbeat:
		s.log.Write(logs.TimeSkipped, logs.Fields{From: logs.Stamp(last), To: logs.Stamp(now)})
		if err := s.journal.Discontinuity(ctx, last, now); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "record a gap", Err: err})
		}
		s.offlineUntil = now
	}
}

// shutdown lets the observations in flight stop, then ends the session. Whatever did not
// finish is recorded as interrupted.
func (s *Station) shutdown(ctx context.Context) error {
	open := s.flights()
	for _, f := range open {
		s.finishFlight(f, "station_stopping")
	}
	grace := time.NewTimer(receiverGrace)
	defer grace.Stop()
	for late, left := false, slices.Clone(open); !late && len(left) > 0; {
		select {
		case r := <-s.results:
			left = slices.DeleteFunc(left, func(f *flight) bool { return f == r.flight })
			if r.err == nil || r.flight.stopping != "" {
				s.land(ctx, r)
			}
		case <-grace.C:
			for _, f := range left {
				s.log.Write(logs.ReceiverNotStopped, logs.Fields{ReceiverID: f.radio.id, JobID: f.jobID, ProfileID: f.profile.ID})
			}
			late = true
		}
	}
	err := s.journal.End(ctx, s.wall())
	for _, f := range open {
		f.cancel()
		s.closeSession(ctx, f) // If it has not landed, the journal now says so.
	}
	if err != nil {
		s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "record that the station stopped", Err: err})
	}
	s.log.Write(logs.StationStopped, logs.Fields{})
	return err
}
