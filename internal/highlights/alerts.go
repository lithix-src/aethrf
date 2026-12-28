package highlights

import (
	"fmt"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/same"
)

// alerts highlights the warnings of weather radio, and apart from them its tests.
func (f *finder) alerts() {
	hz, tests := f.Recipe.Audio.FrequencyHz, 0
	for i, a := range f.Alerts {
		if a.Kind == string(same.Test) {
			tests++
			continue
		}
		h := Highlight{
			Kind: "alert", Weight: Look, Basis: SenderSaid, FrequencyHz: hz, reachHz: bands.At(hz).ApartHz / 2, Subject: a.Header,
			Sources: []Source{f.own("/alerts/" + strconv.Itoa(i))}, Actions: []string{listen},
			Title:      a.Title,
			Plain:      "Weather radio sent this for " + a.Areas[0].Title + ".",
			Technical:  fmt.Sprintf("SAME, event %s, from %s, issued %s, until %s, %s of 3.", a.Event, a.Station, a.IssuedAt, a.Until, count(a.Copies, "copy", "copies")),
			CannotTell: "Whether it still holds. The spoken words are only in the sound. Ask official sources.",
		}
		if n := len(a.Areas); n > 1 {
			h.Plain = fmt.Sprintf("Weather radio sent this for %s, and %s.", a.Areas[0].Title, count(n-1, "more area", "more areas"))
		}
		if !a.Confirmed {
			h.Plain += " It was heard too badly to be sure of every county and time."
		}
		f.add(h, strconv.Itoa(i))
	}
	if tests > 0 {
		f.add(Highlight{
			Kind: "alert_test", Weight: Notable, Basis: SenderSaid, FrequencyHz: hz, reachHz: bands.At(hz).ApartHz / 2,
			Sources: []Source{f.own("/alerts")}, Actions: []string{listen},
			Title:      "A test of the warning system",
			Plain:      "Weather radio sent " + count(tests, "test", "tests") + ". Nothing is happening. It shows that a warning would be read here.",
			Technical:  "SAME, events of the kind test.",
			CannotTell: "Whether every warning would arrive.",
		}, "")
	}
}
