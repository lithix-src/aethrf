package signals

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// wide is a scan of 1 MHz to 6 GHz whose noise is 15 dB higher from 2 GHz up.
func wide(sweeps int, carriers map[int64]float64) evidence.Spectrum {
	rng := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // Test data.
	low := band(rng, 1e6, 100_000, 19_990, sweeps, carriers)
	high := band(rng, 2e9, 100_000, 40_000, sweeps, nil)
	db := spectrum.Decode(low.OffsetDB, low.ScaleDB, low.Data)
	for _, v := range spectrum.Decode(high.OffsetDB, high.ScaleDB, high.Data) {
		db = append(db, v+15)
	}
	offset, scale, data := spectrum.Quantize(db)
	return evidence.Spectrum{StartHz: 1e6, BinWidthHz: 100_000, OffsetDB: offset, ScaleDB: scale, Data: data}
}

// Noise differs across 6 GHz, and a crowded band must not hide the others.
func TestFind_WideScan(t *testing.T) {
	carriers := map[int64]float64{162_550_000: -58, 1_090_000_000: -56}
	for hz := int64(88_100_000); hz < 108_000_000; hz += 800_000 {
		carriers[hz] = -30
	}
	found := Find(wide(20, carriers), 20)
	var fm int
	for _, f := range found {
		if bands.At(f.Hz).Type == bands.FMBroadcast {
			fm++
		}
	}
	near := func(hz int64) bool {
		return slices.ContainsFunc(found, func(f Signal) bool { return f.Hz > hz-100_000 && f.Hz < hz+100_000 })
	}
	if fm != 8 || !near(162_550_000) || !near(1_090_000_000) || len(found) > 20 {
		t.Errorf("%d FM stations of %d signals: %+v", fm, len(found), found)
	}
}

func TestFind_WideNoise(t *testing.T) {
	for _, sweeps := range []int{1, 4, 20} {
		if found := Find(wide(sweeps, nil), sweeps); len(found) > 60 {
			t.Errorf("%d sweeps: %d signals in nothing but noise", sweeps, len(found))
		}
	}
}

// A television block or a phone tower can fill most of a stretch of spectrum.
func TestFind_WideScanWithFullBands(t *testing.T) {
	carriers := map[int64]float64{}
	for hz := int64(620_000_000); hz < 680_000_000; hz += 100_000 {
		carriers[hz] = -50
	}
	if found := Find(wide(20, carriers), 20); !slices.ContainsFunc(found, func(f Signal) bool { return bands.At(f.Hz).Type == bands.MobilePhone }) {
		t.Errorf("a block of 60 MHz is missed: %+v", found)
	}
}
