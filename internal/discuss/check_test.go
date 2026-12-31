package discuss

import "testing"

// Sources give frequencies in MHz, and a small model writes some of them down as GHz.
func TestFoundKnowsTheUnit(t *testing.T) {
	known := figures(`{"frequency_mhz":1577.3,"strongest_mhz":2437.0,"above_noise_db":31}`, "What is above 6 GHz?")
	for _, one := range []struct {
		figure, unit string
		want         bool
	}{
		{"1577.3", "MHz", true},
		{"1577.3", "GHz", false},
		{"1.577", "GHz", true},
		{"2.44", "GHz", true},
		{"6", "GHz", true},
		{"31", "dB", true},
		{"32", "dB", false},
	} {
		if got := found(one.figure, one.unit, known); got != one.want {
			t.Errorf("%s %s: %v", one.figure, one.unit, got)
		}
	}
}

// Names of tools go, also half of one while it is written. Numbers of sources and other brackets stay.
func TestTidyLeavesOutTools(t *testing.T) {
	for text, want := range map[string]string{
		"Also quietly [do_on_page], but not now.":         "Also quietly, but not now.",
		"I use (aetherrf_read_mesh) `[start_scan]` here.": "I use here.",
		"It plays [do_on":                  "It plays",
		"It is loud [1] (as usual) [2, 3]": "It is loud [1] (as usual) [2][3]",
	} {
		if got := tidy(text); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}
