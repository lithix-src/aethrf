package highlights

import (
	"fmt"
	"net/url"
	"time"

	"github.com/lithix-src/aetherrf/internal/changes"
)

const mostSwings = 3

// jumps highlights levels that went up and down again and again. Their usual range is so wide
// that no single scan is outside of it, so the comparison of scans alone would miss them.
func (f *finder) jumps(c *Comparison, recipe string) {
	from := url.Values{"profile_id": {recipe}, "from": {c.From}, "to": {c.To}, "limit": {"200"}}
	h := Highlight{
		Kind: "level_jumps", Weight: Look, Basis: Compared, Sources: []Source{{"/v1/spectra?" + from.Encode(), "/spectra"}},
		Actions: []string{history, watchLive, scanAgain},
	}
	const counts = "A jump counts from 10 dB, if at least 3 scans in a row stay there."
	in := "in the last " + about(c.Span)
	if n := c.Swings.Together; n > 0 {
		h.Title, h.Subject = "Signals jump up and down together", "together"
		h.Plain = fmt.Sprintf("%d of %d signals became much weaker or stronger at the same moments, more than once %s. Separate transmitters rarely do that, so look at this side first.", n, c.Swings.Of, in)
		h.Technical = fmt.Sprintf("Followed %d signals through %d scans. %s", c.Swings.Of, c.Scans+1, counts)
		h.CannotTell = "Why. The station recorded nothing that explains it."
		h.Actions = []string{antenna, scanAgain, watchLive}
		f.add(h, "together")
		return
	}
	for i, s := range c.Swings.Each {
		if i == mostSwings {
			break
		}
		one, low, high := h, s.Jumps[0].ToDB, s.Jumps[0].ToDB
		for _, j := range s.Jumps {
			low, high = min(low, j.FromDB, j.ToDB), max(high, j.FromDB, j.ToDB)
		}
		one.Title = "The level of " + f.near(s.Hz) + " jumps up and down"
		one.Plain = fmt.Sprintf("It became much weaker or stronger %d times %s, and stayed so for a while each time. %s", len(s.Jumps), in, others(s, c.Swings.Of-1))
		one.Technical = fmt.Sprintf("%d jumps between %.0f and %.0f dB in %d scans. %s %d of %d signals here jumped more than once, and at most %d are listed.",
			len(s.Jumps), low, high, c.Scans+1, counts, len(c.Swings.Each), c.Swings.Of, mostSwings)
		one.CannotTell = "Why. A transmitter that changes and something near this receiver can look the same."
		one.FrequencyHz, one.reachHz = s.Hz, f.reach(s.Hz)
		f.add(one, apart(s.Hz))
	}
}

// others says whether it was alone, which is the first thing to know about its cause.
func others(s changes.Swing, n int) string {
	switch {
	case n == 0:
		return "There is no other steady signal in this range to compare it with."
	case s.With+s.Some == 0:
		return fmt.Sprintf("The %s did not jump with it.", count(n, "other signal", "other signals"))
	case s.With == 0:
		return fmt.Sprintf("%d of %s made some of these jumps too.", s.Some, count(n, "other signal", "other signals"))
	case s.Some == 0:
		return fmt.Sprintf("%d of %s jumped with it.", s.With, count(n, "other signal", "other signals"))
	}
	return fmt.Sprintf("%d of %s jumped with it, and %d more made some of these jumps.", s.With, count(n, "other signal", "other signals"), s.Some)
}

func about(d time.Duration) string {
	if d < 2*time.Hour {
		return count(int(d.Round(time.Minute)/time.Minute), "minute", "minutes")
	}
	return count(int(d.Round(time.Hour)/time.Hour), "hour", "hours")
}
