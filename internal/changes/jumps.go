package changes

import (
	"math"
	"slices"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// The page draws the same jumps, with the same limits, in js/lib/change.js.
const (
	JumpDB = 10.0 // By which a level must move.
	Hold   = 3    // Scans in a row for which it must stay there.
	recent = 12   // Scans that say what the level was.
	habit  = 2    // Jumps that make a signal unsteady. A single one is an ordinary change.
)

// Jump is a scan at which a level moved and then stayed.
type Jump struct {
	At           int // Which reading.
	FromDB, ToDB float64
}

// Swing is a signal whose level jumped more than once.
type Swing struct {
	Hz    int64
	Jumps []Jump
	With  int // Other signals that made most of these jumps too.
	Some  int // Other signals that made at least one of them, but not most.
}

// Swings is how the levels of a band moved.
type Swings struct {
	Each     []Swing // The unsteady ones, most jumps first.
	Of       int     // Signals that were followed.
	Together int     // How many jumped at the same moment, if that was most of them. Else 0.
}

// Jumps finds where a level moved, in readings that were made alike, oldest first.
func Jumps(readings []Reading, hz int64) []Jump {
	levels := make([]float64, len(readings))
	for i, r := range readings {
		levels[i] = r.level(hz)
	}
	return jumps(levels)
}

// JumpsIn finds them in levels alone. NaN stands for a scan without data.
func JumpsIn(levels []float64) []Jump { return jumps(levels) }

func jumps(levels []float64) (out []Jump) {
	var at []int
	for i, v := range levels {
		if !math.IsNaN(v) {
			at = append(at, i)
		}
	}
	var held []float64 // What the level was lately.
	for k := 0; k < len(at); k++ {
		v := levels[at[k]]
		if len(held) < Hold {
			held = append(held, v)
			continue
		}
		was := median(held)
		if math.Abs(v-was) < JumpDB {
			held = append(held[max(0, len(held)-recent+1):], v)
			continue
		}
		if k+Hold > len(at) {
			break
		}
		next := make([]float64, 0, Hold)
		for _, i := range at[k : k+Hold] {
			if (levels[i]-was)*(v-was) > 0 && math.Abs(levels[i]-was) >= JumpDB {
				next = append(next, levels[i])
			}
		}
		if len(next) < Hold {
			continue // Too short to say that it stayed.
		}
		out = append(out, Jump{At: at[k], FromDB: was, ToDB: median(next)})
		held = next
		k += Hold - 1
	}
	return out
}

func median(v []float64) float64 {
	sorted := slices.Sorted(slices.Values(v))
	return quantile(sorted, 0.5)
}

// FindSwings follows every signal that was often there in a band where signals normally stay
// on the air. Elsewhere, coming and going means nothing.
func FindSwings(readings []Reading) Swings {
	seen := map[int64]int{}
	var hz []int64
	for _, r := range slices.Backward(readings) {
		for _, s := range r.Signals {
			if bands.At(s.Hz).Pattern != bands.Steady {
				continue
			}
			i := slices.IndexFunc(hz, func(have int64) bool { return same(have, s.Hz, r.Spectrum.BinWidthHz) })
			if i < 0 {
				i, hz = len(hz), append(hz, s.Hz)
			}
			seen[hz[i]]++
		}
	}
	hz = slices.DeleteFunc(hz, func(f int64) bool { return 5*seen[f] < len(readings) })
	out := Swings{Of: len(hz)}
	all := make([][]Jump, len(hz))
	for i, f := range hz {
		all[i] = Jumps(readings, f)
	}
	for i, f := range hz {
		if len(all[i]) < habit {
			continue
		}
		one := Swing{Hz: f, Jumps: all[i]}
		for k := range all {
			if k == i {
				continue
			}
			switch n := shared(all[i], all[k]); {
			case 2*n > len(all[i]):
				one.With++
			case n > 0:
				one.Some++
			}
		}
		out.Each = append(out.Each, one)
		if n := one.With + 1; n >= common && 2*n >= len(hz) {
			out.Together = max(out.Together, n)
		}
	}
	slices.SortStableFunc(out.Each, func(a, b Swing) int { return len(b.Jumps) - len(a.Jumps) })
	return out
}

// shared counts the jumps of a that b made too: in the same direction, at most a scan apart.
func shared(a, b []Jump) (n int) {
	for _, x := range a {
		if slices.ContainsFunc(b, func(y Jump) bool {
			return y.At-x.At <= 1 && x.At-y.At <= 1 && (x.ToDB > x.FromDB) == (y.ToDB > y.FromDB)
		}) {
			n++
		}
	}
	return n
}
