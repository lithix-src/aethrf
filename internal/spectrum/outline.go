package spectrum

import (
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Point is some neighboring bins. The levels are NaN if none of them has data.
type Point struct {
	FromHz, ToHz      int64
	Low, Middle, High float64
}

// Outline is the shape of a part of a spectrum.
type Outline struct {
	Points   []Point
	Bins     int
	Missing  int // Bins without data.
	PerPoint int
	Middle   float64 // Of all bins, or NaN.
}

// OutlineOf joins the bins whose center lies in a range into at most the given number of
// points. It returns false if there are none.
func OutlineOf(s evidence.Spectrum, fromHz, toHz int64, points int) (o Outline, ok bool) {
	edge := func(i int) int64 { return s.StartHz + int64(math.Round(float64(i)*s.BinWidthHz)) }
	bin := func(hz int64) int { // The first bin whose center is not below hz.
		return max(0, min(len(s.Data), int(math.Ceil(float64(hz-s.StartHz)/s.BinWidthHz-0.5))))
	}
	first, last := bin(fromHz), bin(toHz)
	if first >= last {
		return o, false
	}
	db := Decode(s.OffsetDB, s.ScaleDB, s.Data)
	o.Bins, o.PerPoint = last-first, (last-first+points-1)/points
	for at := first; at < last; at += o.PerPoint {
		end := min(last, at+o.PerPoint)
		p := Point{FromHz: edge(at), ToHz: edge(end)}
		p.Low, p.Middle, p.High = Range(db[at:end])
		o.Points = append(o.Points, p)
	}
	for _, v := range db[first:last] {
		if math.IsNaN(v) {
			o.Missing++
		}
	}
	_, o.Middle, _ = Range(db[first:last])
	return o, true
}

// Range returns the lowest, the middle and the highest level, or NaN without any.
func Range(db []float64) (low, middle, high float64) {
	have := slices.DeleteFunc(slices.Clone(db), math.IsNaN)
	if len(have) == 0 {
		return math.NaN(), math.NaN(), math.NaN()
	}
	slices.Sort(have)
	return have[0], Quantile(have, 0.5), have[len(have)-1]
}

// Quantile returns the level that a part q of the sorted levels stays below.
func Quantile(sorted []float64, q float64) float64 {
	at := float64(len(sorted)-1) * q
	low := int(at)
	high := min(low+1, len(sorted)-1)
	return sorted[low] + (sorted[high]-sorted[low])*(at-float64(low))
}
