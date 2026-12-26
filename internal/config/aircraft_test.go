package config

import (
	"strings"
	"testing"
	"time"
)

const planes = `
station_id: roof
mode: hackrf
data_dir: /var/lib/aetherrf
profiles:
  - id: planes
    class: aviation_adsb
    aviation_adsb: { SETTINGS }
`

func TestAircraftProfileDefaultsAreSafe(t *testing.T) {
	c, err := Parse([]byte(strings.Replace(planes, "SETTINGS", "", 1)), none)
	if err != nil {
		t.Fatal(err)
	}
	p := c.Profiles[0]
	if p.ADSB == nil || p.ADSB.Seconds != 30 || p.MaxDuration != time.Minute {
		t.Fatalf("got %+v", p)
	}
	if g := p.ADSB.Gains; g.AmpEnabled || g.BiasTeeEnabled {
		t.Fatalf("the amplifier or the antenna power is on by default: %+v", g)
	}
}

func TestAircraftProfileRefusesOtherLengthsAndAnyFrequency(t *testing.T) {
	for _, settings := range []string{"seconds: 4", "seconds: 301", "frequency_hz: 1090000000"} {
		if _, err := Parse([]byte(strings.Replace(planes, "SETTINGS", settings, 1)), none); err == nil {
			t.Errorf("%s was accepted", settings)
		}
	}
}
