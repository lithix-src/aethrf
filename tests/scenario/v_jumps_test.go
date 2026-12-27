package scenario

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// jumping makes stations of which some lose 30 dB in every other half hour.
func jumping(w *testkit.World, steady, unsteady []int64) {
	began := w.Now()
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := w.Rx.Healthy(ctx, req)
		if s := req.Profile.Sweep; err == nil && s != nil {
			e.Spectrum = testkit.Band(s.StartHz, float64(s.BinWidthHz), int((s.StopHz-s.StartHz)/s.BinWidthHz), slices.Concat(steady, unsteady)...)
			if w.Now().Sub(began)/(30*time.Minute)%2 == 1 {
				for _, hz := range unsteady {
					e.Spectrum.Data[(hz-s.StartHz)/s.BinWidthHz] -= 30
				}
			}
		}
		return e, err
	})
}

// V. The usual range of a level that jumps is so wide that no single scan is unusual. That
// is worth a look in itself.
func TestV_ALevelThatJumpsIsNotAsUsual(t *testing.T) {
	world(t, func(w *testkit.World) {
		jumping(w, []int64{90_150_000, 92_550_000, 101_150_000}, []int64{94_950_000})
		w.Start()
		defer w.Stop()
		w.Sleep(40 * time.Minute)
		if h := highlights(w, w.Records()[0].ID); h.find("level_jumps") != nil {
			t.Errorf("one jump is a change, and no habit: %+v", h.find("level_jumps"))
		}
		w.Sleep(95 * time.Minute)
		h := highlights(w, w.Records()[0].ID)
		x := h.find("level_jumps")
		if x == nil || x.Weight != "look" || x.Basis != "compared" || x.Hz != 94_950_000 || !strings.Contains(x.Plain, "4 times") {
			t.Fatalf("%+v", h)
		}
		// Whether others moved too is measured. Why it moved is not.
		if !strings.Contains(x.Plain, "other signals did not jump") || !strings.HasPrefix(x.CannotTell, "Why") || h.find("as_usual") != nil {
			t.Errorf("%+v", x)
		}
	})
}

func TestV_SignalsThatJumpTogetherAreOneHighlight(t *testing.T) {
	world(t, func(w *testkit.World) {
		jumping(w, []int64{90_150_000}, []int64{92_550_000, 94_950_000, 98_550_000, 101_150_000})
		w.Start()
		defer w.Stop()
		w.Sleep(135 * time.Minute)
		h := highlights(w, w.Records()[0].ID)
		if x := h.find("level_jumps"); x == nil || x.Hz != 0 || strings.Count(h.kinds(), "level_jumps") != 1 || !strings.Contains(x.Title, "together") || !strings.Contains(x.Plain, "4 of 5") {
			t.Errorf("%+v", h)
		}
	})
}
