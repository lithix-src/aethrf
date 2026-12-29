package atsctest

import (
	"math"
	"math/cmplx"
)

// Two are stations on neighboring channels, as a HackRF gives them that is tuned to the border
// between them, with two more stations outside. The filter is that of Among.
type Two struct {
	SNR      float64 // Of the lower one, in dB.
	Weaker   float64 // How much weaker the upper one is, in dB. The noise is the same for both.
	Outside  float64 // How much stronger the stations below and above are than the lower one, in dB.
	FilterHz float64
}

// Samples returns 8 bits each. rate must be a multiple of 100 kHz.
//
//go:norace
func (w Two) Samples(lower, upper []float32, rate float64) []byte {
	wide := 2 * rate // Holds all four, and what folds.
	x, u := samples(Way{SNR: w.SNR}, lower, wide), samples(Way{SNR: 90}, upper, wide)
	const later, outer = 1555, 3111 // So that no two are the same at the same time.
	x = x[:min(len(x), len(u))-outer]
	gain := math.Pow(10, -w.Weaker/20)
	out := math.Pow(10, w.Outside/20)
	by := turns(wide)
	turn := len(by)
	for i := range x {
		x[i] = x[i]*by[(turn-33)*i%turn] + complex(gain, 0)*u[i]*by[27*i%turn] +
			complex(out, 0)*(u[i+later]*by[(turn-93)*i%turn]+u[i+outer]*by[87*i%turn])
	}
	lowPass(x, wide, w.FilterHz/2)
	return thin(x, 2)
}

// turns has the values that turn a signal by 100 kHz from one sample to the next. Way is tuned
// 300 kHz too low, so the two channels are 33 below and 27 above the border.
//
//go:norace
func turns(rate float64) []complex128 {
	by := make([]complex128, int(rate/100e3))
	for i := range by {
		by[i] = cmplx.Rect(1, 2*math.Pi*float64(i)/float64(len(by)))
	}
	return by
}

// Twice puts what Way made on both of two neighboring channels, and nothing outside of them. That is
// much quicker than Two, for tests that need no more.
//
//go:norace
func Twice(station []byte, rate float64) []byte {
	by := turns(rate)
	n, turn := len(station)/2, len(by)
	x := make([]complex128, n)
	for i := range x {
		later := (i + n/3) % n
		one := complex(float64(int8(station[2*i])), float64(int8(station[2*i+1])))         //nolint:gosec // They are signed bytes.
		two := complex(float64(int8(station[2*later])), float64(int8(station[2*later+1]))) //nolint:gosec // The same.
		x[i] = one*by[(turn-33)*i%turn] + two*by[27*i%turn]
	}
	return thin(x, 1)
}
