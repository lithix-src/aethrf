// Package atsctest makes the signal of a television station that does not exist, for tests. It
// follows the standard A/53 by itself and shares no code with the decoder, so a mistake in one
// is not hidden by the same mistake in the other.
package atsctest

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
)

const (
	symbolRate = 4_500_000.0 / 286 * 684
	packet     = 188
)

// Packets makes n packets that count up, with made-up content.
func Packets(n int) []byte {
	rng := rand.New(rand.NewPCG(1, 2))
	out := make([]byte, 0, n*packet)
	for i := range n {
		out = append(out, 0x47, 0x01, 0x00, 0x10|byte(i%16), byte(i>>16), byte(i>>8), byte(i))
		for len(out)%packet != 0 {
			out = append(out, byte(rng.Uint32()))
		}
	}
	return out
}

// Symbols turns packets into what is sent, from the start of a field on. Each value is one of
// the eight levels.
//
//go:norace
func Symbols(ts []byte) []float32 {
	var bytes []byte
	state := uint16(0xf180)
	for i := 0; i*packet < len(ts); i++ {
		if i%312 == 0 {
			state = 0xf180
		}
		word := make([]byte, 0, 207)
		for _, b := range ts[i*packet+1:][:packet-1] {
			word = append(word, b^noise(&state))
		}
		bytes = append(bytes, protect(word)...)
	}
	mixed := make([]byte, len(bytes))
	for i, b := range bytes {
		if to := i + i%52*4*52; to < len(mixed) {
			mixed[to] = b
		}
	}
	var coders [12]coder
	var out []float32
	for f := 0; len(mixed) >= 312*207; f++ {
		data := deal(mixed[:312*207])
		mixed = mixed[312*207:]
		var used [12]int
		out = append(out, sync(f%2 == 1)...)
		for s := range 312 {
			out = append(out, 5, -5, -5, 5)
			for i := range 828 {
				k := (i + s*4) % 12
				out = append(out, coders[k].send(data[k][used[k]]))
				used[k]++
			}
		}
	}
	return out
}

// noise is the sequence that makes the data look random. Its register is the one drawn in the
// standard, with X1 in the lowest bit.
//
//go:norace
func noise(state *uint16) (b byte) {
	for bit, x := range []int{1, 3, 4, 7, 11, 12, 13, 14} {
		b |= byte(*state>>(x-1)&1) << bit
	}
	high := *state >> 15
	*state <<= 1
	if high == 1 {
		*state ^= 0x38cb // X13, X12, X11, X7, X6, X3, X and 1.
	}
	return b
}

// protect appends the 20 bytes that correct errors.
//
//go:norace
func protect(word []byte) []byte {
	generator := []byte{1}
	root := byte(1)
	for range 20 {
		next := append(append([]byte{}, generator...), 0)
		for i, g := range generator {
			next[i+1] ^= product(g, root)
		}
		generator, root = next, product(root, 2)
	}
	rest := append(append([]byte{}, word...), make([]byte, 20)...)
	for i := range word {
		if c := rest[i]; c != 0 {
			for j, g := range generator {
				rest[i+j] ^= product(g, c)
			}
		}
	}
	return append(append([]byte{}, word...), rest[len(word):]...)
}

//go:norace
func product(a, b byte) (p byte) {
	for ; b != 0; b >>= 1 {
		if b&1 == 1 {
			p ^= a
		}
		if a&0x80 != 0 {
			a = a<<1 ^ 0x1d
		} else {
			a <<= 1
		}
	}
	return p
}

// deal gives the bytes of a field to twelve coders, two bits at a time. The first of twelve
// goes to the coder that is first in the segment.
//
//go:norace
func deal(field []byte) (out [12][]byte) {
	for i, b := range field {
		first := i / 12 * 4 / 69 % 3 * 4
		k := (i%12 + first) % 12
		out[k] = append(out[k], b>>6, b>>4&3, b>>2&3, b&3)
	}
	return out
}

// coder is one of the twelve. It mixes in the last upper bit, and adds a third one.
type coder struct{ upper, first, second byte }

//go:norace
func (c *coder) send(two byte) float32 {
	c.upper ^= two >> 1
	level := c.upper<<2 | two&1<<1 | c.second
	c.first, c.second = c.second, c.first^two&1
	return float32(2*int(level) - 7)
}

func sync(inverted bool) []float32 {
	bits := []byte{1, 0, 0, 1}
	long := []byte{0, 0, 0, 0, 0, 0, 0, 1, 0}
	for n := 9; n < 511; n++ {
		long = append(long, long[n-2]^long[n-3]^long[n-5]^long[n-6]^long[n-8]^long[n-9])
	}
	short := []byte{1, 1, 1, 0, 0, 1}
	for n := 6; n < 63; n++ {
		short = append(short, short[n-5]^short[n-6])
	}
	bits = append(append(bits, long...), short...)
	for _, b := range short {
		if inverted {
			b ^= 1
		}
		bits = append(bits, b)
	}
	bits = append(append(bits, short...), 0, 0, 0, 0, 1, 0, 1, 0, 0, 1, 0, 1, 1, 0, 1, 0, 0, 1, 0, 1, 1, 0, 1, 0)
	out := make([]float32, 832)
	for i := range out {
		out[i] = -5
		if i < len(bits) && bits[i] == 1 {
			out[i] = 5
		}
	}
	return out
}

// Echo is a copy that comes later.
type Echo struct{ Micros, DB, Turns float64 }

// Way is what happens between the station and the samples.
type Way struct {
	SNR    float64 // In dB, in the 6 MHz of the channel.
	PPM    float64 // How much too fast the receiver's clock is, at a station on 600 MHz.
	Echoes []Echo
	Level  float64 // Of 127 steps, the mean one that is used. 30 if it is zero.
}

// Samples returns 8 bits each, real and imaginary in turn, as a HackRF gives them that is tuned
// 300 kHz too low.
//
//go:norace
func (w Way) Samples(symbols []float32, rate float64) []byte {
	const reach = 24
	step := symbolRate / (rate * (1 + w.PPM*1e-6))
	n := int(float64(len(symbols)-2*reach) / step)
	paths := append([]Echo{{}}, w.Echoes...)
	// The pulse of a symbol, between -reach and reach, in steps so fine that no other are needed.
	const fine = 64
	pulse := make([]complex128, 2*reach*fine+1)
	for i := range pulse {
		t := float64(i)/fine - reach
		window := (1 + math.Cos(math.Pi*t/reach)) / 2
		pulse[i] = complex(raised(t/2, 0.1152)*window, 0) * cmplx.Exp(complex(0, math.Pi/2*t)) // Its middle is a quarter of the symbol rate above the pilot.
	}
	out := make([]complex128, n)
	var power float64
	for _, p := range paths {
		gain := cmplx.Rect(math.Pow(10, p.DB/20), 2*math.Pi*p.Turns)
		for i := range out {
			at := reach + float64(i)*step - p.Micros*1e-6*symbolRate
			var v complex128
			for k := max(0, int(at)-reach+1); k <= int(at)+reach-1 && k < len(symbols); k++ {
				v += complex(float64(symbols[k])+1.25, 0) * pulse[int((at-float64(k)+reach)*fine+0.5)]
			}
			out[i] += v * gain
		}
	}
	for _, v := range out {
		power += real(v)*real(v) + imag(v)*imag(v)
	}
	power /= float64(n)
	rng := rand.New(rand.NewPCG(3, 4))
	noise := math.Sqrt(power * math.Pow(10, -w.SNR/10) * rate / 6e6 / 2)
	level := w.Level
	if level == 0 {
		level = 30
	}
	level /= math.Sqrt(power / 2)
	off := 300e3 + w.PPM*600
	pilot := off - 3e6 + (6e6-symbolRate/2)/2
	iq := make([]byte, 0, 2*n)
	clip := func(v float64) byte { return byte(int8(math.Round(min(max(v, -128), 127)))) }
	for i, v := range out {
		v += complex(rng.NormFloat64()*noise, rng.NormFloat64()*noise)
		turns := pilot * float64(i) / rate
		v *= cmplx.Rect(level, 2*math.Pi*(turns-math.Trunc(turns)))
		iq = append(iq, clip(real(v)+3), clip(imag(v)+2)) // The receiver adds a constant.
	}
	return iq
}

// raised is the root of a raised cosine.
func raised(t, a float64) float64 {
	if t == 0 {
		return 1 - a + 4*a/math.Pi
	}
	if math.Abs(math.Abs(4*a*t)-1) < 1e-9 {
		return a / math.Sqrt2 * ((1+2/math.Pi)*math.Sin(math.Pi/4/a) + (1-2/math.Pi)*math.Cos(math.Pi/4/a))
	}
	return (math.Sin(math.Pi*t*(1-a)) + 4*a*t*math.Cos(math.Pi*t*(1+a))) / (math.Pi * t * (1 - 16*a*a*t*t))
}
