package demod

import "math"

// fir is a decimating low-pass filter for complex samples or, with q unused, real ones.
type fir struct {
	taps  []float32
	every int       // Keeps one of this many.
	i, q  []float32 // The last samples, oldest first. Longer than taps, to move them rarely.
	skip  int       // Samples until the next output.
}

// lowPass designs a filter with n taps that passes below cutoff and lets 1 through as 1. A
// Blackman window keeps what it stops 70 dB down.
func lowPass(n int, cutoffHz, rateHz float64, every int) *fir {
	taps, sum := make([]float64, n), 0.0
	for k := range taps {
		x := float64(k) - float64(n-1)/2
		v := 2 * cutoffHz / rateHz
		if x != 0 {
			v = math.Sin(2*math.Pi*cutoffHz/rateHz*x) / (math.Pi * x)
		}
		turn := 2 * math.Pi * float64(k) / float64(n-1)
		taps[k] = v * (0.42 - 0.5*math.Cos(turn) + 0.08*math.Cos(2*turn))
		sum += taps[k]
	}
	f := &fir{taps: make([]float32, n), every: every, skip: every}
	for k, v := range taps {
		f.taps[k] = float32(v / sum)
	}
	f.i, f.q = make([]float32, n-1, 4*n), make([]float32, n-1, 4*n)
	return f
}

// complex filters a block and appends the output to outI and outQ.
func (f *fir) complex(inI, inQ, outI, outQ []float32) (i, q []float32) {
	f.i, f.q = append(f.i, inI...), append(f.q, inQ...)
	n := len(f.taps)
	at := f.skip - 1
	for ; at+n <= len(f.i); at += f.every {
		wi, wq := f.i[at:at+n], f.q[at:at+n]
		var si, sq float32
		for k, t := range f.taps {
			si += t * wi[k]
			sq += t * wq[k]
		}
		outI, outQ = append(outI, si), append(outQ, sq)
	}
	keep := len(f.i) - (n - 1)
	f.skip = at - keep + 1
	f.i, f.q = f.i[:copy(f.i, f.i[keep:])], f.q[:copy(f.q, f.q[keep:])]
	return outI, outQ
}

// real filters a block and appends the output to out.
func (f *fir) real(in, out []float32) []float32 {
	f.i = append(f.i, in...)
	n := len(f.taps)
	at := f.skip - 1
	for ; at+n <= len(f.i); at += f.every {
		var s float32
		for k, t := range f.taps {
			s += t * f.i[at+k]
		}
		out = append(out, s)
	}
	keep := len(f.i) - (n - 1)
	f.skip = at - keep + 1
	f.i = f.i[:copy(f.i, f.i[keep:])]
	return out
}

// fft transforms in place. The length is a power of two.
type fft struct{ turn []complex128 }

func newFFT(n int) fft {
	t := make([]complex128, n/2)
	for k := range t {
		s, c := math.Sincos(-2 * math.Pi * float64(k) / float64(n))
		t[k] = complex(c, s)
	}
	return fft{t}
}

func (f fft) run(x []complex128) {
	n := len(x)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		if j ^= bit; i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= n; size *= 2 {
		step := n / size
		for at := 0; at < n; at += size {
			for k := range size / 2 {
				a, b := x[at+k], x[at+k+size/2]*f.turn[k*step]
				x[at+k], x[at+k+size/2] = a+b, a-b
			}
		}
	}
}
