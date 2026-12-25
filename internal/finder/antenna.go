package finder

import "github.com/lithix-src/aetherrf/internal/bands"

// Antenna is what the owner says is connected. Nothing can recognize it.
type Antenna struct {
	Name   string `json:"name"`
	FromHz int64  `json:"from_hz"`
	ToHz   int64  `json:"to_hz"`
}

// UsualAntenna is what most people have on a HackRF. Its maker names this range.
var UsualAntenna = Antenna{Name: "ANT500", FromHz: 75 * mhz, ToHz: 1_000 * mhz}

// Fit says whether an antenna is made for an entry: fits, partly or outside.
func (a Antenna) Fit(e Entry) string {
	switch {
	case a.FromHz <= e.FromHz && a.ToHz >= e.ToHz:
		return "fits"
	case a.FromHz < e.ToHz && a.ToHz > e.FromHz:
		return "partly"
	}
	return "outside"
}

// Ranks order the finder, best first.
var Ranks = []string{"active_now", "good_start", "worth_a_try", "needs_more"}

// Rank says where an entry belongs, for someone who has this antenna.
func Rank(e Entry, a Antenna, active bool) string {
	inside := a.Fit(e) != "outside"
	switch {
	case active:
		return Ranks[0]
	case inside && e.Ease == Easy:
		return Ranks[1]
	case e.Ease == Easy, inside && e.Ease == Possible:
		return Ranks[2]
	}
	return Ranks[3]
}

// Silence explains why nothing was received, without claiming that nothing is there.
func (e Entry) Silence(a Antenna) string {
	out := "Nothing received with this setup. That does not mean that nothing is there."
	if e.Bursts() {
		out += " Signals here are short or rare, and a scan often misses them. Go live to watch for longer."
	}
	if a.Fit(e) == "outside" {
		out += " The antenna is not made for this range."
	}
	if e.Type == bands.Satellite {
		out += " Satellites need an antenna with a free view of the sky."
	}
	return out
}
