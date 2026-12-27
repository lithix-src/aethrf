package config

import (
	"strings"
	"testing"
	"time"
)

var harbor = strings.NewReplacer("planes", "ships", "aviation_adsb", "maritime_ais").Replace(planes)

func TestShipProfileDefaultsAreSafe(t *testing.T) {
	c, err := Parse([]byte(strings.Replace(harbor, "SETTINGS", "", 1)), none)
	if err != nil {
		t.Fatal(err)
	}
	p := c.Profiles[0]
	if p.AIS == nil || p.AIS.Seconds != 120 || p.MaxDuration != 150*time.Second {
		t.Fatalf("got %+v", p)
	}
	if g := p.AIS.Gains; g.AmpEnabled || g.BiasTeeEnabled {
		t.Fatalf("the amplifier or the antenna power is on by default: %+v", g)
	}
}

func TestShipProfileRefusesOtherLengthsAndAnyFrequency(t *testing.T) {
	for _, settings := range []string{"seconds: 4", "seconds: 601", "frequency_hz: 161975000"} {
		if _, err := Parse([]byte(strings.Replace(harbor, "SETTINGS", settings, 1)), none); err == nil {
			t.Errorf("%s was accepted", settings)
		}
	}
}
