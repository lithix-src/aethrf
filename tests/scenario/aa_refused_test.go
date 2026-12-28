package scenario

import (
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AA. A scan that the station refused does not stand in the way of the next one.
func TestAA_AnotherScanAfterARefusedOne(t *testing.T) {
	s := says(uses("start_scan", `{"profile_id":"find-aircraft-messages","why":"Who is there?"}`), uses("start_scan", lookAgain), testkit.ModelSay{Text: "Done."})
	discussing(t, s, func(w *testkit.World) {
		d := operatedOn(w.Owner(), ask(w, w.Owner(), discussPath, allowed("Look!")).ID)
		if got := d.Turns[0].Scans; len(got) != 1 || got[0].ProfileID != "fm_baseline" || got[0].State != "succeeded" {
			t.Errorf("%+v, it was told %s", got, s.asks()[2].Last())
		}
	})
}
