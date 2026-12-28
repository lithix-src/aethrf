package sstv

import (
	"math"
	"math/cmplx"
)

// What is wide enough for the pictures' FM signal, and how far the space station's speed can
// move it: about 10 kHz at 437 MHz, and 3.5 at 145.
const (
	halfHz   = 7_500
	movedHz  = 11_000
	middleHz = (syncHz + whiteHz) / 2
	quietHz  = 5_500 // Where there is no tone, only noise.
)

// front follows the signal while the space station passes, and measures its tone. The noise of
// FM grows with the frequency, so what is left where no tone can be says how weak the signal is.
type front struct {
	follow       follow
	turn         float64
	channel      *filter
	last         complex128
	tone, quiet  *filter
	toneAt       float64
	quietAt      float64
	before       complex128
	narrow, a, b []complex128
	moved        []complex128
}

func newFront() *front {
	return &front{
		follow: newFollow(), channel: lowPass(121, halfHz, RateHz, 1),
		tone: lowPass(161, 1_050, RateHz, RateHz/toneHz), quiet: lowPass(161, 1_050, RateHz, RateHz/toneHz),
	}
}

// measure is one step of the tone, at toneHz.
type measure struct {
	step  complex64 // How far the tone turned. Its length is the power of the tone.
	quiet float32   // The power of the noise.
}

func (f *front) add(i, q []float32, each func(measure)) {
	f.moved = f.moved[:0]
	for k := range i {
		x := complex(float64(i[k]), float64(q[k]))
		f.turn = math.Mod(f.turn-2*math.Pi*f.follow.add(x)/RateHz, 2*math.Pi)
		f.moved = append(f.moved, x*cmplx.Rect(1, f.turn))
	}
	f.narrow = f.channel.run(f.moved, f.narrow[:0])
	f.moved = f.moved[:0]
	quiet := make([]complex128, 0, len(f.narrow))
	for _, x := range f.narrow {
		hz := cmplx.Phase(x*cmplx.Conj(f.last)) / (2 * math.Pi) * RateHz
		f.last = x
		if math.IsNaN(hz) {
			hz = 0
		}
		f.toneAt = math.Mod(f.toneAt-2*math.Pi*middleHz/RateHz, 2*math.Pi)
		f.quietAt = math.Mod(f.quietAt-2*math.Pi*quietHz/RateHz, 2*math.Pi)
		f.moved = append(f.moved, complex(hz, 0)*cmplx.Rect(1, f.toneAt))
		quiet = append(quiet, complex(hz, 0)*cmplx.Rect(1, f.quietAt))
	}
	f.a, f.b = f.tone.run(f.moved, f.a[:0]), f.quiet.run(quiet, f.b[:0])
	for k, z := range f.a {
		n := f.b[k]
		each(measure{step: complex64(z * cmplx.Conj(f.before)), quiet: float32(real(n)*real(n) + imag(n)*imag(n))})
		f.before = z
	}
}

// hz says which tone a turn is.
func hz(step complex128) float64 {
	return middleHz + cmplx.Phase(step)/(2*math.Pi)*toneHz
}

// follow finds where the signal is. It moves slowly, because the space station does.
type follow struct {
	block []complex128
	power []float64
	now   float64
	want  float64
}

const (
	followPoints = 1024
	followBinHz  = RateHz / float64(followPoints)
)

func newFollow() follow { return follow{power: make([]float64, followPoints)} }

func (f *follow) add(x complex128) float64 {
	if f.block = append(f.block, x); len(f.block) == followPoints {
		f.look()
		f.block = f.block[:0]
	}
	f.now += (f.want - f.now) / (0.25 * RateHz)
	return f.now
}

// look finds the part of the channel with the most power, and then the middle of that power.
func (f *follow) look() {
	transform(f.block)
	at := func(k int) *float64 { return &f.power[(k+followPoints)%followPoints] }
	for k, x := range f.block {
		f.power[k] += (real(x)*real(x) + imag(x)*imag(x) - f.power[k]) / 24 // About 0.4 s.
	}
	half, most := int(halfHz/followBinHz), int(movedHz/followBinHz)
	sum := 0.0
	for k := -most - half; k < -most+half; k++ {
		sum += *at(k)
	}
	best, where := sum, -most
	for k := -most + 1; k <= most; k++ {
		if sum += *at(k + half - 1) - *at(k - half - 1); sum > best {
			best, where = sum, k
		}
	}
	// The noise beside the signal would pull the middle towards the middle of the window.
	floor := math.Inf(1)
	for k := where - half; k < where+half; k++ {
		floor = min(floor, *at(k))
	}
	total, middle := 0.0, 0.0
	for k := where - half; k < where+half; k++ {
		p := *at(k) - floor
		total += p
		middle += p * float64(k)
	}
	if total > 0 {
		f.want = middle / total * followBinHz
	}
}

// filter is a low-pass filter that keeps one of so many samples.
type filter struct {
	taps  []float64
	every int
	rest  []complex128
	skip  int
}

func lowPass(n int, cutoffHz, rateHz float64, every int) *filter {
	f := &filter{taps: make([]float64, n), every: every, rest: make([]complex128, n-1)}
	sum := 0.0
	for k := range f.taps {
		x, w := float64(k)-float64(n-1)/2, 2*math.Pi*float64(k)/float64(n-1)
		v := 2 * cutoffHz / rateHz
		if x != 0 {
			v = math.Sin(2*math.Pi*cutoffHz/rateHz*x) / (math.Pi * x)
		}
		f.taps[k] = v * (0.42 - 0.5*math.Cos(w) + 0.08*math.Cos(2*w))
		sum += f.taps[k]
	}
	for k := range f.taps {
		f.taps[k] /= sum
	}
	return f
}

func (f *filter) run(in, out []complex128) []complex128 {
	f.rest = append(f.rest, in...)
	n, at := len(f.taps), f.skip
	for ; at+n <= len(f.rest); at += f.every {
		var re, im float64
		for k, x := range f.rest[at : at+n] {
			re += f.taps[k] * real(x)
			im += f.taps[k] * imag(x)
		}
		out = append(out, complex(re, im))
	}
	keep := len(f.rest) - (n - 1)
	f.skip = at - keep
	f.rest = f.rest[:copy(f.rest, f.rest[keep:])]
	return out
}

// transform is a Fourier transform in place, of a power of two.
func transform(x []complex128) {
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
		turn := cmplx.Rect(1, -2*math.Pi/float64(size))
		for at := 0; at < n; at += size {
			w := complex(1, 0)
			for k := range size / 2 {
				a, b := x[at+k], x[at+k+size/2]*w
				x[at+k], x[at+k+size/2] = a+b, a-b
				w *= turn
			}
		}
	}
}
