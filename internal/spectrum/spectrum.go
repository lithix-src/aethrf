// Package spectrum holds the arithmetic on power per frequency bin. It knows what
// hackrf_sweep makes of a request, and nothing about processes or storage.
package spectrum

import (
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// NoData is the code of a bin that was not measured.
const NoData = 255

const maxCode = 254

// What hackrf_sweep fixes. The sample rate is also how far one tuning step reaches.
const (
	SampleRateHz = 20_000_000
	FilterHz     = 15_000_000
)

// Codes is how many different levels one spectrum can store, and FinestDB the smallest step
// between them. A finer one would only store noise.
const (
	Codes    = maxCode + 1
	FinestDB = 0.05
)

// Plan is what hackrf_sweep will do with a sweep.
type Plan struct {
	FFTBins    int     // Per 20 MHz.
	BinWidthHz float64 // What is applied, not what was asked for.
	Bins       int     // In the requested range.
	Steps      int     // Tuning steps of 20 MHz.
	Duration   time.Duration
}

const (
	// Overhead is starting the program, opening the board and closing it again. A guess
	// until the station has measured a run.
	Overhead = time.Second
	// The HackRF project states about 8 GHz per second.
	perStep = 2500 * time.Microsecond
)

// PlanSweep returns what hackrf_sweep will do with s.
func PlanSweep(s profile.Sweep) Plan {
	n := int(SampleRateHz / s.BinWidthHz)
	for (n+4)%8 != 0 {
		n++
	}
	p := Plan{FFTBins: n, BinWidthHz: float64(SampleRateHz) / float64(n), Steps: int((s.StopHz - s.StartHz + SampleRateHz - 1) / SampleRateHz)}
	p.Bins = BinsIn(s, p.BinWidthHz)
	p.Duration = Overhead + time.Duration(s.Sweeps*p.Steps)*perStep
	return p
}

// BinsIn counts the bins whose center lies in the requested range.
func BinsIn(s profile.Sweep, width float64) int {
	return int(math.Ceil(float64(s.StopHz-s.StartHz)/width - 0.5))
}

// Bins collects power for equally wide bins.
type Bins struct {
	StartHz int64
	Width   float64
	sum     []float64 // Linear.
	count   []int
}

// NewBins returns n empty bins.
func NewBins(startHz int64, width float64, n int) *Bins {
	return &Bins{StartHz: startHz, Width: width, sum: make([]float64, n), count: make([]int, n)}
}

// Add records one measurement. A bin outside the range, and a power that is not a number,
// are left out.
func (b *Bins) Add(i int, db float64) {
	if i < 0 || i >= len(b.sum) || math.IsNaN(db) || math.IsInf(db, 0) {
		return
	}
	b.sum[i] += linear(db)
	b.count[i]++
}

// Mean returns the mean power of each bin in dB, or NaN where nothing was measured.
func (b *Bins) Mean() []float64 {
	out := make([]float64, len(b.sum))
	for i := range out {
		out[i] = math.NaN()
		if b.count[i] > 0 {
			out[i] = decibels(b.sum[i] / float64(b.count[i]))
		}
	}
	return out
}

func linear(db float64) float64   { return math.Pow(10, db/10) }
func decibels(p float64) float64  { return 10 * math.Log10(p) }
func measured(db []float64) []int { return indices(db, func(v float64) bool { return !math.IsNaN(v) }) }

func indices(v []float64, keep func(float64) bool) []int {
	var out []int
	for i, x := range v {
		if keep(x) {
			out = append(out, i)
		}
	}
	return out
}

// Quantize packs power into one byte per bin.
func Quantize(db []float64) (offset, scale float64, data []byte) {
	low, high := math.Inf(1), math.Inf(-1)
	for _, i := range measured(db) {
		low, high = min(low, db[i]), max(high, db[i])
	}
	data = slices.Repeat([]byte{NoData}, len(db))
	if low > high {
		return 0, 1, data
	}
	offset, scale = low, max(FinestDB, (high-low)/maxCode)
	for _, i := range measured(db) {
		data[i] = byte(min(maxCode, math.Round((db[i]-offset)/scale)))
	}
	return offset, scale, data
}

// Decode is the reverse of Quantize.
func Decode(offset, scale float64, data []byte) []float64 {
	out := make([]float64, len(data))
	for i, c := range data {
		out[i] = math.NaN()
		if c != NoData {
			out[i] = offset + scale*float64(c)
		}
	}
	return out
}

// Summarize returns the headline numbers, or nil if nothing was measured.
func Summarize(startHz int64, width float64, db []float64) *evidence.Summary {
	have := measured(db)
	if len(have) == 0 {
		return nil
	}
	peak := have[0]
	values := make([]float64, 0, len(have))
	for _, i := range have {
		values = append(values, db[i])
		if db[i] > db[peak] {
			peak = i
		}
	}
	slices.Sort(values)
	median := values[len(values)/2]
	if len(values)%2 == 0 {
		median = (median + values[len(values)/2-1]) / 2
	}
	round := func(v float64) float64 { return math.Round(v*100) / 100 }
	return &evidence.Summary{
		PeakDB: round(db[peak]), PeakHz: startHz + int64(math.Round((float64(peak)+0.5)*width)), MedianDB: round(median),
	}
}

// Pack turns mean power into the evidence that is stored.
func (b *Bins) Pack() (*evidence.Summary, *evidence.Spectrum) {
	db := b.Mean()
	summary := Summarize(b.StartHz, b.Width, db)
	if summary == nil {
		return nil, nil
	}
	offset, scale, data := Quantize(db)
	return summary, &evidence.Spectrum{StartHz: b.StartHz, BinWidthHz: b.Width, OffsetDB: offset, ScaleDB: scale, Data: data}
}
