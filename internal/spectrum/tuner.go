package spectrum

import (
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// How an RTL-SDR scans. It has to tune again every 2 MHz, which takes longer than measuring. So it
// measures longer at each step and makes fewer passes: one stands for SweepsPerPass sweeps of a
// HackRF, which measures 0.4 ms at each of its steps.
const (
	TunerRateHz   = 2_400_000
	TunerStepHz   = 2_000_000 // What is used of it. The edges fold into each other.
	TunerDwell    = 8 * time.Millisecond
	SweepsPerPass = 20
	// A guess until the station has measured a run.
	tuningTime = 12 * time.Millisecond
	// Over a network, what was received before is still on the way.
	remoteTuningTime = 110 * time.Millisecond
	// Widths of which a whole number fits into one step and into every whole MHz.
	tunerParts = 12
)

// Passes is how often an RTL-SDR goes over the range of s.
func Passes(s profile.Sweep) int { return (s.Sweeps + SweepsPerPass - 1) / SweepsPerPass }

// PlanTuner returns what an RTL-SDR will do with s, here or on another computer.
func PlanTuner(s profile.Sweep, remote bool) Plan {
	tuning := tuningTime
	if remote {
		tuning = remoteTuningTime
	}
	n := int((TunerRateHz + s.BinWidthHz - 1) / s.BinWidthHz)
	n = (n + tunerParts - 1) / tunerParts * tunerParts
	p := Plan{FFTBins: n, BinWidthHz: float64(TunerRateHz) / float64(n), Steps: int((s.StopHz - s.StartHz + TunerStepHz - 1) / TunerStepHz)}
	p.Bins = BinsIn(s, p.BinWidthHz)
	p.Duration = Overhead + time.Duration(Passes(s)*p.Steps)*(TunerDwell+tuning)
	return p
}

// Cut returns the bins of s that lie between two frequencies.
func Cut(s evidence.Spectrum, low, high int64) evidence.Spectrum {
	first := max(0, int(math.Ceil(float64(low-s.StartHz)/s.BinWidthHz)))
	end := min(len(s.Data), int(math.Floor(float64(high-s.StartHz)/s.BinWidthHz)))
	if first >= end {
		return evidence.Spectrum{}
	}
	s.StartHz += int64(math.Round(float64(first) * s.BinWidthHz))
	s.Data = s.Data[first:end]
	return s
}
