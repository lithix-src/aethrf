package station

import (
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// waiting is a duty or a commissioned job that wants a radio.
type waiting struct {
	since  time.Time // A duty waits since its slot, and a job since it was requested.
	duty   *duty
	job    journal.Queued // If there is no duty.
	class  profile.Class
	radios []*radio // Those that may do it, the preferred one first.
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
			out = append(out, waiting{since: d.next, duty: d, class: d.profile.Class, radios: radios})
		}
	}
	for _, q := range s.queue {
		p := s.asked(q.ProfileID, q.Overrides)
		if p.Class == "" {
			p.Class = profile.SpectrumSweep // The recipe is gone. The job only ends, and waits for nothing.
		}
		out = append(out, waiting{since: q.Since, job: q, class: p.Class, radios: s.candidates(q.ReceiverID, p)})
	}
	slices.SortStableFunc(out, func(a, b waiting) int { return a.since.Compare(b.since) })
	return out
}

// space is what can still be started.
type space struct {
	taken    map[*radio]bool
	decoders int // How many more may run at the same time.
}

func (s *Station) space() *space {
	left := s.Limits().Count(limits.Decoders)
	for _, f := range s.flights() {
		if decodes(f.profile.Class) {
			left--
		}
	}
	return &space{map[*radio]bool{}, left}
}

// decodes says whether something keeps a processor busy, as sound and messages do.
func decodes(c profile.Class) bool { return c != profile.SpectrumSweep }

// give returns the first radio for w that is free, and takes it. It is nil if there is none, or
// if as many decoders run as the owner allows.
func (p *space) give(w waiting) *radio {
	if decodes(w.class) && p.decoders <= 0 {
		return nil
	}
	for _, r := range w.radios {
		if r.free() && !p.taken[r] {
			p.taken[r] = true
			if decodes(w.class) {
				p.decoders--
			}
			return r
		}
	}
	return nil
}

// wouldWait says whether a request that comes now finds every radio that may do it busy, or
// about to be used by someone who waits already.
func (s *Station) wouldWait(next waiting, now time.Time) bool {
	free := s.space()
	for _, w := range s.line(now) {
		free.give(w)
	}
	return time.Now().Before(s.pausedUntil) || free.give(next) == nil
}

// untilStart is how long nobody can start anything, or a long time if that depends on the end
// of something else.
func (s *Station) untilStart(now time.Time) time.Duration {
	wait, decoders := farAway, s.space().decoders
	for _, w := range s.line(now.Add(farAway)) {
		if decodes(w.class) && decoders <= 0 {
			continue
		}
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
