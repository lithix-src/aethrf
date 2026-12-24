package station

import (
	"context"
	"time"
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
)

// Run performs standing duties until ctx ends, then closes the session cleanly.
func (s *Station) Run(ctx context.Context) error {
	// Writes must finish even while the station is shutting down.
	disk := context.WithoutCancel(ctx)
	heartbeat := time.NewTicker(s.opts.Config.Heartbeat)
	defer heartbeat.Stop()
	retention := time.NewTicker(s.opts.Config.Retention.Interval)
	defer retention.Stop()
	due := time.NewTimer(farAway)
	defer due.Stop()

	s.prune(disk)
	for {
		s.checkClock(disk)
		s.startDue(ctx, disk)
		due.Reset(s.untilDue())
		var overdue <-chan time.Time
		if s.flight != nil {
			overdue = s.flight.overdue.C
		}
		select {
		case <-ctx.Done():
			return s.shutdown(disk)
		case <-heartbeat.C:
			s.checkClock(disk)
			s.beat(disk)
		case <-retention.C:
			s.prune(disk)
		case r := <-s.results:
			s.land(disk, r)
		case <-overdue:
			s.giveUp(disk)
		case <-due.C:
		}
	}
}

func (s *Station) beat(ctx context.Context) {
	now := s.wall()
	err := s.journal.Heartbeat(ctx, now)
	if err != nil {
		s.log.Error("heartbeat failed", "err", err)
	}
	s.update(func(l *liveState) {
		if l.beatErr = err; err == nil {
			l.heartbeatMS = now.UnixMilli()
		}
	})
}

func (s *Station) prune(ctx context.Context) {
	if err := s.journal.Prune(ctx, s.wall(), s.opts.Config.Retention); err != nil {
		s.log.Error("retention failed, will retry", "err", err)
	}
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
		s.log.Warn("wall clock went back", "before", last, "after", now)
		if err := s.journal.Regressed(ctx, last, now, s.opts.Version); err != nil {
			s.log.Error("could not record the clock step", "err", err)
			return
		}
		s.newSession(now)
		s.offlineUntil = time.Time{}
	case moved-passed > skipTolerance, moved > 3*s.opts.Config.Heartbeat:
		s.log.Warn("time passed that nobody observed", "from", last, "to", now)
		if err := s.journal.Discontinuity(ctx, last, now); err != nil {
			s.log.Error("could not record the gap", "err", err)
		}
		s.offlineUntil = now
	}
}

// shutdown lets an observation in flight stop, then ends the session. Whatever did not
// finish is recorded as interrupted.
func (s *Station) shutdown(ctx context.Context) error {
	if s.flight != nil {
		select {
		case r := <-s.results:
			if r.err == nil {
				s.land(ctx, r)
			}
		case <-time.After(receiverGrace):
			s.log.Error("receiver did not stop in time")
		}
	}
	err := s.journal.End(ctx, s.wall())
	s.log.Info("station stopped", "err", err)
	return err
}
