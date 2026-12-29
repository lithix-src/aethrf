package demod

import "math"

// front moves what lies at some distance from the center of the samples to the middle, and keeps
// 145 kHz on either side of it.
type front struct {
	at     int // Position in the turn.
	sin    []float32
	cos    []float32
	first  *fir
	second *fir

	i, q, i2, q2, i3, q3 []float32
}

// stepHz is how exactly a front hits its distance. No listener notices half of that.
const stepHz = 1000

func newFront(awayHz int64) front {
	steps := int64(math.Round(float64(awayHz) / stepHz))
	// So many samples in which the signal turns a whole number of times.
	turn := int(RateHz / stepHz / gcd(max(steps, -steps), RateHz/stepHz))
	f := front{first: lowPass(31, 400_000, RateHz, RateHz/firstHz), second: lowPass(73, 145_000, firstHz, firstHz/wideHz)}
	f.sin, f.cos = make([]float32, turn), make([]float32, turn)
	for k := range turn {
		s, c := math.Sincos(-2 * math.Pi * float64(steps) * stepHz / RateHz * float64(k))
		f.sin[k], f.cos[k] = float32(s), float32(c)
	}
	return f
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// add takes samples and returns them at wideHz. The result is overwritten by the next call.
func (f *front) add(iq []byte) (i, q []float32) {
	f.i, f.q = f.i[:0], f.q[:0]
	for k := 0; k < len(iq); k += 2 {
		i, q := float32(int8(iq[k]))/128, float32(int8(iq[k+1]))/128 //nolint:gosec // They are signed bytes.
		s, c := f.sin[f.at], f.cos[f.at]
		f.i, f.q = append(f.i, i*c-q*s), append(f.q, i*s+q*c)
		if f.at++; f.at == len(f.sin) {
			f.at = 0
		}
	}
	f.i2, f.q2 = f.first.complex(f.i, f.q, f.i2[:0], f.q2[:0])
	f.i3, f.q3 = f.second.complex(f.i2, f.q2, f.i3[:0], f.q3[:0])
	return f.i3, f.q3
}

// ChannelRateHz is the rate of what Channels returns.
const ChannelRateHz = wideHz / 5

// Channels cuts narrow channels out of the samples around a frequency, for decoders.
type Channels struct {
	front front
	cut   []*cut
}

// cut is one channel.
type cut struct {
	step, angle float64
	filter      *fir
	i, q        []float32 // Moved to the middle.
	outI, outQ  []float32
}

// NewChannels prepares to cut out channels that lie so far from the frequency that the
// samples are tuned for with CenterHz, and pass so much on either side of their own middle.
func NewChannels(passHz float64, fromMiddleHz ...int64) *Channels {
	c := &Channels{front: newFront(offsetHz)}
	for _, hz := range fromMiddleHz {
		c.cut = append(c.cut, &cut{step: -2 * math.Pi * float64(hz) / wideHz, filter: lowPass(101, passHz, wideHz, wideHz/ChannelRateHz)})
	}
	return c
}

// Add takes samples and calls each with the new ones of every channel, at ChannelRateHz. A
// full-scale carrier has the length 1. They are overwritten by the next call.
func (c *Channels) Add(iq []byte, each func(channel int, i, q []float32)) {
	wideI, wideQ := c.front.add(iq)
	for n, one := range c.cut {
		one.i, one.q = one.i[:0], one.q[:0]
		for k := range wideI {
			sin, cos := math.Sincos(one.angle)
			s, c := float32(sin), float32(cos)
			one.i, one.q = append(one.i, wideI[k]*c-wideQ[k]*s), append(one.q, wideI[k]*s+wideQ[k]*c)
			one.angle = math.Mod(one.angle+one.step, 2*math.Pi)
		}
		one.outI, one.outQ = one.filter.complex(one.i, one.q, one.outI[:0], one.outQ[:0])
		each(n, one.outI, one.outQ)
	}
}
