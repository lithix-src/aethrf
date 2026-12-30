package demod

import (
	"math"
	"testing"
)

// One radio can receive several stations, and then only one of them is 300 kHz above its center.
func TestStationsAtAnyDistance(t *testing.T) {
	const centerHz = 98_200_000
	loud := func(hz float64) station { return station{hz: hz, level: 0.1, deviation: 60_000, audio: tone(1000)} }
	for _, hz := range []int64{95_400_000, 97_900_000, 98_500_000, 99_937_500, 101_000_000} {
		h := &heard{}
		d := NewAt(hz, centerHz, h)
		receive(centerHz, 0.01, 1.2, d, loud(float64(hz)))
		if s := strength(h.pcm, 1000); s < 0.3 || !h.last().Heard {
			t.Errorf("%d: the tone has %.2f, %+v", hz, s, h.last())
		}
		summary, all := d.Spectrum()
		if math.Abs(float64(summary.PeakHz-hz)) > 60_000 {
			t.Errorf("%d: the peak is at %d", hz, summary.PeakHz)
		}
		// Nothing from beyond the filter is shown.
		if end := all.StartHz + int64(float64(len(all.Data))*all.BinWidthHz); all.StartHz < centerHz-FilterHz/2-10_000 || end > centerHz+FilterHz/2+10_000 {
			t.Errorf("%d: the spectrum shows %d to %d", hz, all.StartHz, end)
		}
	}
}

// A strong neighbor in the same samples is not heard on a frequency without a station.
func TestAnEmptyFrequencyBesideAStation(t *testing.T) {
	h := &heard{}
	receive(98_200_000, 0.01, 1.2, NewAt(100_100_000, 98_200_000, h), station{hz: 98_500_000, level: 0.5, deviation: 60_000, audio: tone(1000)})
	if h.last().Heard {
		t.Errorf("%+v", h.last())
	}
}
