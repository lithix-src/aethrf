package finder

import (
	"slices"
	"strings"
	"testing"
)

func TestAdvice(t *testing.T) {
	telescopic := UsualAntenna
	unknown := Antenna{Name: "Short", Kind: Coiled}
	coiled := Antenna{Name: "Short", Kind: Coiled, FromHz: 400 * mhz, ToHz: 470 * mhz}
	for _, c := range []struct {
		id   string
		a    Antenna
		want []string
	}{
		{"ship-positions", telescopic, []string{"about 45 cm", "made for this range"}},
		{"aircraft-positions", telescopic, []string{"together completely", "not made for this range"}},
		{"cb-radio", telescopic, []string{"out completely", "not made for this range"}},
		{"ship-positions", Antenna{Name: "Any", Kind: Telescopic}, []string{"about 45 cm", "not known"}},
		{"ship-positions", unknown, []string{"fixed", "not known", "one frequency"}},
		{"ship-positions", coiled, []string{"fixed", "not made for this range"}},
		{"sensors-433", coiled, []string{"fixed", "made for this range"}},
		{"ship-positions", Antenna{Name: "Discone", FromHz: 25 * mhz, ToHz: 1300 * mhz}, []string{"made for this range"}},
	} {
		e := Entries[slices.IndexFunc(Entries, func(e Entry) bool { return e.ID == c.id })]
		got := c.a.Advice(e)
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s with %+v: %q lacks %q", c.id, c.a, got, want)
			}
		}
		if c.a.Kind != Telescopic && strings.Contains(got, " cm") {
			t.Errorf("%s with %+v: %q", c.id, c.a, got)
		}
	}
}

// What it takes is said for everyone, whatever antenna they have.
func TestNeedsAssumeNoAntenna(t *testing.T) {
	for _, e := range Entries {
		if strings.Contains(e.Needs, "usual") || strings.Contains(e.Needs, "up to 1 GHz") {
			t.Errorf("%s: %s", e.ID, e.Needs)
		}
	}
}
