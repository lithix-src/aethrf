package station

import (
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/reception"
)

// waiting is a duty or a commissioned job that wants a radio.
type waiting struct {
	since   time.Time // A duty waits since its slot, and a job since it was requested.
	duty    *duty
	job     journal.Queued // If there is no duty.
	profile profile.Profile
	live    bool
	radios  []*radio // Those that may do it, the preferred one first.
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
			out = append(out, waiting{since: d.next, duty: d, profile: d.profile, radios: radios})
		}
	}
	for _, q := range s.queue {
		p := s.asked(q.ProfileID, q.Overrides)
		if p.Class == "" {
			p.Class = profile.SpectrumSweep // The recipe is gone. The job only ends, and waits for nothing.
		}
		out = append(out, waiting{since: q.Since, job: q, profile: p, live: q.Overrides != nil && q.Overrides.Live, radios: s.candidates(q.ReceiverID, p)})
	}
	slices.SortStableFunc(out, func(a, b waiting) int { return a.since.Compare(b.since) })
	return out
}

// space is what can still be started.
type space struct {
	station  *Station
	taken    map[*radio]bool
	awaited  map[*radio]bool // Somebody earlier in line waits for it.
	decoders int             // How many more may run at the same time.
}

// place is where something can start.
type place struct {
	radio *radio
	joins bool            // It is received together with what the radio receives already,
	piece reception.Piece // in this piece.
	left  time.Duration   // The longest that it can go on then.
}

func (s *Station) space() *space {
	left := s.Limits().Count(limits.Decoders)
	for _, f := range s.flights() {
		if decodes(f.profile.Class) {
			left--
		}
	}
	return &space{s, map[*radio]bool{}, map[*radio]bool{}, left}
}

// decodes says whether something keeps a processor busy, as sound and messages do.
func decodes(c profile.Class) bool { return c != profile.SpectrumSweep }

// give returns where w can start, and takes the place: with a radio that receives it already, and
// otherwise on the first that is free. ok is false if there is none, or if as many decoders run as
// the owner allows.
func (p *space) give(w waiting) (at place, ok bool) {
	decoder := decodes(w.profile.Class)
	if !decoder || p.decoders > 0 {
		at, ok = p.find(w)
	}
	if !ok {
		for _, r := range w.radios {
			p.awaited[r] = true
		}
		return place{}, false
	}
	if decoder {
		p.decoders--
	}
	return at, true
}

func (p *space) find(w waiting) (place, bool) {
	if at, ok := p.together(w, false); ok {
		return at, true
	}
	for _, r := range w.radios {
		if r.free() && !p.taken[r] {
			p.taken[r] = true
			return place{radio: r}, true
		}
	}
	return p.together(w, true) // Only now, because it interrupts something.
}

// together finds a radio that receives already, and is tuned anew for w or not.
func (p *space) together(w waiting, move bool) (place, bool) {
	for _, r := range w.radios {
		if piece, moves, ok := r.fits(w); ok && moves == move {
			if left, ok := p.station.joins(r, w, p.awaited[r]); ok {
				return place{r, true, piece, left}, true
			}
		}
	}
	return place{}, false
}

// wouldWait says whether a request that comes now finds every radio that may do it busy, or
// about to be used by someone who waits already.
func (s *Station) wouldWait(next waiting, now time.Time) bool {
	free := s.space()
	for _, w := range s.line(now) {
		free.give(w)
	}
	step := s.stepFlight() // It gives way, unless somebody else waits for that already.
	yields := step != nil && !free.awaited[step.radio] && slices.Contains(next.radios, step.radio)
	_, ok := free.give(next)
	return !ok && !yields || time.Now().Before(s.pausedUntil)
}

// untilStart is how long nobody can start anything, or a long time if that depends on the end
// of something else.
func (s *Station) untilStart(now time.Time) time.Duration {
	wait, decoders := farAway, s.space().decoders
	for _, w := range s.line(now.Add(farAway)) {
		if decodes(w.profile.Class) && decoders <= 0 {
			continue
		}
		for _, r := range w.radios {
			pause := time.Until(s.pausedUntil)
			if len(r.flights) == 0 {
				wait = min(wait, max(0, w.since.Sub(now), time.Until(r.settledAt), pause))
			} else if _, _, fits := r.fits(w); fits && pause > 0 {
				if _, ok := s.joins(r, w, true); ok {
					wait = min(wait, pause)
				}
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
