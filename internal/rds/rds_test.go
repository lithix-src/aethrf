package rds

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/rds/rdstest"
)

// send turns groups into the signal behind an FM receiver: sound, pilot and text data.
func send(groups [][4]uint16, noise, wrongClock float64) []float32 {
	wave, out, rng := rdstest.Wave(groups), []float32{}, rand.New(rand.NewPCG(1, 1))
	for n := 0; ; n++ {
		t := float64(n) / RateHz * (1 + wrongClock)
		v, ok := wave(t)
		if !ok {
			return out
		}
		v = 0.04*v + 0.5*math.Sin(2*math.Pi*1000*t) + 0.1*math.Sin(2*math.Pi*19_000*t) + noise*rng.NormFloat64()
		out = append(out, float32(v))
	}
}

func hear(in []float32) evidence.Said {
	d := New()
	for len(in) > 0 { // In pieces of odd lengths.
		n := min(len(in), 3201)
		d.Add(in[:n])
		in = in[n:]
	}
	return d.Said()
}

func station(times int) [][4]uint16 {
	var out [][4]uint16
	for range times {
		out = append(out, rdstest.Name(0x1CF5, 23-1, "KEXP-FM")...)
		out = append(out, rdstest.Text(0x1CF5, 22, false, "Blue Train - John Coltrane")...)
		out = append(out, rdstest.Tags(0x1CF5, 22, 0, 10, 13, 13)...)
	}
	return out
}

func TestReadsNameTextAndSong(t *testing.T) {
	want := evidence.Said{
		ProgramID: "1CF5", CallSign: "KEXP", Name: "KEXP-FM", ProgramType: "Public",
		Text: "Blue Train - John Coltrane", Title: "Blue Train", Artist: "John Coltrane",
	}
	for name, c := range map[string]struct{ noise, clock float64 }{
		"clean": {}, "noisy": {0.05, 0}, "a clock that is 20 millionths fast": {0.01, 20e-6}, "slow": {0.01, -20e-6},
	} {
		got := hear(send(station(4), c.noise, c.clock))
		if got.Groups < 30 {
			t.Errorf("%s: %d groups", name, got.Groups)
		}
		if got.Groups = 0; got != want {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// A wrong letter looks like a fact, so noise must never become one.
func TestNoiseSaysNothing(t *testing.T) {
	rng := rand.New(rand.NewPCG(2, 2))
	in := make([]float32, 30*RateHz)
	for k := range in {
		in[k] = float32(0.3 * rng.NormFloat64())
	}
	if got := hear(in); got != (evidence.Said{}) {
		t.Errorf("%+v", got)
	}
}

// What came only once is not believed, and a new text replaces the old one as a whole.
func TestOnlyWhatIsConfirmedCounts(t *testing.T) {
	once := append(rdstest.Name(0x1CF5, 1, "NEWS 1"), rdstest.Text(0x1CF5, 1, false, "First text")...)
	if got := hear(send(append(once, once[:1]...), 0, 0)); got.Name != "" || got.Text != "" {
		t.Errorf("after one time: %+v", got)
	}
	var both [][4]uint16
	for range 3 {
		both = append(both, rdstest.Text(0x1CF5, 1, false, "A long text about the first song")...)
	}
	both = append(both, rdstest.Text(0x1CF5, 1, true, "Short")...)
	if got := hear(send(both, 0, 0)); got.Text != "A long text about the first song" {
		t.Errorf("a new text that is not confirmed yet: %+v", got)
	}
	both = append(both, append(rdstest.Text(0x1CF5, 1, true, "Short"), rdstest.Text(0x1CF5, 1, true, "Short")...)...)
	if got := hear(send(both, 0, 0)); got.Text != "Short" {
		t.Errorf("a new text: %+v", got)
	}
}

func TestTextIsPlain(t *testing.T) {
	var groups [][4]uint16
	for range 3 {
		groups = append(groups, rdstest.Text(0x1CF5, 0, false, "Caf\x82 \x01\x1b[2J  at   ten\x00")...)
	}
	got := hear(send(groups, 0, 0)).Text
	if got != "Café [2J at ten" {
		t.Errorf("%q", got)
	}
}

func TestCallSigns(t *testing.T) {
	for id, want := range map[uint16]string{
		0x1000: "KAAA", 0x1CF5: "KEXP", 0x54A7: "KZZZ", 0x54A8: "WAAA", 0x994F: "WZZZ",
		0xA1F5: callSign(0x10F5), 0xAF1C: callSign(0x1C00), // Numbers with a zero in those places are sent this way.
		0x0000: "", 0x9950: "", 0xB101: "", 0xE123: "", 0x0ABC: "", 0xA0F5: "",
	} {
		if got := CallSign(id); got != want {
			t.Errorf("%04X: %q, want %q", id, got, want)
		}
	}
}

func callSign(id uint16) string { return CallSign(id) }

func TestEveryProgramTypeIsBounded(t *testing.T) {
	for _, p := range programs {
		if len(p) > 40 || strings.TrimSpace(p) != p {
			t.Errorf("%q", p)
		}
	}
}

func BenchmarkOneSecond(b *testing.B) {
	in := send(station(1), 0.02, 0)[:RateHz]
	d := New()
	for b.Loop() {
		d.Add(in)
	}
}
