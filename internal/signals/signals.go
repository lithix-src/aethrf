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
}

// margin is how far above the median a bin must be. One sweep measures each bin once, and
// noise then varies so much that 1 bin in 100 is 8 dB above the median by chance. With 13 dB
// that happens about once in a million bins. Averaging makes noise steadier.
func margin(sweeps int) float64 {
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
	noise, ok := median(db)
	if !ok {
		return nil
	}
	hz := func(i int) int64 { return s.StartHz + int64(math.Round((float64(i)+0.5)*s.BinWidthHz)) }
	var peaks []int
	for i, v := range db {
		if v >= noise+margin(sweeps) { // Never true for a bin without data.
			peaks = append(peaks, i)
		}
	}
	slices.SortStableFunc(peaks, func(a, b int) int { return cmp.Compare(db[b], db[a]) })
	taken := make([]bool, len(db))
	var out []Signal
	for _, i := range peaks {
		if len(out) == most {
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
		out = append(out, Signal{Hz: center(s, db, i, hz), LevelDB: round(db[i]), AboveDB: round(db[i] - noise)})
	}
	slices.SortFunc(out, func(a, b Signal) int { return cmp.Compare(a.Hz, b.Hz) })
	return out
}

func round(v float64) float64 { return math.Round(v*10) / 10 }

func median(db []float64) (float64, bool) {
	have := slices.DeleteFunc(slices.Clone(db), math.IsNaN)
	if len(have) == 0 {
		return 0, false
	}
	slices.Sort(have)
	return have[len(have)/2], true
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
