package hackrf

import (
	"math"
	"os"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/profile"
)

func parsed(t *testing.T, name string, sw profile.Sweep, skip int) *rows {
	t.Helper()
	f, err := os.Open("testdata/" + name + ".out")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	r := newRows(sw, skip, nil)
	if err := r.read(f); err != nil {
		t.Fatal(err)
	}
	return r
}

// The captures come from the real hackrf_sweep, fed with a carrier at 98.5 MHz.
func TestParse_FindsTheCarrierInRealOutput(t *testing.T) {
	sw := profile.Sweep{StartHz: 88e6, StopHz: 108e6, BinWidthHz: 100_000, Sweeps: 2}
	r := parsed(t, "sweep-ok", sw, 0)
	db := r.bins.Mean()
	if len(db) != 204 {
		t.Fatalf("%d bins, want 204", len(db))
	}
	peak := 0
	for i, v := range db {
		if math.IsNaN(v) {
			t.Errorf("bin %d is empty", i)
		}
		if v > db[peak] {
			peak = i
		}
	}
	if hz := 88e6 + (float64(peak)+0.5)*r.bins.Width; math.Abs(hz-98.5e6) > r.bins.Width {
		t.Errorf("the peak is at %.0f Hz, want 98.5 MHz", hz)
	}
	if r.first.IsZero() || r.last.Before(r.first) || r.first.Location().String() != "UTC" {
		t.Errorf("times %v to %v", r.first, r.last)
	}
}

// 88 to 111 MHz makes the tool sweep up to 128 MHz.
func TestParse_TrimsWhatWasNotAskedFor(t *testing.T) {
	r := parsed(t, "sweep-wide", profile.Sweep{StartHz: 88e6, StopHz: 111e6, BinWidthHz: 100_000, Sweeps: 1}, 0)
	db := r.bins.Mean()
	if end := 88e6 + float64(len(db))*r.bins.Width; math.Abs(end-111e6) > r.bins.Width {
		t.Errorf("it ends at %.0f Hz, want 111 MHz", end)
	}
	for i, v := range db {
		if math.IsNaN(v) {
			t.Errorf("bin %d is empty", i)
		}
	}
}

func TestParse_LeavesOutWhatIsMissing(t *testing.T) {
	const at = "2026-12-24, 21:00:00.000000, "
	row := func(low, high, rest string) string {
		return at + low + ", " + high + ", 1666666.67, 12, " + rest + "\n"
	}
	sw := profile.Sweep{StartHz: 88e6, StopHz: 108e6, BinWidthHz: 1e6, Sweeps: 1}
	r := newRows(sw, 0, nil)
	if err := r.read(strings.NewReader(row("88000000", "93000000", "-50.00, -inf, -70.00") + row("103000000", "108000000", "-1.00, -2.00, -3.00"))); err != nil {
		t.Fatal(err)
	}
	db := r.bins.Mean()
	want := []float64{-50, math.NaN(), -70}
	for i, v := range db {
		w := math.NaN()
		if i < 3 {
			w = want[i]
		} else if i >= 9 {
			w = float64(8 - i)
		}
		if math.IsNaN(v) != math.IsNaN(w) || !math.IsNaN(v) && math.Abs(v-w) > 1e-9 {
			t.Errorf("bin %d is %v, want %v", i, v, w)
		}
	}

	good := row("88000000", "93000000", "-50.00, -60.00, -70.00")
	for name, bad := range map[string]string{
		"cut short":       good[:len(good)-20] + "\n",
		"words":           strings.Replace(good, "-60.00", "loud", 1),
		"other range":     strings.Replace(good, "88000000, 93000000", "2400000000, 2405000000", 1),
		"uneven range":    strings.Replace(good, "88000000, 93000000", "88000001, 93000001", 1),
		"other bin width": good + strings.Replace(row("93000000", "98000000", "-1.00, -1.00, -1.00, -1.00, -1.00"), ", 12,", ", 20,", 1),
		"no bins":         strings.Replace(good, ", 12,", ", 0,", 1),
		"impossible time": strings.Replace(good, "2026-12-24", "2026-13-24", 1),
		"endless line":    strings.Repeat("9", 2<<20),
	} {
		if err := newRows(sw, 0, nil).read(strings.NewReader(bad)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
