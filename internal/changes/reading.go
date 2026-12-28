package changes

import (
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// Reading is what one observation measured.
type Reading struct {
	Spectrum evidence.Spectrum
	Signals  []signals.Signal
	Gains    profile.Gains
	Serial   string
	Sweeps   int // How many the spectrum averages.
}

// same says whether two peaks are close enough to be one signal.
func same(a, b int64, width float64) bool {
	return math.Abs(float64(a-b)) <= max(float64(bands.At(a).ApartHz)/2, 1.5*width)
}

// Has reports whether one of its signals is at a frequency.
func (r Reading) Has(hz int64) bool {
	return slices.ContainsFunc(r.Signals, func(s signals.Signal) bool { return same(hz, s.Hz, r.Spectrum.BinWidthHz) })
}

func (r Reading) db(code byte) float64 {
	if code == 255 {
		return math.NaN()
	}
	return r.Spectrum.OffsetDB + r.Spectrum.ScaleDB*float64(code)
}

// level is the strongest bin where a signal is.
func (r Reading) level(hz int64) float64 {
	s := r.Spectrum
	at := int(math.Floor(float64(hz-s.StartHz) / s.BinWidthHz))
	if at < 0 || at >= len(s.Data) {
		return math.NaN()
	}
	reach := Reach(hz, s.BinWidthHz)
	out := math.NaN()
	for _, code := range s.Data[max(0, at-reach):min(len(s.Data), at+reach+1)] {
		if v := r.db(code); math.IsNaN(out) || v > out {
			out = v
		}
	}
	return out
}

// Reach is how many bins on either side of a frequency can hold its signal.
func Reach(hz int64, width float64) int { return max(1, int(float64(bands.At(hz).ApartHz)/3/width)) }

// noise is the middle level of all bins.
func (r Reading) noise() float64 {
	db := slices.DeleteFunc(spectrum.Decode(r.Spectrum.OffsetDB, r.Spectrum.ScaleDB, r.Spectrum.Data), math.IsNaN)
	if len(db) == 0 {
		return math.NaN()
	}
	slices.Sort(db)
	return quantile(db, 0.5)
}

func quantile(sorted []float64, q float64) float64 { return spectrum.Quantile(sorted, q) }
