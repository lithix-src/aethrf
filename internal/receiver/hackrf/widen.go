package hackrf

import (
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// From 2.4 to 8 million samples a second: ten samples for every three.
const (
	widenUp   = 10
	widenDown = 3
	widenTaps = 16 // Samples of the radio that make one of the output.
	// Half of what comes out unchanged. Beyond it the filter begins, and nothing is shown.
	keptHz = 900_000
)

// widen turns samples of an RTL-SDR, unsigned bytes at 2.4 MHz, into the form in which a HackRF
// sends them, signed bytes at 8 MHz, so that every decoder reads both. It adds no information:
// what lies further than keptHz from the center is filtered away.
type widen struct {
	sink
	taps  [widenUp][widenTaps]float32
	turn  [][2]float32 // Moves the signal up, if the radio is not tuned to where a HackRF would be.
	turns int
	in    []float32 // I and Q in turn. Begins with what the next output still needs.
	odd   []byte
	phase int // Of the next output sample, in tenths of an input sample.
	out   []byte
}

// newWiden feeds a decoder. upHz is how much higher the radio is tuned than a HackRF would be.
func newWiden(to sink, upHz int) *widen {
	w := &widen{sink: to, in: make([]float32, 2*(widenTaps-1))}
	const length = widenUp * widenTaps
	const cut = 1_150_000. / (spectrum.TunerRateHz * widenUp)
	for k := range length {
		x, at := float64(k)-(length-1)/2., 2*math.Pi*float64(k)/(length-1)
		sinc := 2 * cut
		if x != 0 {
			sinc = math.Sin(2*math.Pi*cut*x) / (math.Pi * x)
		}
		// The newest input sample comes last.
		w.taps[k%widenUp][widenTaps-1-k/widenUp] = float32(sinc * widenUp * (0.42 - 0.5*math.Cos(at) + 0.08*math.Cos(2*at)))
	}
	if upHz != 0 {
		w.turn = make([][2]float32, demod.RateHz/100_000)
		for k := range w.turn {
			sin, cos := math.Sincos(2 * math.Pi * float64(upHz) * float64(k) / demod.RateHz)
			w.turn[k] = [2]float32{float32(cos), float32(sin)}
		}
	}
	return w
}

// Write takes any number of bytes.
func (w *widen) Write(p []byte) (int, error) {
	from := p
	if len(w.odd) > 0 {
		from = slices.Concat(w.odd, p)
	}
	whole := len(from) &^ 1
	for _, b := range from[:whole] {
		w.in = append(w.in, float32(b)-127.5)
	}
	w.odd = append([]byte(nil), from[whole:]...)

	w.out = w.out[:0]
	at := 0 // The first input sample of the next output, times two.
	for ; at+2*widenTaps <= len(w.in); w.phase += widenDown {
		if w.phase >= widenUp {
			w.phase -= widenUp
			at += 2
			if at+2*widenTaps > len(w.in) {
				break
			}
		}
		taps, in := &w.taps[w.phase], w.in[at:at+2*widenTaps]
		var i, q float32
		for k, t := range taps {
			i += t * in[2*k]
			q += t * in[2*k+1]
		}
		if w.turn != nil {
			t := w.turn[w.turns]
			i, q = i*t[0]-q*t[1], i*t[1]+q*t[0]
			w.turns = (w.turns + 1) % len(w.turn)
		}
		w.out = append(w.out, narrow(i), narrow(q))
	}
	w.in = w.in[:copy(w.in, w.in[min(at, len(w.in)):])]
	if _, err := w.sink.Write(w.out); err != nil {
		return 0, err
	}
	return len(p), nil
}

func narrow(v float32) byte {
	return byte(int8(math.Round(float64(max(-127, min(127, v)))))) //nolint:gosec // The bits of a signed number.
}
