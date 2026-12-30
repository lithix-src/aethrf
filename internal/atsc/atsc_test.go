package atsc_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/atsc/atsctest"
)

const rate = 8e6

// read decodes in pieces of the size that the receiver gives, and returns the numbers of the packets that are right.
func read(t *testing.T, iq []byte, sent []byte) (right []int, state atsc.State) {
	t.Helper()
	return readAt(t, rate, iq, sent)
}

func readAt(t *testing.T, rate float64, iq []byte, sent []byte) (right []int, state atsc.State) {
	t.Helper()
	return readFrom(t, rate, 300e3, iq, sent)
}

func readFrom(t *testing.T, rate, hz float64, iq []byte, sent []byte) (right []int, state atsc.State) {
	t.Helper()
	d := atsc.New(rate, hz)
	var out []byte
	for len(iq) > 0 {
		n := min(len(iq), 1<<18)
		out = d.Push(iq[:n], out)
		iq = iq[n:]
	}
	out = d.Flush(out)
	if len(out)%188 != 0 {
		t.Fatalf("%d bytes are no whole packets", len(out))
	}
	for ; len(out) > 0; out = out[188:] {
		p := out[:188]
		if p[1]&0x80 != 0 {
			continue // It says itself that it is damaged.
		}
		i := int(p[4])<<16 | int(p[5])<<8 | int(p[6])
		if (i+1)*188 > len(sent) || string(sent[i*188:][:188]) != string(p) {
			t.Fatalf("a packet that says it is right is not what was sent: % x", p[:8])
		}
		right = append(right, i)
	}
	return right, d.State()
}

// The lines of the table in docs/plans/WP15.md, which another decoder partly failed.
func TestATelevisionStationIsRead(t *testing.T) {
	sent := atsctest.Packets(312 * 9)
	symbols := atsctest.Symbols(sent)
	for name, way := range map[string]atsctest.Way{
		"noise":               {SNR: 17, PPM: 5},
		"clock":               {SNR: 30, PPM: 15},
		"clock the other way": {SNR: 25, PPM: -20},
		"two echoes":          {SNR: 30, Echoes: []atsctest.Echo{{Micros: 0.5, DB: -6, Turns: 0.16}, {Micros: 2, DB: -12, Turns: 0.32}}},
		"late echo":           {SNR: 30, Echoes: []atsctest.Echo{{Micros: 5, DB: -10, Turns: 0.16}}},
		"weak":                {SNR: 20, Level: 6},
		"too strong":          {SNR: 30, Level: 70},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			right, state := read(t, way.Samples(symbols, rate), sent)
			// It needs four fields to find the station, up to one to begin, and two to put the bytes back in order.
			if len(right) < 312*2 {
				t.Fatalf("%d packets, %+v", len(right), state)
			}
			missing := 0
			for i, n := range right[1:] {
				missing += n - right[i] - 1
			}
			if share := float64(missing) / float64(len(right)); share > 0.05 {
				t.Errorf("%.1f %% are missing, %+v", 100*share, state)
			}
			if !state.Locked || math.Abs(state.PPM-way.PPM) > 0.5 {
				t.Errorf("%+v", state)
			}
		})
	}
}

// Without a station there are no packets, and nothing claims to be locked.
func TestNoiseIsNoStation(t *testing.T) {
	iq := make([]byte, 2*rate/2)
	rng := rand.New(rand.NewPCG(1, 1))
	for i := range iq {
		iq[i] = byte(int8(rng.NormFloat64() * 20))
	}
	if right, state := read(t, iq, nil); len(right) > 0 || state.Locked || state.Locks > 0 {
		t.Errorf("%d packets, %+v", len(right), state)
	}
}

// A station that goes away is lost, and found again when it returns.
func TestAStationComesBack(t *testing.T) {
	sent := atsctest.Packets(312 * 9)
	iq := atsctest.Way{SNR: 25}.Samples(atsctest.Symbols(sent), rate)
	silence := make([]byte, 2*rate/4)
	rng := rand.New(rand.NewPCG(1, 1))
	for i := range silence {
		silence[i] = byte(int8(rng.NormFloat64() * 5))
	}
	all := append(append(append([]byte{}, iq...), silence...), iq...)
	if right, state := read(t, all, sent); len(right) < 312*3 || state.Locks != 2 || !state.Locked {
		t.Errorf("%d packets, %+v", len(right), state)
	}
}

// It must not matter at which moment of the signal someone begins to watch. Hardest are the moments
// right before a field sync, which is then the first thing that is seen.
func TestEveryStartIsRead(t *testing.T) {
	sent := atsctest.Packets(312 * 13)
	iq := atsctest.Way{SNR: 25}.Samples(atsctest.Symbols(sent), rate)
	const fieldLasts = 312 * 1.0016 * 832 / atsc.SymbolRate * rate
	for start := range 12 {
		t.Run(fmt.Sprint(start), func(t *testing.T) {
			t.Parallel()
			from := int(fieldLasts * (0.8 + float64(start)/60))
			if right, state := read(t, iq[2*from:][:2*rate*19/100], sent); len(right) < 500 || state.Wrong > 0 {
				t.Errorf("%d packets, %+v", len(right), state)
			}
		})
	}
}

// After a pause it is found again once, however long the pause was, and then stays.
func TestAfterAnyPause(t *testing.T) {
	sent := atsctest.Packets(312 * 10)
	iq := atsctest.Way{SNR: 25}.Samples(atsctest.Symbols(sent), rate)
	for more := range 4 {
		t.Run(fmt.Sprint(more), func(t *testing.T) {
			t.Parallel()
			silence := make([]byte, 2*(rate/4+more*31676))
			rng := rand.New(rand.NewPCG(1, uint64(more)))
			for i := range silence {
				silence[i] = byte(int8(rng.NormFloat64() * 5))
			}
			right, state := read(t, append(append(append([]byte{}, iq...), silence...), iq...), sent)
			if len(right) < 312*5 || state.Locks != 2 || !state.Locked {
				t.Errorf("%d packets, %+v", len(right), state)
			}
		})
	}
}

// A computer that falls behind loses a piece. That costs one search, about 8 of the 13 fields that
// follow here, or 0.2 s. Then the picture goes on.
func TestAfterAJump(t *testing.T) {
	sent := atsctest.Packets(312 * 24)
	iq := atsctest.Way{SNR: 25}.Samples(atsctest.Symbols(sent), rate)
	for more := range 4 {
		t.Run(fmt.Sprint(more), func(t *testing.T) {
			t.Parallel()
			from := len(iq) / 3 &^ 1
			to := from + 2*(rate/20+more*31676)
			right, state := read(t, append(append([]byte{}, iq[:from]...), iq[to:]...), sent)
			if len(right) < 312*5 || state.Locks > 2 || !state.Locked {
				t.Errorf("%d packets, %+v", len(right), state)
			}
		})
	}
}

// A station that is too weak to be read is not the same as none.
func TestAStationThatCannotBeReadIsThere(t *testing.T) {
	sent := atsctest.Packets(312 * 6)
	for name, one := range map[string]struct {
		iq    []byte
		there bool
	}{
		"weak":  {atsctest.Way{SNR: 6}.Samples(atsctest.Symbols(sent), rate), true},
		"noise": {atsctest.Way{SNR: -40}.Samples(atsctest.Symbols(sent), rate), false},
	} {
		right, state := read(t, one.iq, sent)
		if len(right) > 0 || state.There != one.there {
			t.Errorf("%s: %d packets, %+v", name, len(right), state)
		}
	}
}

// Where stations stand together, the one beside can be a hundred times as strong. At RateHz it does
// not fold into the channel, and the radio's filter only has to stop what is further away.
func TestAStationBesideStrongerOnes(t *testing.T) {
	sent, other := atsctest.Packets(312*8), atsctest.Packets(312 * 9)[312*188:]
	middle, others := atsctest.Symbols(sent), atsctest.Symbols(other)
	for name, way := range map[string]atsctest.Among{
		"as strong": {SNR: 20},
		"10 dB":     {SNR: 20, Stronger: 10},
		"20 dB":     {SNR: 25, Stronger: 20},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			way.FilterHz = atsc.FilterHz
			right, state := readAt(t, atsc.RateHz, way.Samples(middle, others, atsc.RateHz), sent)
			if len(right) < 500 || state.Wrong > len(right)/20 {
				t.Errorf("%d packets, %+v", len(right), state)
			}
		})
	}
}

// Two channels are read from one piece of the spectrum. The one above is ten times weaker, or those
// outside are a hundred times as strong.
func TestTwoStationsSideBySide(t *testing.T) {
	const first = 312 * 9 // The number of the first packet of the upper one.
	sent := atsctest.Packets(312 * 17)
	lower, upper := atsctest.Symbols(sent[:312*8*188]), atsctest.Symbols(sent[first*188:])
	for name, way := range map[string]atsctest.Two{
		"unequal":         {SNR: 30, Weaker: 10, Outside: 10},
		"strong outsides": {SNR: 25, Outside: 20},
	} {
		way.FilterHz = atsc.PairFilterHz
		iq := way.Samples(lower, upper, atsc.PairRateHz)
		for side, hz := range map[string]float64{"lower": -3e6, "upper": 3e6} {
			t.Run(name+" "+side, func(t *testing.T) {
				t.Parallel()
				right, state := readFrom(t, atsc.PairRateHz, hz, iq, sent)
				if len(right) < 500 || right[0] >= first != (hz > 0) || state.Wrong > len(right)/20 {
					t.Errorf("%d packets, %+v", len(right), state)
				}
			})
		}
	}
}

func BenchmarkASecond(b *testing.B) {
	symbols := atsctest.Symbols(atsctest.Packets(312 * 41))
	for name, rate := range map[string]float64{"8": 8e6, "12": 12e6} {
		iq := atsctest.Way{SNR: 25}.Samples(symbols, rate)
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				d := atsc.New(rate, 300e3)
				var out []byte
				for x := iq; len(x) > 0; x = x[min(len(x), 1<<18):] {
					out = d.Push(x[:min(len(x), 1<<18)], out[:0])
				}
			}
			b.ReportMetric(float64(len(iq))/2/rate, "s-of-signal/op")
		})
	}
}
