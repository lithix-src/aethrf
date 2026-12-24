package spectrum

import (
	"math"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Difference is one spectrum minus another over their common frequencies.
type Difference struct {
	StartHz    int64
	BinWidthHz float64
	Delta      []*float64 // Nil where either side has no data.
	// What makes the two hard to compare.
	WidthDiffers, RangeDiffers bool
}

func endHz(s evidence.Spectrum) float64 {
	return float64(s.StartHz) + float64(len(s.Data))*s.BinWidthHz
}

// Diff returns a minus b on the grid of whichever has the wider bins. It is false if they
// have no whole bin in common.
func Diff(a, b evidence.Spectrum) (Difference, bool) {
	grid := a
	if b.BinWidthHz > a.BinWidthHz {
		grid = b
	}
	w := grid.BinWidthHz
	d := Difference{
		BinWidthHz:   w,
		WidthDiffers: math.Abs(a.BinWidthHz-b.BinWidthHz) > w*1e-6,
		RangeDiffers: math.Abs(float64(a.StartHz-b.StartHz)) >= w || math.Abs(endHz(a)-endHz(b)) >= w,
	}
	low, high := float64(max(a.StartHz, b.StartHz)), min(endHz(a), endHz(b))
	// Half a bin of tolerance: two ranges that end inside the same bin still share it.
	first := max(0, int(math.Ceil((low-float64(grid.StartHz))/w-0.5)))
	last := min(len(grid.Data), int(math.Floor((high-float64(grid.StartHz))/w+0.5)))
	if first >= last {
		return d, false
	}
	start := float64(grid.StartHz) + float64(first)*w
	d.StartHz = int64(math.Round(start))
	left, right := onGrid(a, start, w, last-first), onGrid(b, start, w, last-first)
	d.Delta = make([]*float64, last-first)
	for i := range d.Delta {
		if v := left[i] - right[i]; !math.IsNaN(v) {
			v = math.Round(v*100) / 100
			d.Delta[i] = &v
		}
	}
	return d, true
}

// onGrid adds up the power of the bins of s whose center lies in each bin of the grid. If
// one of them has no data, the sum is unknown.
func onGrid(s evidence.Spectrum, start, width float64, n int) []float64 {
	sum, count := make([]float64, n), make([]int, n)
	for i, db := range Decode(s.OffsetDB, s.ScaleDB, s.Data) {
		at := int(math.Floor((float64(s.StartHz) + (float64(i)+0.5)*s.BinWidthHz - start) / width))
		if at >= 0 && at < n {
			sum[at] += linear(db) // NaN stays NaN.
			count[at]++
		}
	}
	for i := range sum {
		if count[i] == 0 {
			sum[i] = math.NaN()
		}
		sum[i] = decibels(sum[i])
	}
	return sum
}
