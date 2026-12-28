package kinds

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
)

// Whatever the band table can call a signal, there is something to look for in it.
func TestEveryBandHasItsOwnKind(t *testing.T) {
	for _, b := range bands.Plan {
		k := At((b.FromHz + b.ToHz) / 2)
		if !slices.Contains(k.Types, b.Type) {
			t.Errorf("%s at %d Hz leads to %q", b.Title, b.FromHz, k.ID)
		}
		if other := At(b.FromHz); other.ID != k.ID {
			t.Errorf("%s begins as %q and goes on as %q", b.Title, other.ID, k.ID)
		}
	}
	if At(2_000_000_000_000).ID != "unknown" || At(1_450_000_000).ID != "unknown" {
		t.Error("a frequency without an entry has to be unknown")
	}
}

func TestEveryKindIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, k := range All {
		if seen[k.ID] {
			t.Errorf("%s is there twice", k.ID)
		}
		seen[k.ID] = true
		for name, text := range map[string]string{
			"title": k.Title, "good": k.Good, "weak": k.Weak, "false": k.False, "empty": k.Empty, "next": k.Next, "time": k.How.Time,
		} {
			if strings.TrimSpace(text) == "" {
				t.Errorf("%s: %s is missing", k.ID, name)
			}
		}
		if len(k.LookFor) == 0 || len(k.Confused) == 0 || len(k.Limits) == 0 {
			t.Errorf("%s: look_for, confused_with and limits each need an entry", k.ID)
		}
		if _, ok := finder.Recipe(k.How.Recipe); !ok {
			t.Errorf("%s: there is no recipe %q", k.ID, k.How.Recipe)
		}
		for _, id := range k.Signals {
			i := slices.IndexFunc(finder.Entries, func(e finder.Entry) bool { return e.ID == id })
			if i < 0 {
				t.Errorf("%s: the finder has no entry %q", k.ID, id)
			}
		}
		if n := len(k.Expect.WidthHz); n != 0 && (n != 2 || k.Expect.WidthHz[0] >= k.Expect.WidthHz[1]) {
			t.Errorf("%s: width_hz is from and to", k.ID)
		}
		for _, s := range k.Expect.Shapes {
			if !slices.Contains([]Shape{Thin, Hill, Block}, s) {
				t.Errorf("%s: no shape %q", k.ID, s)
			}
		}
		for _, p := range k.Expect.Patterns {
			if !slices.Contains([]Pattern{Steady, OnAndOff, Once}, p) {
				t.Errorf("%s: no pattern %q", k.ID, p)
			}
		}
		if m := k.Messages; m != nil {
			if _, ok := bands.ReadingOf(m.Kind); !ok {
				t.Errorf("%s: no messages %q", k.ID, m.Kind)
			}
		}
		for _, l := range k.Limits {
			if l.Says == "" || l.Source != "" && !strings.HasPrefix(l.Source, "https://") {
				t.Errorf("%s: %+v", k.ID, l)
			}
		}
		// It is read without its heading, so it has to say what was not found.
		if !strings.HasPrefix(k.Empty, "Finding no ") && !strings.HasPrefix(k.Empty, "If no") {
			t.Errorf("%s: %q does not stand alone", k.ID, k.Empty)
		}
		if raw, err := json.Marshal(k); err != nil || len(raw) > 3500 {
			t.Errorf("%s has %d characters, which is too long for a small model (%v)", k.ID, len(raw), err)
		}
	}
	for _, r := range bands.Readings {
		if _, ok := Reads(r.Kind); !ok {
			t.Errorf("nothing says how to judge %s", r.Kind)
		}
	}
}

func TestWordsAndFrequenciesLeadToAKind(t *testing.T) {
	for q, want := range map[string]string{
		"fm": "fm-radio", "94.9": "fm-radio", "162.55 MHz": "weather-radio", "ships": "ship-messages", "police": "two-way-radio",
		"wifi": "wifi-bluetooth", "gps": "satellite-navigation", "137.9": "weather-satellite", "403": "weather-balloon", "1450 MHz": "unknown",
	} {
		if got := Find(q); len(got) == 0 || !slices.ContainsFunc(got, func(k Kind) bool { return k.ID == want }) {
			t.Errorf("%q leads to %v, want %s", q, got, want)
		}
	}
	if got := Find("xyzzy"); len(got) != 0 {
		t.Errorf("nothing fits, but %v", got)
	}
}
