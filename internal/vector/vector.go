// Package vector has the few loops in which a receiver spends most of its time. A processor with AVX2
// and FMA, which is nearly every PC since 2013, does eight numbers at once in them. On every other one
// the same loops run in plain Go, with the same results but for the last digit.
package vector

// Filter returns the sum of all products of taps and x. There are as many taps as values, a multiple of 8.
func Filter(taps []float32, x []complex64) complex64 {
	x = x[:len(taps)]
	if wide && len(taps) > 0 && len(taps)%8 == 0 {
		return filterWide(&taps[0], &x[0], len(taps))
	}
	return filter(taps, x)
}

func filter(taps []float32, x []complex64) complex64 {
	var re, im float32
	for i, h := range taps {
		re += h * real(x[i])
		im += h * imag(x[i])
	}
	return complex(re, im)
}

// Mul fills out with the products of a and b.
func Mul(out, a, b []complex64) {
	n := len(out)
	a, b = a[:n], b[:n]
	done := 0
	if wide {
		if done = n &^ 3; done > 0 {
			mulWide(&out[0], &a[0], &b[0], done)
		}
	}
	for i := done; i < n; i++ {
		out[i] = mul(a[i], b[i])
	}
}

// Turn multiplies x by w, w*by, w*by*by and so on. It drifts, so a stretch must not be long.
func Turn(x []complex64, w, by complex64) {
	done := 0
	if wide {
		if done = len(x) &^ 3; done > 0 {
			two := mul(by, by)
			next := mul(two, two)
			ws := [4]complex64{w, mul(w, by), mul(w, two), mul(mul(w, by), two)}
			turnWide(&x[0], &ws, next, done)
			w = ws[0]
		}
	}
	for i := done; i < len(x); i++ {
		x[i] = mul(x[i], w)
		w = mul(w, by)
	}
}

// Learn adds to each w the product of e and the conjugate of seen, times rate and its own weight.
func Learn(w, seen, e []complex64, weight []float32, rate float32) {
	n := len(w)
	seen, e, weight = seen[:n], e[:n], weight[:n]
	done := 0
	if wide {
		if done = n &^ 3; done > 0 {
			learnWide(&w[0], &seen[0], &e[0], &weight[0], rate, done)
		}
	}
	for i := done; i < n; i++ {
		d, k := mul(complex(real(seen[i]), -imag(seen[i])), e[i]), rate*weight[i]
		w[i] += complex(real(d)*k, imag(d)*k)
	}
}

// First is the first stage of a transform that takes four values at a time: it combines the four
// quarters of src, turns them by w, and puts what belongs together side by side into dst. w has the
// turns for the second, the third and the fourth, each as long as a quarter.
func First(dst, src []complex64, w *[3][]complex64) {
	n := len(src) / 4
	dst = dst[:4*n]
	w1, w2, w3 := w[0][:n], w[1][:n], w[2][:n]
	done := 0
	if wide {
		if done = n &^ 3; done > 0 {
			firstWide(&dst[0], &src[0], &w1[0], &w2[0], &w3[0], n, done)
		}
	}
	a, b, c, d := src[:n], src[n:][:n], src[2*n:][:n], src[3*n:][:n]
	for i := done; i < n; i++ {
		o := (*[4]complex64)(dst[4*i:])
		o[0], o[1], o[2], o[3] = four(a[i], b[i], c[i], d[i], w1[i], w2[i], w3[i])
	}
}

// Stage is every later stage: the values come in stretches that are turned alike. w has three turns for
// each stretch.
func Stage(dst, src, w []complex64, stretch int) {
	n := len(src) / 4 // Of the four quarters.
	dst, src = dst[:4*n], src[:4*n]
	w = w[:3*(n/stretch)]
	if wide && stretch%4 == 0 && n > 0 {
		stageWide(&dst[0], &src[0], &w[0], stretch, n)
		return
	}
	for i := range n / stretch {
		w1, w2, w3 := w[3*i], w[3*i+1], w[3*i+2]
		a, b := src[stretch*i:][:stretch], src[n+stretch*i:][:stretch]
		c, d := src[2*n+stretch*i:][:stretch], src[3*n+stretch*i:][:stretch]
		o := dst[4*stretch*i:][:4*stretch]
		for j := range a {
			o[j], o[stretch+j], o[2*stretch+j], o[3*stretch+j] = four(a[j], b[j], c[j], d[j], w1, w2, w3)
		}
	}
}

func four(a, b, c, d, w1, w2, w3 complex64) (o0, o1, o2, o3 complex64) {
	ac, sc := a+c, a-c
	bd, sd := b+d, b-d
	sd = complex(imag(sd), -real(sd))
	return ac + bd, mul(sc+sd, w1), mul(ac-bd, w2), mul(sc-sd, w3)
}

// mul multiplies without the checks for infinities that Go's own operator makes.
func mul(a, b complex64) complex64 {
	return complex(real(a)*real(b)-imag(a)*imag(b), real(a)*imag(b)+imag(a)*real(b))
}
