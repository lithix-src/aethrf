package atsc

import "math"

// realFFT transforms between n real values and their spectrum, for half of the work of fft: two
// real values travel as one complex one.
type realFFT struct {
	half *fft
	z    []complex64
	turn []complex64 // One n-th of a turn, times k.
}

func newRealFFT(n int) *realFFT {
	r := &realFFT{half: newFFT(n / 2), z: make([]complex64, n/2), turn: make([]complex64, n/2)}
	for k := range r.turn {
		s, c := math.Sincos(2 * math.Pi * float64(k) / float64(n))
		r.turn[k] = complex(float32(c), float32(s))
	}
	return r
}

// forward gives the whole spectrum of x.
func (r *realFFT) forward(x []float32, out []complex64) {
	z, n := r.z, len(r.z)
	for i := range z {
		z[i] = complex(x[2*i], x[2*i+1])
	}
	r.half.forward(z)
	out = out[:2*n]
	for k, v := range z {
		w := conj(z[(n-k)&(n-1)]) // n is a power of two.
		even, odd := v+w, v-w
		odd = mul(complex(imag(odd), -real(odd)), conj(r.turn[k]))
		out[k] = complex((real(even)+real(odd))/2, (imag(even)+imag(odd))/2)
		out[k+n] = complex((real(even)-real(odd))/2, (imag(even)-imag(odd))/2)
	}
}

// inverse gives the real part of what the inverse of fft makes of y, without the division by n.
func (r *realFFT) inverse(y []complex64, out []float32) {
	z, n := r.z, len(r.z)
	y = y[:2*n]
	for k := range z {
		// Only the part of y counts that is alike on both sides. The other one makes the imaginary part.
		low := y[k] + conj(y[(2*n-k)&(2*n-1)])
		high := y[k+n] + conj(y[n-k])
		sum, apart := low+high, mul(low-high, r.turn[k])
		z[k] = complex((real(sum)-imag(apart))/2, (imag(sum)+real(apart))/2)
	}
	r.half.inverse(z)
	out = out[:2*n]
	for i, v := range z {
		out[2*i], out[2*i+1] = real(v), imag(v)
	}
}
