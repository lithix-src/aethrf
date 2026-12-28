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
