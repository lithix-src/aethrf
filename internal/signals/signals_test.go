package signals

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// band makes noise as one FFT measures it, averaged over sweeps, with carriers on top.
func band(rng *rand.Rand, startHz int64, width float64, bins, sweeps int, carriers map[int64]float64) evidence.Spectrum {
	db := make([]float64, bins)
	for i := range db {
		p := 0.0
		for range sweeps {
			p += rng.ExpFloat64() * 1e-7 / float64(sweeps)
		}
		for hz, level := range carriers {
			if off := math.Abs(float64(startHz) + (float64(i)+0.5)*width - float64(hz)); off < width/2+60_000 {
				p += math.Pow(10, level/10)
			}
		}
		db[i] = 10 * math.Log10(p)
	}
	offset, scale, data := spectrum.Quantize(db)
	return evidence.Spectrum{StartHz: startHz, BinWidthHz: width, OffsetDB: offset, ScaleDB: scale, Data: data}
}

func TestFind_StationsAndNothingElse(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // Test data.
	want := []int64{88_500_000, 94_900_000, 95_300_000, 107_700_000}
	for range 200 {
		s := band(rng, 88e6, 98_039.2, 204, 1, map[int64]float64{want[0]: -50, want[1]: -38, want[2]: -45, want[3]: -52})
		found := Find(s, 1)
		if len(found) != len(want) {
			t.Fatalf("found %+v, want %v", found, want)
		}
		for i, f := range found {
			if d := f.Hz - want[i]; d < -80_000 || d > 80_000 {
				t.Errorf("found %d, want %d", f.Hz, want[i])
			}
			if f.AboveDB < 13 || f.LevelDB > -30 {
				t.Errorf("%+v", f)
			}
		}
	}
}

// Noise is not a signal, however often it is averaged.
func TestFind_Noise(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // Test data.
	for _, sweeps := range []int{1, 2, 4, 10} {
		wrong := 0
		for range 300 {
			wrong += len(Find(band(rng, 2400e6, 100_000, 1000, sweeps, nil), sweeps))
		}
		if wrong > 15 {
			t.Errorf("%d sweeps: %d signals in 300 spectra of noise", sweeps, wrong)
		}
	}
}

func TestFind_NoData(t *testing.T) {
	if got := Find(evidence.Spectrum{StartHz: 88e6, BinWidthHz: 1e5, ScaleDB: 1, Data: []byte{255, 255}}, 1); got != nil {
		t.Errorf("found %+v in nothing", got)
	}
	// A bin without data next to a signal does not spoil it.
	s := evidence.Spectrum{StartHz: 88e6, BinWidthHz: 1e5, OffsetDB: -100, ScaleDB: 1, Data: []byte{10, 10, 255, 60, 10, 10, 10, 10}}
	if got := Find(s, 1); len(got) != 1 || got[0].Hz < 88_349_000 || got[0].Hz > 88_351_000 {
		t.Errorf("found %+v", got)
	}
}
