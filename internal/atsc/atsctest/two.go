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
	wide := 3 * rate // Holds all four, and what folds.
	x, u := samples(Way{SNR: w.SNR}, lower, wide), samples(Way{SNR: 90}, upper, wide)
	const later, outer = 1555, 3111 // So that no two are the same at the same time.
	x = x[:min(len(x), len(u))-outer]
	gain := math.Pow(10, -w.Weaker/20)
	out := math.Pow(10, w.Outside/20)
	turn := int(wide / 300e3) // Samples in which 300 kHz turn once. Way is tuned so much too low.
	by := make([]complex128, turn)
	for i := range by {
		by[i] = cmplx.Rect(1, 2*math.Pi*float64(i)/float64(turn))
	}
	for i := range x {
		x[i] = x[i]*by[(turn-11)*i%turn] + complex(gain, 0)*u[i]*by[9*i%turn] +
			complex(out, 0)*(u[i+later]*by[(turn-31)*i%turn]+u[i+outer]*by[29*i%turn])
	}
	lowPass(x, wide, w.FilterHz/2)
	return thin(x, 3)
}
