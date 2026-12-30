package atsc

import (
	"math/rand/v2"
	"testing"
)

// The short way gives the same as the long one.
func TestRealFFT(t *testing.T) {
	const n = 2048
	rng := rand.New(rand.NewPCG(1, 2))
	long, short := newFFT(n), newRealFFT(n)
	x, want, got := make([]float32, n), make([]complex64, n), make([]complex64, n)
	for i := range x {
		x[i] = float32(rng.NormFloat64())
		want[i] = complex(x[i], 0)
	}
	long.forward(want)
	short.forward(x, got)
	for i := range got {
		if square(got[i]-want[i]) > 1e-5 {
			t.Fatalf("frequency %d: %v, want %v", i, got[i], want[i])
		}
	}
	for i := range want {
		want[i] = complex(float32(rng.NormFloat64()), float32(rng.NormFloat64()))
	}
	short.inverse(want, x)
	long.inverse(want)
	for i, v := range x {
		if d := v - real(want[i]); d*d > 1e-5 {
			t.Fatalf("value %d: %v, want %v", i, v, real(want[i]))
		}
	}
}
