package atsc

import "math"

const (
	phases = 128 // Places between two samples that the filter knows.
	reach  = 24  // Samples that make one symbol.
)

// resampler makes symbols out of samples: it finds the value between two samples with the filter
// that the standard wants. It is complex at one value for each real symbol, so nothing is lost
// if it does not hit the middle of a symbol.
type resampler struct {
	taps [phases + 1][reach]float32
	at   float64 // Place of the next symbol, in samples.
	step float64 // Samples for one symbol.
	rate float64
}

// newResampler makes the filter: a root raised cosine of the channel's width, cut by a window.
func newResampler(rate float64) *resampler {
	r := &resampler{rate: rate, step: rate / SymbolRate, at: reach}
	const roll = 0.1152
	width := SymbolRate / 2 / rate // Symbols of the complex channel for each sample.
	for p := range r.taps {
		var sum float64
		var h [reach]float64
		for i := range h {
			t := float64(i-reach/2+1) - float64(p)/phases
			w := 0.0
			if u := t / (reach / 2); math.Abs(u) < 1 {
				w = 0.42 + 0.5*math.Cos(math.Pi*u) + 0.08*math.Cos(2*math.Pi*u)
			}
			h[i] = rootRaised(t*width, roll) * w
			sum += h[i]
		}
		for i := range h {
			r.taps[p][i] = float32(h[i] / sum)
		}
	}
	return r
}

func rootRaised(t, a float64) float64 {
	switch {
	case math.Abs(t) < 1e-9:
		return 1 - a + 4*a/math.Pi
	case math.Abs(math.Abs(4*a*t)-1) < 1e-6:
		return a / math.Sqrt2 * ((1+2/math.Pi)*math.Sin(math.Pi/4/a) + (1-2/math.Pi)*math.Cos(math.Pi/4/a))
	}
	return (math.Sin(math.Pi*t*(1-a)) + 4*a*t*math.Cos(math.Pi*t*(1+a))) / (math.Pi * t * (1 - 16*a*a*t*t))
}

// passes says how much of a frequency, in Hz from the middle, comes through the filter.
func (r *resampler) passes(hz float64) float64 {
	var v float64
	const every = phases / 4 // The filter is so narrow that more places tell nothing more.
	for p := 0; p < phases; p += every {
		for i, w := range r.taps[p] {
			t := float64(i-reach/2+1) - float64(p)/phases
			v += float64(w) * math.Cos(2*math.Pi*hz/r.rate*t)
		}
	}
	return v / (phases / every)
}

// next fills out from x and moves on. It returns false, and does nothing, if x is too short.
func (r *resampler) next(x []complex64, out []complex64) bool {
	if int(r.at+r.step*float64(len(out)))+reach/2+1 >= len(x) {
		return false
	}
	at := r.at
	for n := range out {
		whole := int(at)
		h := &r.taps[int((at-float64(whole))*phases+0.5)]
		s := (*[reach]complex64)(x[whole-reach/2+1:])
		var re, im, re2, im2 float32
		for i := 0; i < reach; i += 4 {
			re += h[i]*real(s[i]) + h[i+1]*real(s[i+1])
			im += h[i]*imag(s[i]) + h[i+1]*imag(s[i+1])
			re2 += h[i+2]*real(s[i+2]) + h[i+3]*real(s[i+3])
			im2 += h[i+2]*imag(s[i+2]) + h[i+3]*imag(s[i+3])
		}
		out[n] = complex(re+re2, im+im2)
		at += r.step
	}
	r.at = at
	return true
}

// oscillator turns a signal by a phase that grows.
type oscillator struct {
	phase, step float64 // In turns, and turns for each value.
}

func turn(turns float64) complex64 {
	s, c := math.Sincos(2 * math.Pi * turns)
	return complex(float32(c), float32(s))
}

func (o *oscillator) run(x []complex64) {
	const stretch = 64 // The product is right again after so many.
	by := turn(o.step)
	for len(x) > 0 {
		n := min(stretch, len(x))
		w := turn(o.phase)
		for i := range x[:n] {
			x[i] = mul(x[i], w)
			w = mul(w, by)
		}
		o.phase += o.step * float64(n)
		o.phase -= math.Floor(o.phase)
		x = x[n:]
	}
}

// carrier holds on to the pilot, which is the only constant part of the signal.
type carrier struct {
	osc   oscillator
	level float32 // How strong the pilot is.
}

const pilotBlock = 256

// startCarrier begins with the phase that the pilot has in x. If the loop had to find it, the first
// milliseconds would be turned, and a field sync there would look like a clock that is wrong.
func startCarrier(x []complex64, step float64) carrier {
	first := append([]complex64(nil), x[:4*pilotBlock]...)
	osc := oscillator{step: step}
	osc.run(first)
	var sum complex64
	for _, v := range first {
		sum += v
	}
	osc.phase = -math.Atan2(float64(imag(sum)), float64(real(sum))) / (2 * math.Pi)
	return carrier{osc: osc}
}

// run turns x until the pilot stands still at a phase of zero.
func (c *carrier) run(x []complex64) {
	const (
		quick = 0.06
		slow  = quick * quick / 4
	)
	for ; len(x) >= pilotBlock; x = x[pilotBlock:] {
		c.osc.run(x[:pilotBlock])
		var sum complex64
		for _, v := range x[:pilotBlock] {
			sum += v
		}
		off := math.Atan2(float64(imag(sum)), float64(real(sum))) / (2 * math.Pi)
		c.osc.phase -= quick * off
		c.osc.step -= slow * off / pilotBlock
		c.level += (real(sum)/pilotBlock - c.level) / 64
	}
}
