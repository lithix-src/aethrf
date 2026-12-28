package atsc

import "math"

// fft transforms 2^n complex values. The equalizer spends most of its time here, so it takes
// four values at a time and keeps its factors.
type fft struct {
	n    int
	step [][]complex64 // The factors of each stage, three for each butterfly.
	buf  []complex64
}

func newFFT(n int) *fft {
	f := &fft{n: n, buf: make([]complex64, n)}
	for size := n; size >= 4; size /= 4 {
		w := make([]complex64, 0, 3*size/4)
		for i := range size / 4 {
			for k := 1; k <= 3; k++ {
				s, c := math.Sincos(-2 * math.Pi * float64(i*k) / float64(size))
				w = append(w, complex(float32(c), float32(s)))
			}
		}
		f.step = append(f.step, w)
	}
	return f
}

// forward transforms x in place. It is Stockham's form, which needs no reordering.
func (f *fft) forward(x []complex64) {
	src, dst := x[:f.n], f.buf
	size, stride := f.n, 1
	for _, w := range f.step {
		quarter := size / 4
		if stride == 1 { // The first time each stretch has one value, and a loop over it costs more than it does.
			a, b, c, d := src[:quarter], src[quarter:][:quarter], src[2*quarter:][:quarter], src[3*quarter:][:quarter]
			for i := range a {
				ac, sc := a[i]+c[i], a[i]-c[i]
				bd, sd := b[i]+d[i], b[i]-d[i]
				sd = complex(imag(sd), -real(sd))
				o, by := (*[4]complex64)(dst[4*i:]), (*[3]complex64)(w[3*i:])
				o[0], o[1], o[2], o[3] = ac+bd, mul(sc+sd, by[0]), mul(ac-bd, by[1]), mul(sc-sd, by[2])
			}
			src, dst = dst, src
			size, stride = quarter, 4
			continue
		}
		for i := range quarter {
			w1, w2, w3 := w[3*i], w[3*i+1], w[3*i+2]
			a := src[stride*i:][:stride]
			b := src[stride*(i+quarter):][:stride]
			c := src[stride*(i+2*quarter):][:stride]
			d := src[stride*(i+3*quarter):][:stride]
			o0 := dst[4*stride*i:][:stride]
			o1 := dst[stride*(4*i+1):][:stride]
			o2 := dst[stride*(4*i+2):][:stride]
			o3 := dst[stride*(4*i+3):][:stride]
			for j := range a {
				ac, sc := a[j]+c[j], a[j]-c[j]
				bd, sd := b[j]+d[j], b[j]-d[j]
				sd = complex(imag(sd), -real(sd))
				o0[j] = ac + bd
				o1[j] = mul(sc+sd, w1)
				o2[j] = mul(ac-bd, w2)
				o3[j] = mul(sc-sd, w3)
			}
		}
		src, dst = dst, src
		size, stride = quarter, stride*4
	}
	if size == 2 {
		half := f.n / 2
		for j := range half {
			a, b := src[j], src[j+half]
			dst[j], dst[j+half] = a+b, a-b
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
