package hackrf

import (
	"errors"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
)

// setting is how the radio is tuned for a reception.
type setting struct {
	centerHz         int64
	rateHz, filterHz int
	tv               bool
}

// oneOrTwo is the setting for television. It takes in two channels if the center lies between them.
func oneOrTwo(c bands.Television, centerHz int64) setting {
	if centerHz == 0 || centerHz == demod.CenterHz(c.MiddleHz) {
		return setting{demod.CenterHz(c.MiddleHz), atsc.RateHz, atsc.FilterHz, true}
	}
	return setting{centerHz, atsc.PairRateHz, atsc.PairFilterHz, true}
}

// chunk is how many bytes 10 ms of samples have.
func (s setting) chunk() int { return 2 * s.rateHz / 100 }

// holds says whether a whole television channel is taken in.
func (s setting) holds(c bands.Television) bool {
	if s.rateHz != atsc.PairRateHz {
		return s.centerHz == demod.CenterHz(c.MiddleHz)
	}
	away := c.MiddleHz - s.centerHz
	return max(away, -away) == bands.WidthTelevisionHz/2
}

// move is a new setting that waits until the program that receives has ended.
type move struct {
	to   setting
	told chan struct{} // Closed when the program shall end.
}

// ask prepares to tune the radio anew, so that it takes in one more channel. The caller holds r.mu.
// The station asks for that only if everybody here allows it.
func (r *reception) ask(p *part, to setting) error {
	lost := func(c *channel) bool { return c.watched(r.parts) && !to.holds(c.is) }
	if !to.tv || !r.set.tv || slices.ContainsFunc(r.channels, lost) {
		return alone(errors.New("the radio is set for other broadcasts"), true)
	}
	if r.move.to == (setting{}) {
		close(r.move.told)
	}
	r.move.to = to
	p.waits = true
	return nil
}

// moved tunes everybody to the new setting, after the program for the old one has ended. It returns
// false if there is none, or if nobody is left.
func (r *reception) moved() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closing || r.move.to == (setting{}) {
		return false
	}
	r.set, r.move = r.move.to, move{told: make(chan struct{})}
	r.rest, r.since = r.rest[:0], r.upTo
	for _, c := range r.channels {
		c.tune(r.set)
	}
	for _, p := range r.parts {
		p.tune(r.set)
	}
	return true
}

// until is closed when the program shall end, because everybody left or for a move.
func (r *reception) until(ended <-chan struct{}) <-chan struct{} {
	r.mu.Lock()
	told, stop := r.move.told, make(chan struct{})
	r.mu.Unlock()
	go func() {
		defer close(stop)
		select {
		case <-r.finish:
		case <-told:
		case <-ended:
		}
	}()
	return stop
}

// again notes how long nothing came, for everybody who was there before. It is called when samples come.
func (r *reception) again() {
	if r.since.IsZero() || !r.more {
		return
	}
	from := r.since
	r.since = time.Time{}
	r.mu.Lock()
	parts := slices.Clone(r.parts)
	r.mu.Unlock()
	for _, p := range parts {
		p.interrupted(from, r.upTo)
	}
}
