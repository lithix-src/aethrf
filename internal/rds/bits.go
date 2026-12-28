package rds

import "math"

// The rates of the signal. Each bit is sent as a wave that goes up and then down, or the
// other way round, on a carrier at 57 kHz.
const (
	// RateHz is the sample rate that Decoder.Add takes: that of a demodulated FM station.
	RateHz    = 320_000
	carrierHz = 57_000
	bitHz     = carrierHz / 48.0

	every   = 16 // Keeps one of this many samples: 20 kHz.
	slowHz  = RateHz / every
	turn    = 320 // Samples in which the carrier turns a whole number of times.
	taps    = 193
	passHz  = 2_800
	bitLen  = slowHz / bitHz // About 16.8 samples.
	phases  = 32             // Places within a bit at which it can be read.
	forgets = 1.0 / 200      // How fast the best place may change, in bits.
)

// complex64 parts of the signal around the carrier.
type wave struct{ i, q float32 }

// bits turns the signal behind an FM receiver into data bits.
//
// Whether a bit is one shows in whether its wave looks like the one before, so neither the
// phase nor the exact frequency of the carrier has to be known.
type bits struct {
	low      []float32
	sin, cos [turn]float32
	in       []float32 // The newest input, oldest first.
	at       int       // Position in the turn of the first of in.

	shape []float32 // One bit, as it is sent.
	slow  []wave
	// For each place in a bit, how strong its waves are there. The strongest is where bits begin.
	power [phases]float32
	best  int
	since int     // Samples since the last bit.
	clock float64 // Position within a bit, from 0 to 1.
	last  wave
}

func newBits() *bits {
	b := &bits{low: make([]float32, taps), shape: make([]float32, int(math.Round(bitLen)))}
	sum := 0.0
	for k := range b.low {
		x, v := float64(k)-(taps-1)/2, 2.0*passHz/RateHz
		if x != 0 {
			v = math.Sin(2*math.Pi*passHz/RateHz*x) / (math.Pi * x)
		}
		w := 2 * math.Pi * float64(k) / (taps - 1)
		v *= 0.42 - 0.5*math.Cos(w) + 0.08*math.Cos(2*w)
		b.low[k] = float32(v)
		sum += v
	}
	for k := range b.low {
		b.low[k] /= float32(sum)
	}
	for k := range b.shape {
		b.shape[k] = float32(math.Sin(2 * math.Pi * (float64(k) + 0.5) / float64(len(b.shape))))
	}
	for k := range turn {
		s, c := math.Sincos(-2 * math.Pi * carrierHz / RateHz * float64(k))
		b.sin[k], b.cos[k] = float32(s), float32(c)
	}
	return b
}

// add calls each with every bit in the samples.
func (b *bits) add(in []float32, each func(bit uint32)) {
	b.in = append(b.in, in...)
	at := 0
	for ; at+taps <= len(b.in); at += every {
		var w wave
		for k, v := range b.in[at : at+taps] {
			p := (b.at + at + k) % turn
			v *= b.low[k]
			w.i += v * b.cos[p]
			w.q += v * b.sin[p]
		}
		b.slow = append(b.slow, w)
	}
	b.in, b.at = b.in[:copy(b.in, b.in[at:])], (b.at+at)%turn

	n := len(b.shape)
	done := 0
	for ; done+n <= len(b.slow); done++ {
		var w wave
		for k, s := range b.shape {
			w.i += s * b.slow[done+k].i
			w.q += s * b.slow[done+k].q
		}
		b.place(w, each)
	}
	b.slow = b.slow[:copy(b.slow, b.slow[done:])]
}

// place learns where bits begin, and reads one when that place comes by.
func (b *bits) place(w wave, each func(bit uint32)) {
	here := int(b.clock * phases)
	p := &b.power[here]
	*p += (w.i*w.i + w.q*w.q - *p) * forgets * phases / bitLen * 2
	if b.clock += 1 / bitLen; b.clock >= 1 {
		b.clock--
	}
	// Choosing half way between two bits, neither of them is read twice or left out.
	if b.since++; b.since == len(b.shape)/2 {
		for k, v := range b.power {
			if v > b.power[b.best] {
				b.best = k
			}
		}
	}
	if passed := (here - b.best + phases) % phases; float64(passed) >= phases/bitLen || b.since < len(b.shape)/2 {
		return
	}
	b.since = 0
	same := w.i*b.last.i+w.q*b.last.q > 0
	b.last = w
	if same {
		each(0)
	} else {
		each(1)
	}
}
