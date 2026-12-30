// Package refresh knows how to look again at everything that can be received here, how old each part
// is, and what counts as news. It is pure.
package refresh

import (
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/finder"
)

// Kind is a part of what can be received.
type Kind string

// The kinds, in the order in which they are looked at: the quick ones first.
const (
	Television   Kind = "television"
	FMRadio      Kind = "fm_radio"
	WeatherRadio Kind = "weather_radio"
	Aircraft     Kind = "aircraft"
	Ships        Kind = "ships"
	Sensors      Kind = "sensors"
	Everything   Kind = "everything"
)

const (
	// Days is how far back a look counts.
	Days = 7
	// Least is the shortest time between two rounds of the station's own.
	Least = 10 * time.Minute
	// Most is the longest.
	Most = 24 * time.Hour
	// Usual is how often it looks if nobody chose something else.
	Usual = 30 * time.Minute
)

// About is a kind with its recipes.
type About struct {
	Kind  Kind
	Title string
	// Recipes look at all of it, one step each.
	Recipes []string
	// Longer listen for the same as the first recipe, and for longer. They are looks, too.
	Longer []string
}

// Kinds lists all.
var Kinds = []About{
	{Television, "Television", []string{"find-television-uhf", "find-television-vhf", "find-television-low"}, nil},
	{FMRadio, "FM radio", []string{"find-fm-radio"}, nil},
	{WeatherRadio, "NOAA weather radio", []string{"find-weather-radio"}, nil},
	{Aircraft, "Aircraft", []string{"find-aircraft-short"}, []string{"find-aircraft-messages"}},
	{Ships, "Ships", []string{"find-ship-short"}, []string{"find-ship-messages"}},
	{Sensors, "Sensors and remotes", []string{"find-devices-433-short"}, []string{"find-devices-433"}},
	{Everything, "Everything else", []string{finder.Check}, nil},
}

// Of returns a kind.
func Of(k Kind) (About, bool) {
	i := slices.IndexFunc(Kinds, func(a About) bool { return a.Kind == k })
	if i < 0 {
		return About{}, false
	}
	return Kinds[i], true
}

// Looks is when each recipe ended the last time, in milliseconds.
type Looks map[string]int64

// At returns the oldest of the newest looks at a kind, or 0 if a part of it was not looked at. Only
// recipes that can run count.
func (a About) At(looks Looks, can func(recipe string) bool) int64 {
	out := int64(0)
	for i, r := range a.Recipes {
		if !can(r) {
			continue
		}
		at := looks[r]
		if i == 0 {
			for _, l := range a.Longer {
				at = max(at, looks[l])
			}
		}
		if at == 0 {
			return 0
		}
		if out == 0 || at < out {
			out = at
		}
	}
	return out
}

// Can says whether any recipe of a kind can run.
func (a About) Can(can func(recipe string) bool) bool { return slices.ContainsFunc(a.Recipes, can) }

// Due returns when a kind is so old that a round has to begin, or 0 if nothing can be looked at. A kind
// that nobody looked at is due at once, which is 1.
func Due(looks Looks, can func(string) bool, every time.Duration) int64 {
	out := int64(0)
	for _, a := range Kinds {
		if !a.Can(can) {
			continue
		}
		at := a.At(looks, can)
		if at == 0 {
			return 1
		}
		if at += every.Milliseconds(); out == 0 || at < out {
			out = at
		}
	}
	return out
}

// Old returns the kinds that a round of the station's own looks at: not those that somebody looked at
// lately, so that the next round has them all again.
func Old(looks Looks, can func(string) bool, every time.Duration, now int64) []Kind {
	var out []Kind
	for _, a := range Kinds {
		if at := a.At(looks, can); a.Can(can) && now-at >= every.Milliseconds()/2 {
			out = append(out, a.Kind)
		}
	}
	return out
}

// Recipes lists every recipe that counts as a look.
func Recipes() []string {
	var out []string
	for _, a := range Kinds {
		out = append(append(out, a.Recipes...), a.Longer...)
	}
	return out
}
