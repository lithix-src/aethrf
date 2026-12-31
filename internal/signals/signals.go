// Package signals finds signals in a spectrum. It says where they are and how strong, not
// what they are: package bands knows what is likely. It is pure.
package signals

import (
	"cmp"
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// most bounds how many signals one spectrum can have. The strongest are kept.
const most = 60

// Signal is a peak that stands clearly above the noise.
type Signal struct {
	Hz      int64
	LevelDB float64
	AboveDB float64
	// Own says that the receiver probably made it itself. It is known only for a stored signal.
	Own bool
}

// Margin is how far above the median a bin must be. One sweep measures each bin once, and
// noise then varies so much that 1 bin in 100 is 8 dB above the median by chance. With 13 dB
// that happens about once in a million bins. Averaging makes noise steadier.
func Margin(sweeps int) float64 {
	switch {
	case sweeps <= 1:
		return 13
	case sweeps < 4:
		return 10
	}
	return 8
}

// Find returns the signals in s, in order of frequency. sweeps is how many it averages.
func Find(s evidence.Spectrum, sweeps int) []Signal {
	db := spectrum.Decode(s.OffsetDB, s.ScaleDB, s.Data)
	noise := levels(db, s.BinWidthHz, sweeps)
	hz := func(i int) int64 { return s.StartHz + int64(math.Round((float64(i)+0.5)*s.BinWidthHz)) }
	var peaks []int
	for i, v := range db {
		if v >= noise[i]+Margin(sweeps) { // Never true for a bin without data.
			peaks = append(peaks, i)
		}
	}
	slices.SortStableFunc(peaks, func(a, b int) int { return cmp.Compare(db[b], db[a]) })
	taken := make([]bool, len(db))
	var out []Signal
	limit, perBand := most, map[int64]int{}
	if isWide(len(db), s.BinWidthHz) {
		limit = len(peaks)
	}
	for _, i := range peaks {
		if len(out) == limit {
			break
		}
		// A bin next to a stronger one that already counts is part of that signal.
		if taken[i] {
			continue
		}
		reach := int(math.Max(1, math.Round(float64(bands.At(hz(i)).ApartHz)/s.BinWidthHz)))
		for k := max(0, i-reach); k <= min(len(db)-1, i+reach); k++ {
			taken[k] = true
		}
		if limit != most {
			// The strongest few of each band are enough, or one crowded band would hide the rest.
			b := bands.At(hz(i)).FromHz
			if bands.At(hz(i)).Type == bands.Unknown {
				b = -1 - hz(i)/windowHz
			}
			if perBand[b] == MostPerBand {
				continue
			}
			perBand[b]++
		}
		out = append(out, Signal{Hz: center(s, db, i, hz), LevelDB: round(db[i]), AboveDB: round(db[i] - noise[i])})
	}
	slices.SortFunc(out, func(a, b Signal) int { return cmp.Compare(a.Hz, b.Hz) })
	return out
}

// Noise returns the noise at every bin, as Find judges it. A bin without it has +Inf.
func Noise(s evidence.Spectrum, sweeps int) []float64 {
	return levels(spectrum.Decode(s.OffsetDB, s.ScaleDB, s.Data), s.BinWidthHz, sweeps)
}

// A scan of more than twice the window is wide.
const (
	windowHz = 100_000_000
	// MostPerBand is how many signals of one band a wide scan has at most. There may be more.
	MostPerBand = 8
)

func isWide(bins int, width float64) bool { return float64(bins)*width > 2*windowHz }

// levels returns the noise at every bin. A receiver is not equally sensitive across
// gigahertz, so a wide scan is judged piece by piece. There the noise is taken from the
// quietest quarter, because a band full of transmitters can fill most of a piece.
func levels(db []float64, width float64, sweeps int) []float64 {
	out := make([]float64, len(db))
	fill := func(part []float64, v float64, ok bool) {
		for i := range part {
			if part[i] = v; !ok {
				part[i] = math.Inf(1)
			}
		}
	}
	if !isWide(len(db), width) {
		v, ok := quantile(db, 2)
		fill(out, v, ok)
		return out
	}
	step := int(windowHz / width)
	for low := 0; low < len(db); low += step {
		high := min(len(db), low+step)
		if len(db)-high < step/2 {
			high = len(db) // A short rest has too few bins of its own.
		}
		v, ok := quantile(db[low:high], 4)
		// The middle level lies this much above it. Averaging brings the two together.
		fill(out[low:high], v+3.8/math.Sqrt(float64(max(1, sweeps))), ok)
		if high == len(db) {
			break
		}
	}
	return out
}

func round(v float64) float64 { return math.Round(v*10) / 10 }

// quantile returns the level that one in n bins stays below: 2 for the median.
func quantile(db []float64, n int) (float64, bool) {
	have := slices.DeleteFunc(slices.Clone(db), math.IsNaN)
	if len(have) == 0 {
		return 0, false
	}
	slices.Sort(have)
	return have[len(have)/n], true
}

// center weighs the bins around a peak, because a signal is often wider than one bin.
func center(s evidence.Spectrum, db []float64, i int, hz func(int) int64) int64 {
	// FM stations are about 200 kHz wide, and nothing here needs more.
	reach := int(min(2, math.Ceil(100_000/s.BinWidthHz)))
	var sum, total float64
	for k := max(0, i-reach); k <= min(len(db)-1, i+reach); k++ {
		if math.IsNaN(db[k]) {
			continue
		}
		p := math.Pow(10, db[k]/10)
		sum += p * float64(hz(k)-hz(i))
		total += p
	}
	return hz(i) + int64(math.Round(sum/total))
}
