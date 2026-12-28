package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AA. A question about nothing in particular starts with what was heard last of each kind, with
// who it was, also if newer records are of something else.
func TestAA_TheNewestRecordOfEachKind(t *testing.T) {
	world(t, func(w *testkit.World) {
		s := says(testkit.ModelSay{Text: "Two aircraft were heard [3]."})
		w.Cfg.Connections, w.Model = []config.Connection{modelConnection()}, &testkit.Model{Script: s.next}
		w.Cfg.Duties, w.Rx.Reads = nil, true
		w.Model.Serve(w.T)
		w.Start()
		defer w.Stop()
		run := func(key, recipe string) string {
			j := w.Owner().Submit(key, testkit.Scan{ProfileID: recipe, StartWithin: 60})
			w.Sleep(time.Minute)
			return w.Owner().Job(j.ID).ObservationID
		}
		heard := run("planes-01", readAircraft)
		first := ask(w, w.Owner(), discussPath, question("Which aircraft were heard?", nil))
		if n := len(first.Sources); n != 4 || first.Sources[2].Arguments["observation_id"] != heard {
			t.Errorf("the list of the newest records does not say who was heard, and the record was not opened: %+v", first.Sources)
		}
		run("levels-01", "fm_baseline")
		run("levels-02", "fm_baseline")

		d := ask(w, w.Owner(), discussPath, question("Which aircraft were heard?", nil))
		if len(d.Sources) != 4 || d.Sources[3].Tool != "aetherrf_read_signals" || d.Sources[2].Arguments["observation_id"] != heard {
			t.Fatalf("sources %+v", d.Sources)
		}
		if d.last().State != "answered" {
			t.Errorf("answer %+v", d.last())
		}
		asked := s.asks()
		if got := told(asked[len(asked)-1]); !strings.Contains(got, heard) || !strings.Contains(got, `"callsign"`) {
			t.Errorf("the model did not get who was heard:\n%s", got)
		}
	})
}
