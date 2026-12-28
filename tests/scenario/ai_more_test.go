package scenario

import (
	"slices"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AI. After the look of the station, the model can still start what it misses.
func TestAI_TheModelCanScanAfterTheLook(t *testing.T) {
	s := says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "Done."})
	discussing(t, s, func(w *testkit.World) {
		d := askNow(w, w.Owner(), discussPath, looking("Look again", true))
		if got := d.recipes(); !slices.Equal(got, []string{"reception-check", "fm_baseline"}) {
			t.Errorf("%v, tools %v, last %s", got, s.asks()[0].Tools, s.asks()[len(s.asks())-1].Last()[:300])
		}
	})
}

// AI. A question about a record starts with what stands out in it, and where to look closer.
func TestAI_ARecordStartsWithItsSnapshot(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Done [2]."}), func(w *testkit.World) {
		id := w.Observations()[0].ID
		d := askNow(w, w.Owner(), discussPath, map[string]any{"question": "What is in it?", "look": true, "about": map[string]any{"observation_id": id}})
		if len(d.Sources) < 2 || d.Sources[0].Tool != "aetherrf_read_observations" || d.Sources[1].Tool != "aetherrf_read_snapshot" {
			t.Errorf("sources %+v", d.Sources)
		}
		if len(d.recipes()) != 0 {
			t.Error("reading a record started a scan")
		}
	})
}

// AI. The person sees the new look at once, also if the model never asks for a visual.
func TestAI_TheLookIsShown(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Done [1]."}), func(w *testkit.World) {
		everything(w)
		d := askNow(w, w.Owner(), discussPath, looking("What is on the air right now?", true))
		turn := d.Turns[0]
		if turn.Show == nil || turn.Show.Visual != "spectrum" || turn.Show.ObservationID != turn.Scans[0].ObservationID {
			t.Errorf("shown %+v, scans %+v", turn.Show, turn.Scans)
		}
	})
}
