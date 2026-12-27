package adsb

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lithix-src/aetherrf/internal/adsb/adsbtest"
)

// path makes samples as an antenna in a city gets them: noise, an aircraft that is off its
// frequency, and its echo half a microsecond later. Whatever is too strong is cut off.
type path struct {
	noise, snrDB, offHz, echo float64
}

func (p path) samples(sent [][]byte, random *rand.Rand) []byte {
	const late = RateHz / 2_000_000
	clean := adsbtest.IQ(sent, 100, 0, random)
	level := p.noise * math.Sqrt2 * math.Pow(10, p.snrDB/20) / 100
	wave := make([]complex128, len(clean)/2)
	for k := range wave {
		sin, cos := math.Sincos(2 * math.Pi * p.offHz * float64(k) / RateHz)
		wave[k] = complex(float64(int8(clean[2*k])), float64(int8(clean[2*k+1]))) * complex(level*cos, level*sin) //nolint:gosec // They are signed bytes.
	}
	digit := func(v float64) byte {
		return byte(int8(max(-128, min(127, math.Round(v+p.noise*random.NormFloat64()))))) //nolint:gosec // It is cut off before.
	}
	out := make([]byte, 0, len(clean))
	for k, v := range wave {
		if k >= late {
			v += wave[k-late] * complex(0, p.echo)
		}
		out = append(out, digit(real(v)), digit(imag(v)))
	}
	return out
}

// share is how many of 100 messages are read.
func (p path) share(t *testing.T) int {
	t.Helper()
	var sent [][]byte
	for range 20 {
		for _, m := range []string{name, odd, even, velocity, "8D485020994409940838175B284F"} {
			sent = append(sent, bytesOf(t, m))
		}
	}
	d, _ := hear(p.samples(sent, rand.New(rand.NewPCG(1, 2))))
	d.Flush()
	return d.Decoded().Messages
}

func TestReadsWeakAndReflectedMessages(t *testing.T) {
	for name, c := range map[string]struct {
		path  path
		least int
	}{
		"weak":                        {path{noise: 2, snrDB: 6.5}, 90},
		"weak, and off its frequency": {path{noise: 2, snrDB: 8, offHz: 1_000_000}, 90},
		"strong, with a strong echo":  {path{noise: 2, snrDB: 30, echo: 0.7}, 95},
		// With 20 dB more gain, which was the first guess, none of these can be read.
		"very strong, at the recipe's gain": {path{noise: 1.2, snrDB: 40, echo: 0.4}, 95},
	} {
		if got := c.path.share(t); got < c.least {
			t.Errorf("%s: %d of 100 messages", name, got)
		} else {
			t.Logf("%s: %d of 100 messages", name, got)
		}
	}
}
