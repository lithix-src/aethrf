package scenario

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BI. The local agent reads another station only if there is one, and says whose evidence it is.
func TestBI_TheLocalAgentNamesTheStation(t *testing.T) {
	const tool = "aetherrf_read_other_station"
	testkit.Validator(t)
	s := says(testkit.ModelSay{Text: "I know of no other."}, uses(tool, `{"other_id":"cabin","what":"observations"}`), seeks("weather near cabin.lan"), testkit.ModelSay{Text: "In the cabin one scan was made [2]."})
	web := theWeb()
	m := &testkit.Model{Script: s.next, Web: web}
	synctest.Test(t, func(t *testing.T) {
		w, cabin := testkit.NewWorld(t), testkit.NewWorld(t)
		cabin.Cfg.StationID, w.Cfg.Connections = "cabin-station", []config.Connection{modelConnection()}
		m.Serve(t)
		web.Serve(t)
		cabin.Start()
		defer cabin.Stop()
		w.Far = testkit.ServeElsewhere(t, cabin)
		w.Far.Model = m
		w.Start()
		defer w.Stop()
		allowSearch(w, "wikipedia")
		w.Sleep(150 * time.Second)
		ask(w, w.Owner(), discussPath, question("Is there anything in the cabin?", nil))
		if first := s.asks()[0]; slices.Contains(first.Tools, tool) || strings.Contains(told(first), "The person has other stations") {
			t.Error("the model hears of other stations although there are none")
		}

		login := cabin.Enroll("home", "standalone", []string{"observe"}, nil).Secret
		testkit.Want[testkit.OtherStation](w.Owner(), 200, "PUT", cabinAdmin, "", adding(w.Far, login))
		d := research(w, question("What was recorded in the cabin?", nil))
		asks := s.asks()
		if !slices.Contains(asks[1].Tools, tool) || !strings.Contains(told(asks[1]), "“In the cabin” with other_id cabin") {
			t.Errorf("%v", asks[1].Tools)
		}
		if last := asks[2].Last(); !strings.Contains(last, "This is from the other station “In the cabin” and not from this one") {
			t.Errorf("%.300s", last)
		}
		if got := d.Sources[len(d.Sources)-1]; got.Tool != tool {
			t.Errorf("%+v", d.Sources)
		}
		if len(web.Calls()) != 0 {
			t.Errorf("sent %+v", web.Calls())
		}
	})
}
