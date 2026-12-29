package api

import (
	"strconv"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/same"
)

// warned says in words what weather radio sent. The newest that is no test counts most.
func warned(alerts []evidence.Alert) string {
	serious, newest := 0, evidence.Alert{}
	for _, a := range alerts {
		if a.Kind != string(same.Test) {
			serious, newest = serious+1, a
		}
	}
	switch {
	case len(alerts) == 0:
		return "No warning was sent meanwhile."
	case serious == 0:
		return "A test of the warning system was sent, and no warning."
	case serious == 1:
		return "It sent this: " + newest.Title + ", " + areas(newest) + "."
	}
	return "It sent " + strconv.Itoa(serious) + " messages, the last one: " + newest.Title + ", " + areas(newest) + "."
}

func areas(a evidence.Alert) string {
	if n := len(a.Areas); n > 1 {
		return "for " + a.Areas[0].Title + ", and " + strconv.Itoa(n-1) + " more"
	}
	return "for " + a.Areas[0].Title
}
