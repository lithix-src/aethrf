package finder

import (
	"fmt"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// AntennaKind is how an antenna is built. Empty means that nobody said it.
type AntennaKind string

// Antenna kinds.
const (
	Telescopic AntennaKind = "telescopic"
	Coiled     AntennaKind = "coiled" // Short and of fixed length: helical, base-loaded.
	OtherKind  AntennaKind = "other"
)

// AntennaKinds lists what an owner can choose.
var AntennaKinds = []AntennaKind{Telescopic, Coiled, OtherKind}

// Antenna is what the owner says is connected. Nothing can recognize it.
type Antenna struct {
	Name string      `json:"name"`
	Kind AntennaKind `json:"kind,omitempty"`
	// The range that it is made for. Both are 0 if nobody knows it.
	FromHz int64 `json:"from_hz,omitempty"`
	ToHz   int64 `json:"to_hz,omitempty"`
}

// UsualAntenna is what most people have on a HackRF. Its maker names this range.
var UsualAntenna = Antenna{Name: "ANT500", Kind: Telescopic, FromHz: 75 * mhz, ToHz: 1_000 * mhz}

// Fit says whether an antenna is made for an entry: fits, partly, outside or unknown.
func (a Antenna) Fit(e Entry) string {
	switch {
	case a.ToHz == 0:
		return "unknown"
	case a.FromHz <= e.FromHz && a.ToHz >= e.ToHz:
		return "fits"
	case a.FromHz < e.ToHz && a.ToHz > e.FromHz:
		return "partly"
	}
	return "outside"
}

// Advice says what to expect of this antenna for an entry, and how long to make it.
func (a Antenna) Advice(e Entry) string {
	out := map[string]string{
		"fits":    "Your antenna is made for this range.",
		"partly":  "Your antenna is made for part of this range.",
		"outside": "Your antenna is not made for this range. Strong signals can still arrive.",
		"unknown": "It is not known which range your antenna is made for. Only a look can tell whether it works here.",
	}[a.Fit(e)]
	switch a.Kind {
	case Telescopic:
		return out + " " + length(e)
	case Coiled:
		out += " Its length is fixed, so there is nothing to adjust."
		if a.Fit(e) != "fits" {
			out += " Such a short, coiled antenna is best near one frequency, and weaker the further away a signal is from it."
		}
	}
	return out
}

// length says how far to pull out a telescopic antenna: about a quarter of the wavelength.
func length(e Entry) string {
	const shortest, longest = 20, 90 // What such antennas usually reach, in cm.
	middle := (e.FromHz + e.ToHz) / 2
	cm := 7_125 * mhz / middle
	switch cm = (cm + 2) / 5 * 5; {
	case cm < shortest:
		return "Push it together completely."
	case cm > longest:
		return "Pull it out completely."
	}
	return fmt.Sprintf("Pull it out to about %d cm.", cm)
}

// Ranks order the finder, best first.
var Ranks = []string{"active_now", "good_start", "worth_a_try", "needs_more"}

// Rank says where an entry belongs, for someone who has this antenna. If its range is not
// known, only the entry counts.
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
	switch a.Fit(e) {
	case "outside":
		out += " The antenna is not made for this range."
	case "unknown":
		out += " It is not known which range the antenna is made for, so it may be a weak one here."
	}
	if e.Type == bands.Satellite {
		out += " Satellites need an antenna with a free view of the sky."
	}
	return out
}
