package changes

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/signals"
)

// plateaus makes a noisy level that is at each of the given values for a number of scans.
func plateaus(spread float64, parts ...[2]float64) (out []float64) {
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // Test data.
	for _, p := range parts {
		for range int(p[1]) {
			out = append(out, p[0]+(rng.Float64()*2-1)*spread)
		}
	}
	return out
}

func TestJumps(t *testing.T) {
	gone := math.NaN()
	for name, c := range map[string]struct {
		levels []float64
		at     []int
	}{
		"steady but noisy":     {plateaus(4, [2]float64{-40, 200}), nil},
		"down and up":          {plateaus(3, [2]float64{-40, 30}, [2]float64{-65, 20}, [2]float64{-40, 30}), []int{30, 50}},
		"one short dip":        {plateaus(1, [2]float64{-40, 30}, [2]float64{-75, 2}, [2]float64{-40, 30}), nil},
		"three scans are held": {plateaus(1, [2]float64{-40, 30}, [2]float64{-75, 3}, [2]float64{-40, 30}), []int{30, 33}},
		"not over yet":         {plateaus(1, [2]float64{-40, 30}, [2]float64{-75, 2}), nil},
		"no data between":      {append(append(plateaus(1, [2]float64{-40, 20}), gone, gone), plateaus(1, [2]float64{-60, 20})...), []int{22}},
		"a slow drift":         {plateaus(0, [2]float64{-40, 12}, [2]float64{-46, 12}, [2]float64{-52, 12}, [2]float64{-58, 12}), nil},
		"nothing":              {nil, nil},
	} {
		got := jumps(c.levels)
		ok := len(got) == len(c.at)
		for i := 0; ok && i < len(got); i++ {
			ok = got[i].At == c.at[i]
		}
		if !ok {
			t.Errorf("%s: %+v, want %v", name, got, c.at)
		}
	}
}

// Two stations can share some of their jumps. Saying that the other one stayed would be wrong.
func TestSwingsSayWhatIsShared(t *testing.T) {
	low := func(i int, ranges ...[2]int) byte {
		for _, r := range ranges {
			if i >= r[0] && i < r[1] {
				return 30
			}
		}
		return 60
	}
	var readings []Reading
	for i := range 100 {
		data := make([]byte, 200)
		data[20], data[69], data[119] = 60, low(i, [2]int{20, 40}, [2]int{50, 60}, [2]int{70, 80}), low(i, [2]int{50, 60})
		readings = append(readings, Reading{
			Spectrum: evidence.Spectrum{StartHz: 88e6, BinWidthHz: 1e5, OffsetDB: -100, ScaleDB: 1, Data: data},
			Signals:  []signals.Signal{{Hz: 90_050_000}, {Hz: 94_950_000}, {Hz: 99_950_000}},
		})
	}
	got := FindSwings(readings)
	if got.Of != 3 || got.Together != 0 || len(got.Each) != 2 {
		t.Fatalf("%+v", got)
	}
	if a, b := got.Each[0], got.Each[1]; a.Hz != 94_950_000 || len(a.Jumps) != 6 || a.With != 0 || a.Some != 1 || b.With != 1 || b.Some != 0 {
		t.Errorf("%+v", got.Each)
	}
}
