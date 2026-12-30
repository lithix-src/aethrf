package vector

import (
	"math"
	"math/rand/v2"
	"testing"
)

func some(n int) []complex64 {
	r := rand.New(rand.NewPCG(uint64(n), 7)) //nolint:gosec // Made-up samples.
	out := make([]complex64, n)
	for i := range out {
		out[i] = complex(float32(r.NormFloat64()), float32(r.NormFloat64()))
	}
	return out
}

func alike(t *testing.T, what string, n int, plain, fast []complex64) {
	t.Helper()
	for i := range plain {
		d := plain[i] - fast[i]
		if math.Hypot(float64(real(d)), float64(imag(d))) > 2e-5 {
			t.Fatalf("%s of %d: value %d is %v, and %v in plain Go", what, n, i, fast[i], plain[i])
		}
	}
}

// both runs f in plain Go, and as this processor does it.
func both(t *testing.T, f func() []complex64) (plain, fast []complex64) {
	t.Helper()
	if !hasWide() {
		t.Skip("This processor runs the plain loops only.")
	}
	setWide(false)
	defer setWide(true)
	plain = f()
	setWide(true)
	return plain, f()
}

func TestFastLoopsDoTheSameAsPlainOnes(t *testing.T) {
	for _, n := range []int{8, 24, 32} {
		taps := make([]float32, n)
		for i, v := range some(n) {
			taps[i] = real(v)
		}
		plain, fast := both(t, func() []complex64 { return []complex64{Filter(taps, some(n + 1)[1:])} })
		alike(t, "Filter", n, plain, fast)
	}
	for _, n := range []int{0, 1, 3, 4, 7, 64, 1023} {
		plain, fast := both(t, func() []complex64 {
			out := make([]complex64, n)
			Mul(out, some(n), some(n + 1)[1:])
			return out
		})
		alike(t, "Mul", n, plain, fast)
	}
	for _, n := range []int{0, 1, 3, 4, 7, 64, 255, 256} {
		plain, fast := both(t, func() []complex64 {
			x, w := some(n), complex(float32(math.Cos(1)), float32(math.Sin(1)))
			Turn(x, w, complex(float32(math.Cos(0.3)), float32(math.Sin(0.3))))
			return x
		})
		alike(t, "Turn", n, plain, fast)
		plain, fast = both(t, func() []complex64 {
			w, weight := some(n), make([]float32, n)
			for i, v := range some(n + 2)[2:] {
				weight[i] = real(v)
			}
			Learn(w, some(n + 1)[1:], some(n + 3)[3:], weight, 0.04)
			return w
		})
		alike(t, "Learn", n, plain, fast)
	}
	for _, n := range []int{4, 16, 28, 256, 2048} {
		w := [3][]complex64{some(n)[:n/4], some(n + 1)[:n/4], some(n + 2)[:n/4]}
		plain, fast := both(t, func() []complex64 {
			out := make([]complex64, n)
			First(out, some(n), &w)
			return out
		})
		alike(t, "First", n, plain, fast)
	}
	for _, n := range []int{16, 64, 512, 2048} {
		for stretch := 1; stretch <= n/4; stretch *= 4 {
			w := some(3 * n / 4 / stretch)
			plain, fast := both(t, func() []complex64 {
				out := make([]complex64, n)
				Stage(out, some(n), w, stretch)
				return out
			})
			alike(t, "Stage", n, plain, fast)
		}
	}
}

// A loop that writes too far would destroy what lies behind.
func TestNothingIsWrittenBehindTheEnd(t *testing.T) {
	const n = 64
	const mark = complex64(1234)
	w := [3][]complex64{some(n), some(n), some(n)}
	for name, f := range map[string]func(out []complex64){
		"Mul":   func(out []complex64) { Mul(out[:n-1], some(n), some(n)) },
		"Turn":  func(out []complex64) { Turn(out[:n-1], 1, 1) },
		"Learn": func(out []complex64) { Learn(out[:n-1], some(n), some(n), make([]float32, n), 1) },
		"First": func(out []complex64) { First(out[:n], some(n), &w) },
		"Stage": func(out []complex64) { Stage(out[:n], some(n), some(3*n), 4) },
	} {
		out := make([]complex64, n+8)
		for i := range out {
			out[i] = mark
		}
		f(out)
		for i, v := range out[n:] {
			if v != mark {
				t.Errorf("%s wrote %d behind the end", name, i)
			}
		}
	}
}
