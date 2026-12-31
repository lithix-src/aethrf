package refresh

import (
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// State says how far a round or one of its steps is.
type State string

// A round is running, waiting, done or ended, and a step waiting, running, done, failed or skipped.
const (
	Waiting State = "waiting"
	Running State = "running"
	Done    State = "done"
	Ended   State = "ended"
	Failed  State = "failed"
	Skipped State = "skipped"
)

// Reasons that no job has.
const (
	MadeWay         = "made_way"         // The step gave way to someone else, and is taken again.
	Left            = "round_ended"      // The round ended before the step.
	PermissionEnded = "permission_ended" // The credential behind the round ended between two steps.
	MovedOn         = "station_moved"    // The station moved on, so what the round found so far is not from here.
)

// Step is one recipe of a round.
type Step struct {
	Kind                         Kind
	Recipe                       string
	State                        State
	Reason, JobID, ObservationID string
	Seconds                      int // About how long it takes.
}

// Round looks at everything once.
type Round struct {
	ID                 string
	Requested          bool // Somebody asked for it. Otherwise the station began it by itself.
	Who                authority.Attribution
	StartedMS, EndedMS int64 // EndedMS is 0 until it is over.
	State              State
	Reason             string
	Steps              []Step
}

// Over reports whether nothing more comes.
func (r *Round) Over() bool { return r == nil || r.EndedMS != 0 }

// Copy returns one that others may read while this one goes on.
func (r *Round) Copy() *Round {
	if r == nil {
		return nil
	}
	out := *r
	out.Steps = slices.Clone(r.Steps)
	return &out
}

// Current returns the step that runs, or nil.
func (r *Round) Current() *Step {
	if r == nil {
		return nil
	}
	if i := slices.IndexFunc(r.Steps, func(s Step) bool { return s.State == Running }); i >= 0 {
		return &r.Steps[i]
	}
	return nil
}

// End closes the round. Without a reason everything was tried.
func (r *Round) End(now int64, reason string) {
	r.State, r.Reason, r.EndedMS = Done, reason, now
	if reason != "" {
		r.State = Ended
	}
	for i := range r.Steps {
		if s := &r.Steps[i]; s.State == Waiting || s.State == Running {
			s.State, s.Reason, s.JobID = Skipped, Left, ""
		}
	}
}

// Left is how many seconds the rest takes, and Tried how many steps need no more work.
func (r *Round) Left() (seconds, tried int) {
	for _, s := range r.Steps {
		if s.State == Waiting || s.State == Running {
			seconds += s.Seconds
		} else {
			tried++
		}
	}
	return seconds, tried
}

// Seconds is how long a recipe takes, in seconds. A sweep goes over 8 GHz in one, and every step takes a
// moment to begin.
func Seconds(p profile.Profile) int {
	if p.Sweep != nil {
		return 3 + int((p.Sweep.StopHz-p.Sweep.StartHz)/1_000_000*int64(p.Sweep.Sweeps)/8000)
	}
	return 3 + p.Seconds()
}

// TakeOver makes a round of the station's own one that somebody asked for, with what they want. What was done
// just now or is under way stays. The rest is still old, so the station does it by itself afterwards.
func (r *Round) TakeOver(next *Round) {
	r.Requested, r.Who = true, next.Who
	at := func(steps []Step, recipe string) int {
		return slices.IndexFunc(steps, func(s Step) bool { return s.Recipe == recipe })
	}
	var out []Step
	for _, s := range r.Steps {
		if s.State == Running && at(next.Steps, s.Recipe) < 0 {
			out = append(out, s)
		}
	}
	for _, s := range next.Steps {
		if i := at(r.Steps, s.Recipe); i >= 0 {
			s = r.Steps[i]
		}
		out = append(out, s)
	}
	r.Steps = out
}
