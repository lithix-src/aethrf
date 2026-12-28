package sstv

import "math"

// tape holds the tone since a moment in the past, so that a picture can be read again once it is
// known exactly when its lines began. Positions count from the first sample ever.
type tape struct {
	from  int
	steps []complex64
	quiet []float32
	sum   []float64 // Of the tones before each position, each kept within what can be sent.
	total float64
}

func (t *tape) add(m measure) {
	t.steps, t.quiet, t.sum = append(t.steps, m.step), append(t.quiet, m.quiet), append(t.sum, t.total)
	t.total += max(1000, min(2500, hz(complex128(m.step))))
}

func (t *tape) end() int { return t.from + len(t.steps) }

// forget drops what is before a position.
func (t *tape) forget(at int) {
	n := min(max(0, at-t.from), len(t.steps))
	if n < toneHz { // Not each time.
		return
	}
	t.from += n
	t.steps = t.steps[:copy(t.steps, t.steps[n:])]
	t.quiet = t.quiet[:copy(t.quiet, t.quiet[n:])]
	t.sum = t.sum[:copy(t.sum, t.sum[n:])]
}

// span turns a time into positions that are on the tape.
func (t *tape) span(at, ms float64) (a, b int) {
	a = int(math.Round(at)) - t.from
	b = int(math.Round(at+ms*toneHz/1000)) - t.from
	return min(max(a, 0), len(t.steps)), min(max(b, 0), len(t.steps))
}

// mean is the mean tone from a position on, or NaN if the tape does not have it.
func (t *tape) mean(at, ms float64) float64 {
	a, b := t.span(at, ms)
	if b >= len(t.sum) || b <= a {
		return math.NaN()
	}
	return (t.sum[b] - t.sum[a]) / float64(b-a)
}

// tone is the tone of one point of a picture. Strong samples count more than weak ones.
func (t *tape) tone(at, width float64) float64 {
	a := min(max(int(math.Round(at-width/2))-t.from, 0), len(t.steps))
	b := min(max(int(math.Round(at+width/2))-t.from, a), len(t.steps))
	var s complex128
	for _, x := range t.steps[a:b] {
		s += complex128(x)
	}
	return hz(s)
}

// onlyNoise is how much more there is of noise where the tone is than at quietHz, if there is no
// signal. With one, FM turns that around. Measured with made-up noise.
const onlyNoise = 1.5

// clear says how much stronger the tone is than the noise. Without any signal it is about 1.
func (t *tape) clear(at, ms float64) float64 {
	a, b := t.span(at, ms)
	tone, quiet := 0.0, 1e-9
	for k := a; k < b; k++ {
		x := t.steps[k]
		tone += math.Hypot(float64(real(x)), float64(imag(x)))
		quiet += float64(t.quiet[k])
	}
	return tone / quiet / onlyNoise
}
