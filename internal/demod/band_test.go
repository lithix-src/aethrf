package demod

import (
	"math"
	"testing"
)

func TestBandKeepsWhatIsNearAndStopsTheRest(t *testing.T) {
	for _, c := range []struct {
		wide     bool
		offHz    float64 // From the frequency that one wants.
		low, top float64 // Of its length afterwards, in dB. Eight bits are not good for much more than 50.
	}{
		{true, 0, -0.2, 0.2}, {true, 390_000, -1, 0.2}, {true, -390_000, -1, 0.2}, {true, 600_000, -200, -50}, {true, -650_000, -200, -50}, {true, 1_100_000, -200, -50},
		{false, 0, -0.2, 0.2}, {false, 90_000, -1, 0.2}, {false, -90_000, -1, 0.2}, {false, 150_000, -200, -50}, {false, -150_000, -200, -50}, {false, 250_000, -200, -50}, {false, -2_000_000, -200, -50},
	} {
		const n = RateHz / 50
		iq := make([]byte, 2*n)
		for k := range n {
			sin, cos := math.Sincos(2 * math.Pi * (offsetHz + c.offHz) / RateHz * float64(k))
			iq[2*k], iq[2*k+1] = byte(int8(math.Round(120*cos))), byte(int8(math.Round(120*sin)))
		}
		rate := NarrowRateHz
		if c.wide {
			rate = WideRateHz
		}
		i, q := NewBand(c.wide).Add(iq)
		if len(i) != rate/50 {
			t.Fatalf("%d samples", len(i))
		}
		sum, from := 0.0, len(i)/10
		for k := from; k < len(i); k++ {
			sum += float64(i[k]*i[k] + q[k]*q[k])
		}
		if db := 10*math.Log10(sum/float64(len(i)-from)) - 20*math.Log10(120./128); db < c.low || db > c.top {
			t.Errorf("%.0f Hz away: %.1f dB, want %.1f to %.1f", c.offHz, db, c.low, c.top)
		}
	}
}
