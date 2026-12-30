package atsc

import (
	"math"

	"github.com/lithix-src/aetherrf/internal/vector"
)

// fft transforms 2^n complex values, at least four. The equalizer spends most of its time here, so it
// takes four values at a time and keeps its factors.
type fft struct {
	n     int
	first [3][]complex64 // The factors of the first stage, for the second to fourth value of each butterfly.
	step  [][]complex64  // Those of each later stage, three for each butterfly.
	buf   []complex64
}

func newFFT(n int) *fft {
	f := &fft{n: n, buf: make([]complex64, n)}
	factor := func(i, size int) complex64 {
		s, c := math.Sincos(-2 * math.Pi * float64(i) / float64(size))
		return complex(float32(c), float32(s))
	}
	for i := range n / 4 {
		for k := range f.first {
			f.first[k] = append(f.first[k], factor(i*(k+1), n))
		}
	}
	for size := n / 4; size >= 4; size /= 4 {
		w := make([]complex64, 0, 3*size/4)
		for i := range size / 4 {
			w = append(w, factor(i, size), factor(2*i, size), factor(3*i, size))
		}
		f.step = append(f.step, w)
	}
	return f
}

// forward transforms x in place. It is Stockham's form, which needs no reordering.
func (f *fft) forward(x []complex64) {
	src, dst := x[:f.n], f.buf
	vector.First(dst, src, &f.first)
	src, dst = dst, src
	stride := 4
	for _, w := range f.step {
		vector.Stage(dst, src, w, stride)
		src, dst = dst, src
		stride *= 4
	}
	if stride < f.n { // One factor of two is left.
		half := f.n / 2
		a, b := src[:half], src[half:][:half]
		sum, apart := dst[:half], dst[half:][:half]
		for j, v := range a {
			sum[j], apart[j] = v+b[j], v-b[j]
		}
		src = dst
	}
	if &src[0] != &x[0] {
		copy(x, src)
	}
}

// inverse is forward the other way, without the division by n.
func (f *fft) inverse(x []complex64) {
	for i, v := range x {
		x[i] = complex(imag(v), real(v))
	}
	f.forward(x)
	for i, v := range x {
		x[i] = complex(imag(v), real(v))
	}
}

// mul multiplies without the checks for infinities that Go's own operator makes.
func mul(a, b complex64) complex64 {
	return complex(real(a)*real(b)-imag(a)*imag(b), real(a)*imag(b)+imag(a)*real(b))
}

func conj(a complex64) complex64 { return complex(real(a), -imag(a)) }
