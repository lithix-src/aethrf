package atsctest

import (
	"math"
	"math/cmplx"
)

// Among is a station between two others, on the channels right above and below, as a HackRF gives
// it that takes `rate` samples a second behind its own filter of filterHz. How steep that filter is
// was never measured, so this one is gentle: a Butterworth low pass of the fourth order.
type Among struct {
	SNR      float64 // Of the station in the middle, in dB.
	Stronger float64 // How much stronger the others are, in dB.
	FilterHz float64
}

// Samples returns 8 bits each. The race detector leaves out what makes the signals here: it is the
// input of a test, made by one goroutine, and takes minutes otherwise. rate must be 24 million divided by a whole number.
//
//go:norace
func (a Among) Samples(middle, others []float32, rate float64) []byte {
	const wide = 24e6 // Holds all three.
	x, beside := samples(Way{SNR: a.SNR}, middle, wide), samples(Way{SNR: 60}, others, wide)
	const later = 777 // So that the two others are not the same at the same time.
	x = x[:min(len(x), len(beside)-later)]
	turns := [4]complex128{1, 1i, -1, -1i}
	gain := complex(math.Pow(10, a.Stronger/20), 0)
	for i := range x {
		quarter := turns[i%4] // 6 MHz is a quarter of a turn from one sample to the next.
		x[i] += gain * (beside[i]*quarter + beside[i+later]*cmplx.Conj(quarter))
	}
	lowPass(x, wide, a.FilterHz/2)
	return thin(x, int(wide/rate))
}

// thin keeps every nth sample, with 8 bits.
//
//go:norace
func thin(x []complex128, every int) []byte {
	var power float64
	for i := 0; i < len(x); i += every {
		power += real(x[i])*real(x[i]) + imag(x[i])*imag(x[i])
	}
	level := 30 / math.Sqrt(power/float64(len(x)/every)/2)
	iq := make([]byte, 0, 2*len(x)/every)
	part := func(v float64) byte { return byte(int8(math.Round(min(max(v*level, -128), 127)))) }
	for i := 0; i < len(x); i += every {
		iq = append(iq, part(real(x[i])), part(imag(x[i])))
	}
	return iq
}

//go:norace
func samples(w Way, symbols []float32, rate float64) []complex128 {
	iq := w.Samples(symbols, rate)
	out := make([]complex128, len(iq)/2)
	for i := range out {
		out[i] = complex(float64(int8(iq[2*i]))-3, float64(int8(iq[2*i+1]))-2) //nolint:gosec // They are signed bytes.
	}
	return out
}

//go:norace
func lowPass(x []complex128, rate, hz float64) {
	k := math.Tan(math.Pi * hz / rate)
	for _, angle := range []float64{math.Pi / 8, 3 * math.Pi / 8} {
		q := 2 * math.Cos(angle)
		n := 1 / (1 + k*q + k*k)
		b, a1, a2 := complex(k*k*n, 0), complex(2*(k*k-1)*n, 0), complex((1-k*q+k*k)*n, 0)
		var z1, z2 complex128
		for i, v := range x {
			y := b*v + z1
			z1, z2 = 2*b*v-a1*y+z2, b*v-a2*y
			x[i] = y
		}
	}
}
