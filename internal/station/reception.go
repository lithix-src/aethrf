package station

import (
	"context"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/reception"
)

// shared is a piece of the spectrum that a radio takes in for a commissioned broadcast, and in
// which others can join it.
type shared struct {
	id    string // Empty until a second one joined.
	piece reception.Piece
	gains profile.Gains
	until time.Time // When the last of them must have ended.
	began time.Time // Wall clock.
}

// share lets others join f, if it is a broadcast that somebody asked for and has its radio alone.
func (s *Station) share(f *flight) {
	b, ok := reception.Of(f.profile)
	if !ok || f.dutyID != "" || f.radio.on != nil {
		return
	}
	f.radio.on = &shared{
		piece: reception.Around(f.radio.kind, b), gains: f.profile.Gains(), began: f.started,
		until: f.mono.Add(max(f.lasts(), s.Limits().Time(limits.LiveSession))),
	}
}

// lasts is how long f takes, if nobody ends it earlier.
func (f *flight) lasts() time.Duration {
	if f.live {
		return f.limit
	}
	return time.Duration(f.profile.Seconds()) * time.Second
}

// ending says whether f was told to end.
func (f *flight) ending() bool { return f.stopping != "" || f.finishing != "" }

// fits returns the piece in which r would receive w with what it receives now. moves means that r
// has to be tuned anew for that, which w must allow, and only if everything there is of the same caller.
func (r *radio) fits(w waiting) (piece reception.Piece, moves, ok bool) {
	b, broadcast := reception.Of(w.profile)
	if w.duty != nil || !broadcast || r.on == nil || !r.can(w.profile) || w.profile.Gains() != r.on.gains {
		return piece, false, false
	}
	if r.on.piece.Fits(b) == "" {
		return r.on.piece, false, true
	}
	if w.job.Overrides == nil || !w.job.Overrides.MakeRoom {
		return piece, false, false
	}
	var have []reception.Broadcast
	for _, f := range r.flights {
		if !f.who.Caller(w.job.Who) {
			return piece, false, false
		}
		one, _ := reception.Of(f.profile)
		have = append(have, one)
	}
	piece, ok = reception.Beside(r.kind, have, b)
	return piece, true, ok
}

// joins says how much time there is for w beside what r receives, if it fits. awaited means that
// someone waits for r already, and may not have to wait any longer than now.
func (s *Station) joins(r *radio, w waiting, awaited bool) (left time.Duration, ok bool) {
	if r.on == nil {
		return 0, false
	}
	var latest time.Time
	goesOn := false
	for _, f := range r.flights {
		if f.abandoned {
			return 0, false
		}
		goesOn = goesOn || !f.ending()
		if end := f.mono.Add(f.lasts()); end.After(latest) {
			latest = end
		}
	}
	until := r.on.until
	if awaited && latest.Before(until) {
		until = latest
	}
	left = time.Until(until)
	if w.live {
		return left, goesOn && left >= reception.Shortest
	}
	return left, goesOn && left >= time.Duration(w.profile.Seconds())*time.Second
}

// startTogether records that a waiting job starts on a radio, alone or with what it receives.
func (s *Station) startTogether(disk context.Context, now time.Time, id string, at place) error {
	r := at.radio
	if !at.joins {
		return s.journal.StartQueued(disk, now, id, r.id)
	}
	var others []string
	if r.on.id == "" {
		for _, f := range r.flights {
			others = append(others, f.jobID)
		}
	}
	reception, err := s.journal.Join(disk, now, id, r.id, r.on.id, others)
	if err == nil {
		r.on.id, r.on.piece = reception, at.piece
	}
	return err
}

// leave takes f off its radio.
func (r *radio) leave(f *flight) {
	r.flights = slices.DeleteFunc(slices.Clone(r.flights), func(o *flight) bool { return o == f })
	if len(r.flights) == 0 {
		r.on = nil
	}
}

// showWork tells the API what a radio is doing.
func (s *Station) showWork(r *radio) {
	first, ending := "", len(r.flights) > 0
	for _, f := range r.flights {
		if first == "" {
			first = f.jobID
		}
		ending = ending && f.ending()
	}
	var now *api.Receiving
	if r.on != nil {
		now = &api.Receiving{
			ID: r.on.id, Piece: r.on.piece, Gains: r.on.gains, UntilMS: s.wall().Add(time.Until(r.on.until)).UnixMilli(),
		}
		for _, f := range r.flights {
			b, _ := reception.Of(f.profile)
			one := api.ReceivingJob{ID: f.jobID, FrequencyHz: b.Hz, Who: f.who}
			if f.profile.TV != nil {
				one.Program = f.profile.TV.Program
			}
			now.Jobs = append(now.Jobs, one)
		}
	}
	decoding := 0
	for _, f := range s.flights() {
		if decodes(f.profile.Class) && !s.givesWay(f) {
			decoding++
		}
	}
	s.update(func(l *liveState) { l.decoding = decoding })
	s.show(r.id, func(l *api.Receiver) {
		l.ActiveJobID, l.StopRequested, l.Receiving = first, ending, now
		l.GivesWay = len(r.flights) == 1 && s.givesWay(r.flights[0])
		if first == "" {
			l.SweepsDone, l.SweepsTotal = 0, 0
		}
	})
}
