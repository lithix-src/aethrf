package same

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/same/sametest"
)

// long names as many areas as a message can.
var long = "ZCZC-WXR-TOR" + strings.Repeat("-048113", MostAreas) + "+0045-1232145-KFWD/NWS-"

func hear(sound []float32) []evidence.HeardAlert {
	d, out := New(), []evidence.HeardAlert{}
	for piece := range slices.Chunk(sound, 777) {
		d.Add(piece)
		out = append(out, d.Heard()...)
	}
	return out
}

func noisy(sound []float32, level float64) []float32 {
	rng := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // Test data.
	for k := range sound {
		sound[k] += float32(level * rng.NormFloat64())
	}
	return sound
}

func TestAMessageIsHeardAndEnds(t *testing.T) {
	for name, s := range map[string]*sametest.Sound{
		"clean":      {RateHz: RateHz},
		"fast clock": {RateHz: RateHz, Fast: 0.002},
		"slow clock": {RateHz: RateHz, Fast: -0.002},
	} {
		for _, header := range []string{sametest.Test, long} {
			s.PCM = nil
			got := hear(noisy(s.Silence(0.7).Message(header).PCM, 0.1))
			want := []evidence.HeardAlert{
				{Number: 1, Header: header, Copies: 1}, {Number: 1, Header: header, Copies: 2, Confirmed: true},
				{Number: 1, Header: header, Copies: 3, Confirmed: true}, {Number: 1, Ended: true},
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: %+v", name, got)
			}
		}
	}
}

func TestStrongNoiseIsOutvoted(t *testing.T) {
	// 0.5 of tone in noise of 0.6 over 16 kHz.
	s := &sametest.Sound{RateHz: RateHz}
	got := hear(noisy(s.Silence(0.5).Message(sametest.Test).PCM, 0.6))
	if len(got) == 0 {
		t.Fatal("nothing was heard")
	}
	best := got[0]
	for _, a := range got {
		if a.Copies == 3 {
			best = a
		}
	}
	if best.Header != sametest.Test || !best.Confirmed {
		t.Errorf("%+v", best)
	}
}

func TestCopiesAreCompared(t *testing.T) {
	wrong := func(at int) string { return sametest.Test[:at] + "9" + sametest.Test[at+1:] }
	for _, c := range []struct {
		name   string
		copies []string
		want   string
		sure   bool
	}{
		{"one wrong digit in each of two", []string{wrong(14), wrong(20), sametest.Test}, sametest.Test, true},
		{"only one copy", []string{sametest.Test}, sametest.Test, false},
		{"two that differ", []string{sametest.Test, wrong(14)}, sametest.Test, false},
		{"one cut off", []string{sametest.Test[:20], sametest.Test, sametest.Test}, sametest.Test, true},
		{"none of the right form", []string{"ZCZC-WXR-RWT-00603+0100-3621900-KLOX/NWS-"}, "", false},
	} {
		s := (&sametest.Sound{RateHz: RateHz}).Silence(0.5)
		for _, text := range c.copies {
			s.Burst(text).Silence(1)
		}
		var last evidence.HeardAlert
		for _, a := range hear(noisy(s.PCM, 0.05)) {
			last = a
		}
		if last.Header != c.want || last.Confirmed != c.sure {
			t.Errorf("%s: %+v", c.name, last)
		}
	}
}

func TestTwoMessagesAreTwo(t *testing.T) {
	other := strings.Replace(sametest.Test, "RWT", "SVR", 1)
	s := (&sametest.Sound{RateHz: RateHz}).Silence(0.5).Message(sametest.Test).Message(other)
	got := hear(noisy(s.PCM, 0.05))
	if last := got[len(got)-1]; last.Number != 2 || !last.Ended || got[len(got)-2].Header != other {
		t.Errorf("%+v", got)
	}
	// One whose end was missed, and the next a minute later.
	s = (&sametest.Sound{RateHz: RateHz}).Silence(0.5).Burst(sametest.Test).Silence(4).Burst(sametest.Test).Silence(1)
	if got = hear(noisy(s.PCM, 0.05)); len(got) != 2 || got[1].Number != 2 || got[1].Copies != 1 {
		t.Errorf("%+v", got)
	}
}

func TestNoiseAndTonesSayNothing(t *testing.T) {
	s := (&sametest.Sound{RateHz: RateHz}).Silence(30).Tone(5).Burst("NNNN").Silence(1)
	if got := hear(noisy(s.PCM, 0.3)); len(got) != 0 {
		t.Errorf("%+v", got)
	}
}

func TestReadTakesAHeaderApart(t *testing.T) {
	now := time.Date(2026, 12, 28, 19, 2, 0, 0, time.UTC)
	a, ok := Read(sametest.Test, now)
	if !ok || a.Title != "Required Weekly Test" || a.Kind != "test" || a.Sender != "National Weather Service" || a.Station != "KLOX/NWS" {
		t.Fatalf("%+v", a)
	}
	if a.IssuedAt != "2026-12-28T19:00:00.000Z" || a.Until != "2026-12-28T20:00:00.000Z" {
		t.Errorf("from %v until %v", a.IssuedAt, a.Until)
	}
	if len(a.Areas) != 2 || a.Areas[0].Title != "Los Angeles, California" || a.Areas[1].Title != "Ventura, California" {
		t.Errorf("%+v", a.Areas)
	}
}

func TestAreasAndEventsThatAreSpecial(t *testing.T) {
	for code, want := range map[string]string{
		"000000": "All of the United States", "006000": "California", "706037": "Southwest of Los Angeles, California",
		"029510": "St. Louis (city), Missouri", "029189": "St. Louis, Missouri", "006999": "Area 999, California",
		"057655": "Zone 655 in the Pacific off the West Coast", "092000": "Lake Michigan", "099001": "Area 099001",
	} {
		if got := areaOf(code).Title; got != want {
			t.Errorf("%s is %q", code, got)
		}
	}
	for code, want := range map[string]event{"XYW": {"Unknown Warning (XYW)", Warning}, "QQQ": {"Unknown Message (QQQ)", Message}, "TOR": {"Tornado Warning", Warning}} {
		if got := eventOf(code); got != want {
			t.Errorf("%s is %+v", code, got)
		}
	}
	if n := len(states()); n != 56 || len(states()["48"].counties) != 254 {
		t.Errorf("%d states, %d counties of Texas", n, len(states()["48"].counties))
	}
}

func TestTheYearIsTheNearest(t *testing.T) {
	at := func(day string, now time.Time) string {
		a, _ := Read(strings.Replace(sametest.Test, "362", day, 1), now)
		return a.IssuedAt
	}
	newYear := time.Date(2027, 1, 1, 0, 5, 0, 0, time.UTC)
	if got := at("365", newYear); got[:4] != "2026" {
		t.Error(got)
	}
	if got := at("001", newYear.Add(-time.Hour)); got[:4] != "2027" {
		t.Error(got)
	}
	for _, bad := range []string{"000", "366", "367"} {
		if _, ok := Read(strings.Replace(sametest.Test, "362", bad, 1), newYear); ok {
			t.Errorf("day %s exists in 2026 and 2027", bad)
		}
	}
}
