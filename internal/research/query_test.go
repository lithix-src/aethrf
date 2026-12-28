package research

import "testing"

func TestWhatMayBeSearchedFor(t *testing.T) {
	secret := []string{"0000000000000000a06063c8234e925f", "roof-station"}
	for query, want := range map[string]bool{
		"ACARS 131.550 MHz":              true,
		"what is on 137.9125MHz":         true,
		"NOAA weather radio":             true,
		"signal 200 kHz wide at 98.5":    true,
		"POCSAG 1200 baud":               true,
		"131.550 aircraft":               false,
		"37.8, -122.4":                   false,
		"near 37.80512":                  false,
		"48° north":                      false,
		"hackrf a06063c8234e925f":        false,
		"serial A06063C8":                false,
		"the Roof-Station":               false,
		"see https://example.org/x?y=ab": false,
		"":                               false,
	} {
		if _, why := Allowed(query, secret); (why == "") != want {
			t.Errorf("%q: %q", query, why)
		}
	}
}
