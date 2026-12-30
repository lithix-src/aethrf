package station

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/refresh"
)

// refreshing is what the station knows about keeping itself current.
type refreshing struct {
	every time.Duration  // 0 is never.
	round *refresh.Round // The newest since the start. Nil if there was none.
	// by asked for the round. It counts only if the round was requested.
	by        authority.Principal
	looks     refresh.Looks
	stale     bool      // looks must be read again.
	notBefore time.Time // The station does not begin a round by itself before it.
}

// goesOn are the faults after which the other steps may still work. After any other the radio cannot be used.
var goesOn = []string{evidence.ReasonAdapterError, evidence.ReasonToolFailure, evidence.ReasonTimeout}

func (s *Station) loadRefresh(ctx context.Context) (err error) {
	if s.fresh.every, err = s.journal.Reader().RefreshEvery(ctx, s.opts.Config.Refresh.Every); err != nil {
		return err
	}
	s.fresh.stale = true
	s.live.movedMS, err = s.journal.Reader().MovedAt(ctx)
	return err
}

// able says whether a radio can run a recipe.
func (s *Station) able(recipe string) bool {
	p := s.profiles[recipe]
	return slices.ContainsFunc(s.radios, func(r *radio) bool { return r.can(p) })
}

// refresh takes the next step of a round, and begins one of the station's own when it is time.
func (s *Station) refresh(ctx, disk context.Context, now time.Time) {
	defer func() { s.showRefresh(now) }()
	s.stepEnded(disk, now)
	if s.held && !s.fresh.round.Over() {
		s.endRound(now, "emergency_stop")
	}
	if s.held || ctx.Err() != nil || time.Now().Before(s.pausedUntil) {
		return
	}
	s.makeWay(disk, now)
	if s.fresh.round.Over() && !s.beginOwn(disk, now) {
		return
	}
	r := s.fresh.round
	if r.Current() != nil {
		return
	}
	if r.Requested {
		if err := s.journal.Reader().StillValid(disk, s.fresh.by, now.UnixMilli()); errors.Is(err, journal.ErrUnauthenticated) {
			s.endRound(now, refresh.PermissionEnded)
			return
		}
	}
	free, left := s.space(), false
	for _, w := range s.line(now) {
		free.give(w)
	}
	for i := range r.Steps {
		step := &r.Steps[i]
		if step.State != refresh.Waiting {
			continue
		}
		left = true
		p := s.profiles[step.Recipe]
		if at, ok := free.give(waiting{since: now, profile: p, radios: s.candidates("", p)}); ok {
			s.takeStep(ctx, disk, now, at, step)
			return
		}
	}
	if !left {
		s.endRound(now, "")
		return
	}
	r.State = refresh.Waiting
}

func (s *Station) takeStep(ctx, disk context.Context, now time.Time, at place, step *refresh.Step) {
	r := s.fresh.round
	id, err := s.journal.Commission(disk, now, journal.Commission{Who: r.Who, ProfileID: step.Recipe, StartWithin: time.Minute, RefreshID: r.ID})
	if errors.Is(err, journal.ErrBudget) {
		s.endRound(now, "budget_exhausted")
		return
	}
	if err != nil {
		s.evidenceWritten(fmt.Errorf("start a step of a refresh: %w", err))
		s.pausedUntil = time.Now().Add(writeRetry)
		return
	}
	r.State, step.State, step.JobID = refresh.Running, refresh.Running, id
	s.startJob(ctx, disk, now, at, journal.Queued{ID: id, ProfileID: step.Recipe, Who: r.Who, Since: now, StartBy: now.Add(time.Minute)})
}

// stepEnded notes what became of the step that was running.
func (s *Station) stepEnded(ctx context.Context, now time.Time) {
	step := s.fresh.round.Current()
	if step == nil || s.flightOf(step.JobID) != nil {
		return
	}
	j, err := s.journal.Reader().Job(ctx, step.JobID)
	if err != nil {
		s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read what became of a step of a refresh", JobID: step.JobID, Err: err})
		s.endRound(now, "journal_error")
		return
	}
	s.fresh.stale = true
	switch {
	case j.State == "succeeded":
		step.State, step.ObservationID = refresh.Done, j.ObservationID
	case j.Reason == refresh.MadeWay:
		step.State, step.JobID = refresh.Waiting, ""
	case j.State == "failed" && slices.Contains(goesOn, j.Reason):
		step.State, step.Reason = refresh.Failed, j.Reason
	case j.State == "failed":
		step.State, step.Reason = refresh.Failed, j.Reason
		s.endRound(now, j.Reason)
	default:
		reason := j.Reason
		if reason == "" {
			reason = j.State
		}
		s.endRound(now, reason)
	}
}

func (s *Station) endRound(now time.Time, reason string) {
	r := s.fresh.round
	r.End(now.UnixMilli(), reason)
	if reason != "" || slices.ContainsFunc(r.Steps, func(o refresh.Step) bool { return o.State == refresh.Failed }) {
		// What was left out is still old, and must not be tried again at once.
		s.fresh.notBefore = now.Add(s.fresh.every)
	}
}

// makeWay stops the step in progress if somebody waits for its radio. It is the only thing that does.
func (s *Station) makeWay(ctx context.Context, now time.Time) {
	f := s.stepFlight()
	if f == nil {
		return
	}
	for _, w := range s.line(now) {
		if w.duty != nil || !slices.Contains(w.radios, f.radio) && (!decodes(w.profile.Class) || !decodes(f.profile.Class)) {
			continue
		}
		if err := s.journal.Withdraw(ctx, now, f.jobID, refresh.MadeWay); err != nil {
			s.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "stop a step of a refresh for someone else", JobID: f.jobID, Err: err})
			return
		}
		s.reload(ctx)
		return
	}
}

// givesWay says whether something is a step of the round, which any request may stop.
func (s *Station) givesWay(f *flight) bool {
	step := s.fresh.round.Current()
	return step != nil && f.jobID == step.JobID && f.stopping == ""
}

// stepFlight is the step in progress, unless it was told to stop.
func (s *Station) stepFlight() *flight {
	step := s.fresh.round.Current()
	if step == nil {
		return nil
	}
	if f := s.flightOf(step.JobID); f != nil && !f.abandoned && f.stopping == "" {
		return f
	}
	return nil
}

// dueRefresh is when the station begins a round by itself, in milliseconds, or 0 if it does not.
func (s *Station) dueRefresh() int64 {
	if s.fresh.every == 0 || s.held {
		return 0
	}
	due := refresh.Due(s.fresh.looks, s.able, s.fresh.every)
	if due == 0 {
		return 0
	}
	return max(due, s.fresh.notBefore.UnixMilli())
}

func (s *Station) beginOwn(ctx context.Context, now time.Time) bool {
	if s.fresh.every == 0 {
		return false
	}
	if s.fresh.stale && !s.readLooks(ctx, now) {
		return false
	}
	if due := s.dueRefresh(); due == 0 || now.UnixMilli() < due {
		return false
	}
	s.fresh.round = s.newRound(now, refresh.Old(s.fresh.looks, s.able, s.fresh.every, now.UnixMilli()), nil)
	return true
}

func (s *Station) readLooks(ctx context.Context, now time.Time) bool {
	r := s.journal.Reader()
	since, err := r.Here(ctx, now.UnixMilli(), refresh.Days)
	var found map[string]journal.Look
	if err == nil {
		found, err = r.NewestBy(ctx, since, refresh.Recipes())
	}
	if err != nil {
		s.log.Write(logs.JournalReadFailed, logs.Fields{Doing: "read when everything was looked at", Err: err})
		s.fresh.notBefore = now.Add(refresh.Least)
		return false
	}
	s.fresh.looks, s.fresh.stale = refresh.Looks{}, false
	for id, l := range found {
		s.fresh.looks[id] = l.At
	}
	return true
}

// newRound has a step for each recipe of these kinds, in the usual order. by is nil for one of the station's own.
func (s *Station) newRound(now time.Time, kinds []refresh.Kind, by *authority.Principal) *refresh.Round {
	r := &refresh.Round{ID: "rfr_" + strings.ToLower(rand.Text()), StartedMS: now.UnixMilli(), State: refresh.Running}
	if by != nil {
		r.Requested, r.Who = true, by.Attribution
	}
	for _, a := range refresh.Kinds {
		if !slices.Contains(kinds, a.Kind) {
			continue
		}
		for _, recipe := range a.Recipes {
			step := refresh.Step{Kind: a.Kind, Recipe: recipe, State: refresh.Waiting, Seconds: refresh.Seconds(s.profiles[recipe])}
			switch {
			case by != nil && !by.MayUse(recipe):
				step.State, step.Reason = refresh.Skipped, "forbidden"
			case !s.able(recipe):
				step.State, step.Reason = refresh.Skipped, "adapter_unavailable"
			}
			r.Steps = append(r.Steps, step)
		}
	}
	return r
}

// showRefresh tells the API how it is.
func (s *Station) showRefresh(now time.Time) {
	shown := api.Refresh{Every: s.fresh.every, Round: s.fresh.round.Copy()}
	if s.fresh.every > 0 && !s.fresh.stale {
		shown.NextMS = s.dueRefresh()
		if shown.NextMS != 0 {
			shown.NextMS = max(shown.NextMS, now.UnixMilli())
		}
	}
	for _, id := range refresh.Recipes() {
		if s.able(id) {
			shown.Able = append(shown.Able, id)
		}
	}
	s.update(func(l *liveState) { l.refresh = shown })
}

// untilRefresh is how long the station can sleep before a round of its own. One that is due waits for a radio, and
// its end wakes the station.
func (s *Station) untilRefresh(now time.Time) time.Duration {
	if s.fresh.stale || !s.fresh.round.Over() {
		return farAway
	}
	if due := time.UnixMilli(s.dueRefresh()); due.After(now) {
		return due.Sub(now)
	}
	return farAway
}
