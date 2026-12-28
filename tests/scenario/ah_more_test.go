package scenario

import (
	"slices"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AH. After the look of the station, the model can still start what it misses.
func TestAH_TheModelCanScanAfterTheLook(t *testing.T) {
	s := says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "Done."})
	discussing(t, s, func(w *testkit.World) {
		d := askNow(w, w.Owner(), discussPath, looking("Look again", true))
		if got := d.recipes(); !slices.Equal(got, []string{"reception-check", "fm_baseline"}) {
			t.Errorf("%v, tools %v, last %s", got, s.asks()[0].Tools, s.asks()[len(s.asks())-1].Last()[:300])
		}
	})
}
