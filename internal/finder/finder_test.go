package finder

import (
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
)

func TestEntriesAreComplete(t *testing.T) {
	seen, groups := map[string]bool{}, map[string]bool{}
	for _, g := range Groups {
		groups[g.ID] = true
	}
	for i, e := range Entries {
		if seen[e.ID] || !groups[e.Group] || e.Group == Own || e.FromHz >= e.ToHz {
			t.Errorf("%+v", e)
		}
		seen[e.ID] = true
		if i > 0 && e.FromHz < Entries[i-1].FromHz && e.ToHz < Entries[i-1].FromHz {
			t.Errorf("%s is out of order", e.ID)
		}
		for name, s := range map[string]string{"about": e.About, "look": e.Look, "when": e.When, "needs": e.Needs} {
			if !strings.HasSuffix(s, ".") {
				t.Errorf("%s: %s is %q", e.ID, name, s)
			}
		}
		if err := e.Recipe().Validate(); err != nil {
			t.Errorf("%s: %v", e.ID, err)
		}
		if e.Type == "" {
			continue
		}
		if !slices.ContainsFunc(bands.Within(e.FromHz, e.ToHz), func(b bands.Band) bool { return b.Type == e.Type }) {
			t.Errorf("%s is called %s, but the band table has no such band there", e.ID, e.Type)
		}
	}
}

// What the band table names can be found, so that the two never disagree.
func TestEveryBandHasAnEntry(t *testing.T) {
	for _, b := range bands.Plan {
		if !slices.ContainsFunc(Entries, func(e Entry) bool { return e.FromHz < b.ToHz && e.ToHz > b.FromHz }) &&
			b.Title != "Amateur radio, 160 m" && b.Title != "Two-way radio, federal" && b.Title != "Two-way radio, 800 MHz" && b.Title != "Mobile phones, 850 MHz" && b.FromHz != 1_095*mhz && b.FromHz != 420*mhz {
			t.Errorf("nothing leads to %s", b.Title)
		}
	}
}

func TestOnlyPublicBroadcastsArePlayed(t *testing.T) {
	for _, e := range Entries {
		if (e.View() == "player") != (e.ID == "fm-radio" || e.ID == "weather-radio") {
			t.Errorf("%s opens the %s", e.ID, e.View())
		}
	}
}

func TestCheckCoversEverything(t *testing.T) {
	p, ok := Recipe(Check)
	if !ok || p.Validate() != nil || p.Sweep.StartHz != mhz || p.Sweep.StopHz != 6000*mhz {
		t.Errorf("%+v, %v", p, p.Validate())
	}
}

func TestFrequency(t *testing.T) {
	for q, want := range map[string]int64{"1090": 1090e6, "162.55 MHz": 162_550_000, "2.4ghz": 2.4e9, " 98500 kHz ": 98_500_000, "121500000 Hz": 121_500_000, "fm": 0, "5G": 0, "-3": 0, "99999999999": 0} {
		if got, ok := Frequency(q); got != want || ok != (want != 0) {
			t.Errorf("%q is %d, %v", q, got, ok)
		}
	}
}

func TestRank(t *testing.T) {
	at := func(id string) Entry {
		return Entries[slices.IndexFunc(Entries, func(e Entry) bool { return e.ID == id })]
	}
	for id, want := range map[string]string{"fm-radio": "good_start", "aircraft-voice": "worth_a_try", "wifi-24": "worth_a_try", "gps": "needs_more", "shortwave-31m": "needs_more"} {
		if got := Rank(at(id), UsualAntenna, false); got != want {
			t.Errorf("%s is %s, want %s", id, got, want)
		}
	}
	if got := Rank(at("gps"), UsualAntenna, true); got != "active_now" {
		t.Errorf("active: %s", got)
	}
}
