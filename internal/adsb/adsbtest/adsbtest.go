// Package adsbtest makes samples of aircraft messages for tests, as a HackRF would deliver
// them. It is not a transmitter: the result only ever goes to a decoder.
package adsbtest

import (
	"math"
	"math/rand/v2"
)

const (
	rate = 8_000_000
	// offset is how far above the center the aircraft are.
	offset = 300_000
	// gap is the time from one message to the next, in samples: 1 ms.
	gap = rate / 1000
)

// IQ returns signed bytes, I and Q in turn, with one message per millisecond. Each starts
// at a random point between two samples. noise is the standard deviation of I and of Q. An
// empty message is a millisecond of silence.
func IQ(messages [][]byte, amplitude, noise float64, random *rand.Rand) []byte {
	out := make([]byte, 0, 2*gap*len(messages))
	for _, m := range messages {
		start, phase := 100+random.Float64(), 2*math.Pi*random.Float64()
		for n := range gap {
			// The receiver's filter makes no sharp edges, so a sample is the mean over its time.
			level := 0.0
			for part := range 4 {
				if on(m, (float64(n)+float64(part)/4-start)*1e6/rate) {
					level += amplitude / 4
				}
			}
			angle := phase + 2*math.Pi*offset*float64(n)/rate
			out = append(out, sample(level*math.Cos(angle)+noise*random.NormFloat64()), sample(level*math.Sin(angle)+noise*random.NormFloat64()))
		}
	}
	return out
}

func sample(v float64) byte { return byte(int8(max(-128, min(127, math.Round(v))))) }

// on reports whether the transmitter is on so many microseconds after the start: four
// pulses, and then one per bit, in its first half for a 1 and in its second for a 0.
func on(m []byte, us float64) bool {
	if len(m) == 0 || us < 0 {
		return false
	}
	if us < 8 {
		half := int(us * 2)
		return half == 0 || half == 2 || half == 7 || half == 9
	}
	bit := int(us - 8)
	if bit >= 8*len(m) {
		return false
	}
	one := m[bit/8]&(0x80>>(bit%8)) != 0
	return one == (us-8-float64(bit) < 0.5)
}
