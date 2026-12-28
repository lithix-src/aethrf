package atsc_test

import (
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
	d := atsc.New(rate, 300e3)
	var out []byte
	for len(iq) > 0 {
		n := min(len(iq), 1<<18)
		out = d.Push(iq[:n], out)
		iq = iq[n:]
	}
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
