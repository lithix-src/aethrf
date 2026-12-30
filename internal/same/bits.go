package same

import "math"

// RateHz is the rate of the sound that Add takes.
const RateHz = 32_000

// The two tones of 47 CFR 11.31. A bit is 1.92 ms: four turns of the one, or three of the other.
const (
	bitHz   = 3125.0 / 6
	markHz  = 4 * bitHz
	spaceHz = 3 * bitHz

	perBit = RateHz / bitHz // 61.44 samples.
	window = 61
	table  = 1536 // Samples in which both tones turn a whole number of times.
	pull   = 0.12 // How far one change of tone moves the clock to where it should have been.
)

// bits tells the two tones apart and finds where bits begin.
type bits struct {
	turns [table][4]float64
	last  [window][5]float64 // What each sample added to the sums.
	sum   [5]float64
	n     int
	phase float64
	was   bool
}

func newBits() *bits {
	b := &bits{}
	for k := range b.turns {
		t := 2 * math.Pi * float64(k) / RateHz
		b.turns[k] = [4]float64{math.Cos(markHz * t), math.Sin(markHz * t), math.Cos(spaceHz * t), math.Sin(spaceHz * t)}
	}
	return b
}

// add gives out each bit, and how much of the sound was one of the two tones, up to 1.
func (b *bits) add(sound []float32, out func(bit bool, tone float64)) {
	for _, v := range sound {
		x, at := float64(v), b.n%window
		t := &b.turns[b.n%table]
		one := [5]float64{x * t[0], x * t[1], x * t[2], x * t[3], x * x}
		if b.n%(window*table) == 0 {
			b.sum = [5]float64{} // Now and then afresh, so that rounding does not add up.
			for k, l := range b.last {
				if k != at {
					for i := range l {
						b.sum[i] += l[i]
					}
				}
			}
		} else {
			for i := range b.sum {
				b.sum[i] -= b.last[at][i]
			}
		}
		for i := range b.sum {
			b.sum[i] += one[i]
		}
		b.last[at] = one
		b.n++

		mark := b.sum[0]*b.sum[0] + b.sum[1]*b.sum[1]
		space := b.sum[2]*b.sum[2] + b.sum[3]*b.sum[3]
		is := mark > space
		if is != b.was {
			// The window is half in the old bit and half in the new one.
			b.phase -= pull * (b.phase - 0.5)
			b.was = is
		}
		if b.phase += 1 / perBit; b.phase >= 1 {
			b.phase--
			out(is, 2*max(mark, space)/(window*b.sum[4]+1e-12))
		}
	}
}
