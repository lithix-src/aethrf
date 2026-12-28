package snapshot

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/library/kinds"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

const (
	kHz = 1_000
	mhz = 1_000_000
)

var start = time.Date(2026, 12, 28, 1, 40, 0, 0, time.UTC)

// air makes spectra with noise as a receiver has it: the power of each bin varies like that
// of a square of a Gaussian, and averaging makes it steadier.
type air struct {
	from, to int64
	width    float64
	sweeps   int
	rng      *rand.Rand
}

func over(from, to int64, width float64, sweeps int) air {
	return air{from, to, width, sweeps, rand.New(rand.NewPCG(7, 11))}
}

// sent is the level above the noise at an offset from a frequency.
type sent struct {
	hz    int64
	above func(off float64) float64
}

func thin(hz int64, db, width float64) sent {
	return sent{hz, func(off float64) float64 { return db - 12*(off/(width/2))*(off/(width/2)) }}
}

// fm falls by 25 dB within 120 kHz, and by 35 dB within 240 kHz.
func fm(hz int64, db float64) sent {
	return sent{hz, func(off float64) float64 {
		if off = math.Abs(off); off <= 120*kHz {
			return db - 25*(off/(120*kHz))*(off/(120*kHz))
		}
		return db - 25 - 10*(off-120*kHz)/(120*kHz) - max(0, off-240*kHz)/(5*kHz)
	}}
}

// channel is a television channel with its pilot, by its lower edge.
func channel(edge int64, db float64) []sent {
	return []sent{{edge + 3*mhz, func(off float64) float64 {
		if math.Abs(off) < 2_690*kHz {
			return db
		}
		return -100
	}}, thin(edge+309_441, db+14, 6*kHz)}
}

func (a air) look(at time.Time, all ...sent) Frame {
	n := int(float64(a.to-a.from) / a.width)
	db := make([]float64, n)
	for i := range db {
		mid := float64(a.from) + (float64(i)+0.5)*a.width
		power := 1.0
		for _, s := range all {
			// The nearest point of the bin counts, or a line narrower than a bin would be lost.
			off := math.Abs(mid - float64(s.hz))
			power += math.Pow(10, s.above(max(0, off-a.width/2))/10)
		}
		sum := 0.0
		for range a.sweeps {
			sum += a.rng.ExpFloat64()
		}
		db[i] = -70 + 10*math.Log10(power*sum/float64(a.sweeps))
	}
	offset, scale, data := spectrum.Quantize(db)
	return Frame{At: at, Spectrum: evidence.Spectrum{StartHz: a.from, BinWidthHz: a.width, OffsetDB: offset, ScaleDB: scale, Data: data}, Sweeps: a.sweeps}
}

// watch looks 5 times a second. on says what is sent at a moment.
func (a air) watch(seconds float64, on func(t float64) []sent) []Frame {
	var out []Frame
	for t := 0.0; t < seconds; t += 0.2 {
		out = append(out, a.look(start.Add(time.Duration(t*float64(time.Second))), on(t)...))
	}
	return out
}

func near(s Snapshot, hz int64) *Measured {
	i := slices.IndexFunc(s.Signals, func(m Measured) bool { return max(m.FrequencyHz-hz, hz-m.FrequencyHz) < 200*kHz })
	if i < 0 {
		return nil
	}
	return &s.Signals[i]
}

func size(t *testing.T, s Snapshot) int {
	t.Helper()
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return len(raw)
}

func TestFMStationsAreJudgedAsHills(t *testing.T) {
	a := over(87_500*kHz, 108*mhz, 49_019.6, 10)
	s := Of([]Frame{a.look(start, fm(94_900*kHz, 40), fm(99_900*kHz, 28), fm(101_100*kHz, 11), thin(104*mhz, 30, 10*kHz))}, Options{})
	best := s.Signals[0]
	if best.FrequencyHz/(100*kHz) != 949 && best.FrequencyHz/(100*kHz) != 948 || best.Shape != kinds.Hill || best.Fits != Yes || best.Reading != Good || best.Pattern != kinds.NotKnown {
		t.Errorf("strongest %+v", best)
	}
	if best.WidthHz < 100*kHz || best.WidthHz > 450*kHz {
		t.Errorf("width %d", best.WidthHz)
	}
	if w := near(s, 101_100*kHz); w == nil || w.Reading != Weak {
		t.Errorf("weak station %+v", w)
	}
	if odd := near(s, 104*mhz); odd == nil || odd.Fits == Yes || odd.Reading == Good || len(odd.Because) == 0 {
		t.Errorf("a thin line on an even tenth is no station: %+v", odd)
	}
	if s.Found != 4 || s.Kinds[0].KindID != "fm-radio" || !strings.Contains(s.Summary, "94.") {
		t.Errorf("%+v", s)
	}
}

func TestATelevisionChannelIsABlockAlsoWithItsPilot(t *testing.T) {
	a := over(470*mhz, 500*mhz, 24_752.5, 100)
	s := Of([]Frame{a.look(start, append(channel(476*mhz, 20), channel(488*mhz, 25)...)...)}, Options{})
	if s.Found != 2 {
		t.Fatalf("found %+v", s.Signals)
	}
	for _, m := range s.Signals {
		if m.Shape != kinds.Block || m.WidthHz < 4_500*kHz || m.WidthHz > 6_500*kHz || m.Fits != Yes {
			t.Errorf("%+v", m)
		}
	}
}

func TestLooksTellWhatIsSteadyAndWhatRepeats(t *testing.T) {
	a := over(425*mhz, 445*mhz, 98_039.2, 10)
	frames := a.watch(40, func(t float64) []sent {
		out := []sent{thin(441*mhz, 25, 12*kHz)}
		if math.Mod(t, 8) < 0.5 {
			out = append(out, thin(433_920*kHz, 30, 60*kHz))
		}
		if t > 10 && t < 14 {
			out = append(out, thin(446*mhz-3*mhz, 20, 12*kHz))
		}
		return out
	})
	s := Of(frames, Options{})
	if m := near(s, 441*mhz); m == nil || m.Pattern != kinds.Steady || m.SeenIn < 190 {
		t.Errorf("steady %+v", m)
	}
	if m := near(s, 433_920*kHz); m == nil || m.Pattern != kinds.OnAndOff || math.Abs(m.Repeats-8) > 0.3 || m.AboveDB < 24 {
		t.Errorf("repeating %+v", m)
	}
	if m := near(s, 443*mhz); m == nil || m.Pattern != kinds.Once || math.Abs(m.Longest-4) > 0.5 {
		t.Errorf("once %+v", m)
	}
	if s.Looked.Looks != 200 || s.Looked.Seconds < 39 || s.Looked.From != "2026-12-28T01:40:00.000Z" {
		t.Errorf("%+v", s.Looked)
	}
}

// One sweep per look is the noisiest that there is. Nothing may appear from nothing.
func TestNoiseAloneIsNothing(t *testing.T) {
	for _, sweeps := range []int{1, 10} {
		a := over(118*mhz, 137*mhz, 24_752.5, sweeps)
		s := Of(a.watch(20, func(float64) []sent { return nil }), Options{})
		if s.Found != 0 || len(s.Signals) != 0 || len(s.Closer) != 0 {
			t.Errorf("%d sweeps: %+v", sweeps, s.Signals)
		}
		if !strings.Contains(s.Summary, "118 to 137 MHz") || !strings.Contains(s.Empty, "118 to 137 MHz") || !strings.Contains(s.Empty, "other") {
			t.Errorf("an empty look does not say where it looked: %q %q", s.Summary, s.Empty)
		}
		// Models copy the first words, so the range comes first and silence is never claimed.
		if !strings.HasPrefix(s.Summary, "From 118 to 137 MHz") || !strings.HasPrefix(s.Empty, "Only 118 to 137 MHz") || !strings.Contains(s.Summary, "does not mean that nothing was on the air") {
			t.Errorf("an empty look can be read as silence: %q %q", s.Summary, s.Empty)
		}
	}
}

func TestFalseSignalsAreDoubted(t *testing.T) {
	a := over(80*mhz, 200*mhz, 98_039.2, 20)
	s := Of([]Frame{a.look(start, fm(95_100*kHz, 50), thin(190_200*kHz, 14, 20*kHz), thin(140*mhz, 20, 5*kHz), thin(139_300*kHz, 20, 5*kHz))}, Options{})
	for hz, want := range map[int64]Reading{190_200 * kHz: Doubtful, 140 * mhz: Doubtful, 139_300 * kHz: Good} {
		if m := near(s, hz); m == nil || m.Reading != want {
			t.Errorf("%d: want %s: %+v", hz, want, m)
		}
	}
}

func TestLinesOfTheReceiverAreOnlyCounted(t *testing.T) {
	a := over(1_087*mhz, 1_092*mhz, 8*kHz, 1000)
	s := Of([]Frame{a.look(start, thin(1_088*mhz, 30, 8*kHz), thin(1_090*mhz, 15, 500*kHz))}, Options{ReadsMessages: true})
	if s.ByReceiver != 1 || s.Found != 1 || near(s, 1_088*mhz) != nil {
		t.Errorf("%+v", s)
	}
}

// A general look first leads to what nobody has a name for, and never hides the rest.
func TestAGeneralLookIsRankedAndShort(t *testing.T) {
	a := over(1*mhz, 6000*mhz, 98_039.2, 20)
	all := []sent{thin(385*mhz, 18, 30*kHz), thin(1_452*mhz, 25, 30*kHz), thin(1_090*mhz, 14, 900*kHz), thin(433_920*kHz, 15, 50*kHz)}
	for hz := int64(88_100 * kHz); hz < 107*mhz; hz += 1_600 * kHz {
		all = append(all, fm(hz, 30+float64(hz%7)))
	}
	for edge := int64(470 * mhz); edge < 600*mhz; edge += 24 * mhz {
		all = append(all, channel(edge, 15)...)
	}
	s := Of([]Frame{a.look(start, all...)}, Options{})
	if len(s.Signals) != mostSignals || s.Found <= mostSignals {
		t.Errorf("%d of %d signals", len(s.Signals), s.Found)
	}
	sum := 0
	for _, k := range s.Kinds {
		sum += k.Count
	}
	if sum != s.Found {
		t.Errorf("the kinds count %d of %d", sum, s.Found)
	}
	if len(s.Closer) < 4 || s.Closer[0].FrequencyHz/mhz != 1452 && s.Closer[0].FrequencyHz/mhz != 1451 || s.Closer[0].Action != LookCloser || s.Closer[0].Range == nil {
		t.Errorf("look closer %+v", s.Closer)
	}
	if !slices.ContainsFunc(s.Closer, func(c Closer) bool { return c.Action == ReadMessages && c.ProfileID == "find-aircraft-messages" }) {
		t.Errorf("nobody reads the messages: %+v", s.Closer)
	}
	if n := size(t, s); n > 6500 {
		t.Errorf("%d characters are too many for a small model", n)
	}
}

func TestAFullRangeIsCalledCrowded(t *testing.T) {
	a := over(470*mhz, 500*mhz, 24_752.5, 100)
	all := []sent{}
	for edge := int64(470 * mhz); edge < 494*mhz; edge += 6 * mhz {
		all = append(all, channel(edge, 25)...)
	}
	if s := Of([]Frame{a.look(start, all...)}, Options{}); len(s.Warnings) == 0 {
		t.Errorf("no warning: %+v", s)
	}
}

func TestMessagesAreJudgedByTheirRate(t *testing.T) {
	for _, c := range []struct {
		m    Messages
		want Reading
	}{
		{Messages{Kind: "aircraft", Senders: 2, Messages: 35, Seconds: 26}, Weak},
		{Messages{Kind: "aircraft", Senders: 2, Messages: 200, Seconds: 26}, Good},
		{Messages{Kind: "aircraft", HeardOnce: 3, Messages: 3, Seconds: 26}, Weak},
		{Messages{Kind: "ships", Seconds: 120}, Nothing},
		{Messages{Kind: "devices", Senders: 1, Messages: 4, Seconds: 120}, Good},
	} {
		s := Of(nil, Options{Messages: &c.m})
		if s.Messages == nil || s.Messages.Reading != c.want || s.Messages.Because == "" {
			t.Errorf("%+v is %+v", c.m, s.Messages)
		}
		if c.want == Nothing && !strings.Contains(s.Empty, "at anchor") {
			t.Errorf("empty means %q", s.Empty)
		}
	}
}

func TestEarlierScansSayWhetherItWasThere(t *testing.T) {
	a := over(87_500*kHz, 108*mhz, 49_019.6, 10)
	s := Of([]Frame{a.look(start, fm(94_900*kHz, 40))}, Options{EarlierScans: 12, SeenEarlier: func(int64) int { return 11 }})
	if e := s.Signals[0].Earlier; e == nil || e.Scans != 12 || e.SeenIn != 11 {
		t.Errorf("%+v", s.Signals[0])
	}
}
