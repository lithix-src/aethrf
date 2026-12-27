package spectrum

import (
	"math"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

func TestOutlineOf(t *testing.T) {
	s := evidence.Spectrum{StartHz: 1000, BinWidthHz: 10, OffsetDB: -100, ScaleDB: 1, Data: []byte{10, 20, 90, 30, 255, 255, 40}}
	o, ok := OutlineOf(s, 0, 1e6, 4)
	if !ok || o.Bins != 7 || o.Missing != 2 || o.PerPoint != 2 || len(o.Points) != 4 || o.Middle != -70 {
		t.Fatalf("%+v", o)
	}
	if p := o.Points[1]; p.FromHz != 1020 || p.ToHz != 1040 || p.Low != -70 || p.High != -10 || p.Middle != -40 {
		t.Errorf("%+v", p)
	}
	if p := o.Points[2]; !math.IsNaN(p.Low) || !math.IsNaN(p.High) {
		t.Errorf("a hole was filled: %+v", p)
	}
	if o, ok = OutlineOf(s, 1015, 1035, 200); !ok || o.Bins != 2 || o.Points[0].FromHz != 1010 {
		t.Errorf("by the centers of the bins: %+v", o)
	}
	for _, r := range [][2]int64{{0, 1000}, {1070, 2000}, {1016, 1017}} {
		if o, ok = OutlineOf(s, r[0], r[1], 5); ok {
			t.Errorf("%v: %+v", r, o)
		}
	}
}
