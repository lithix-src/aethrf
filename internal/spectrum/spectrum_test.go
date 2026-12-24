package spectrum

import (
	"math"
	"testing"

	"github.com/lithix-src/aetherrf/internal/profile"
)

func TestQuantize(t *testing.T) {
	in := []float64{-80, -20.4, math.NaN(), -55.5, -80}
	offset, scale, data := Quantize(in)
	if data[2] != NoData {
		t.Errorf("an empty bin became %d", data[2])
	}
	for i, v := range Decode(offset, scale, data) {
		if math.IsNaN(in[i]) != math.IsNaN(v) || math.Abs(in[i]-v) > scale/2+1e-9 {
			t.Errorf("bin %d: %v became %v at a scale of %v", i, in[i], v, scale)
		}
	}
	if _, scale, data := Quantize([]float64{-60, -60}); scale <= 0 || data[0] == NoData {
		t.Errorf("a flat spectrum: scale %v, data %v", scale, data)
	}
}

func TestBinsAveragePowerNotDecibels(t *testing.T) {
	b := NewBins(88_000_000, 1e6, 2)
	b.Add(0, -10)
	b.Add(0, -20)
	b.Add(1, math.Inf(-1))
	if got := b.Mean(); math.Abs(got[0]-10*math.Log10(0.055)) > 1e-9 || !math.IsNaN(got[1]) {
		t.Errorf("%v", got)
	}
}

func TestSummarize(t *testing.T) {
	s := Summarize(88_000_000, 1e6, []float64{-70, math.NaN(), -30, -60})
	if s.PeakDB != -30 || s.PeakHz != 90_500_000 || s.MedianDB != -60 {
		t.Errorf("%+v", s)
	}
	if Summarize(0, 1, []float64{math.NaN()}) != nil {
		t.Error("nothing was measured, but there is a summary")
	}
}

func TestPlanMatchesHackRFSweep(t *testing.T) {
	for _, c := range []struct {
		start, stop, width int64
		fft, bins, steps   int
	}{
		{88e6, 108e6, 100_000, 204, 204, 1},
		{88e6, 111e6, 100_000, 204, 235, 2},
		{2400e6, 2500e6, 100_000, 204, 1020, 5},
		{88e6, 108e6, 1_000_000, 20, 20, 1},
		{88e6, 108e6, 10_000, 2004, 2004, 1},
		{1e6, 6000e6, 1_000_000, 20, 5999, 300},
	} {
		p := PlanSweep(profile.Sweep{StartHz: c.start, StopHz: c.stop, BinWidthHz: c.width, Sweeps: 1})
		if p.FFTBins != c.fft || p.Bins != c.bins || p.Steps != c.steps || p.Duration <= 0 {
			t.Errorf("%d to %d at %d: %+v", c.start, c.stop, c.width, p)
		}
	}
}
