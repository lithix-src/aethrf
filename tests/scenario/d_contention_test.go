package scenario

import (
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestD_TwoDutiesShareOneReceiver(t *testing.T) {
	var first []string
	for range 3 {
		world(t, func(w *testkit.World) {
			w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("other"))
			w.Cfg.Duties = append(w.Cfg.Duties, config.Duty{ID: "other", ProfileID: "other", Cadence: 30 * time.Second})
			w.Start()
			defer w.Stop()
			w.Sleep(3 * time.Minute)
			var order []string
			for _, c := range w.Rx.Calls() {
				order = append(order, c.ProfileID)
			}
			if w.Rx.Peak() != 1 {
				t.Errorf("%d observations ran at once", w.Rx.Peak())
			}
			if first == nil {
				first = order
			}
			if !slices.Equal(first, order) {
				t.Errorf("order changed between runs:\n%v\n%v", first, order)
			}
		})
	}
	want := []string{"fm_baseline", "other", "other", "fm_baseline", "other", "other", "fm_baseline", "other", "other", "fm_baseline"}
	if !slices.Equal(first, want) {
		t.Errorf("order %v, want %v", first, want)
	}
}

func TestD_SlotsLostToAnotherDutyAreReported(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("slow"))
		w.Cfg.Duties = []config.Duty{
			{ID: "slow", ProfileID: "slow", Cadence: 10 * time.Minute},
			{ID: "quick", ProfileID: "fm_baseline", Cadence: 10 * time.Second},
		}
		w.Rx.Took = 25 * time.Second
		w.Start()
		defer w.Stop()
		w.Sleep(26 * time.Second)
		missed := w.Events("duty.slots_missed")
		if len(missed) != 1 || missed[0].DutyID != "quick" ||
			!contains(missed[0].Data, `"count":2`) || !contains(missed[0].Data, `"reason":"receiver_busy"`) {
			t.Errorf("slots missed: %+v", missed)
		}
	})
}
