package station

import (
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// waiting is a duty or a commissioned job that wants a radio.
type waiting struct {
	since  time.Time // A duty waits since its slot, and a job since it was requested.
	duty   *duty
	job    journal.Queued // If there is no duty.
	radios []*radio       // Those that may do it, the preferred one first.
}

// line lists who wants a radio by a moment, whoever has waited longest first. A tie goes to
// the duty, in the order of the config, so the order is always the same.
func (s *Station) line(by time.Time) []waiting {
	var out []waiting
	for _, d := range s.duties {
		if !d.next.After(by) {
			radios := s.candidates(d.ReceiverID, d.profile)
			if d.ReceiverID == "" {
				radios = radios[:1] // Its records must be comparable, so it never moves to another one.
			}
			out = append(out, waiting{since: d.next, duty: d, radios: radios})
		}
	}
	for _, q := range s.queue {
		out = append(out, waiting{since: q.Since, job: q, radios: s.candidates(q.ReceiverID, s.asked(q.ProfileID, q.Overrides))})
	}
	slices.SortStableFunc(out, func(a, b waiting) int { return a.since.Compare(b.since) })
	return out
}

// pick returns the first radio of these that is free and not taken, or nil.
func pick(from []*radio, taken map[*radio]bool) *radio {
	for _, r := range from {
		if r.free() && !taken[r] {
			return r
		}
	}
	return nil
}

// wouldWait says whether a request that comes now finds every radio that may do it busy, or
// about to be used by someone who waits already.
func (s *Station) wouldWait(from []*radio, now time.Time) bool {
	taken := map[*radio]bool{}
	for _, w := range s.line(now) {
		if r := pick(w.radios, taken); r != nil {
			taken[r] = true
		}
	}
	return time.Now().Before(s.pausedUntil) || pick(from, taken) == nil
}

// untilStart is how long nobody can start anything, or a long time if that depends on the end
// of something else.
func (s *Station) untilStart(now time.Time) time.Duration {
	wait := farAway
	for _, w := range s.line(now.Add(farAway)) {
		for _, r := range w.radios {
			if r.flight == nil {
				wait = min(wait, max(0, w.since.Sub(now), time.Until(r.settledAt), time.Until(s.pausedUntil)))
			}
		}
	}
	return wait
}

// asked is a recipe with the settings of one job. If they do not fit any more, starting it says so.
func (s *Station) asked(profileID string, o *profile.Overrides) profile.Profile {
	p := s.profiles[profileID]
	if o != nil {
		if own, err := p.With(*o); err == nil {
			return own
		}
	}
	return p
}
