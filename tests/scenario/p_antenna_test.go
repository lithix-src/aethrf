package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type antennaNow struct {
	Name, Kind string
	From       *int64 `json:"from_hz"`
	To         *int64 `json:"to_hz"`
	Assumed    bool
}

type antennaFinder struct {
	Antenna antennaNow
	Entries []struct {
		ID, Antenna, Rank string
		Advice            string `json:"antenna_advice"`
		Reception         struct{ State, Detail string }
	}
}

const antennaPath = "/v1/admin/antenna"

// P. A short, coiled antenna of which nobody knows the range is described as just that.
func TestP_AnAntennaOfUnknownRangeStaysUnknown(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		carriers(w, 98_500_000)
		w.Start()
		defer func() { w.Stop() }()
		owner := w.Owner()
		list := func() antennaFinder { return testkit.Want[antennaFinder](w.Owner(), 200, "GET", "/v1/finder", "", nil) }
		for _, e := range list().Entries {
			if e.Antenna == "unknown" || e.Advice == "" {
				t.Errorf("%s with the usual antenna: %+v", e.ID, e)
			}
		}

		coiled := map[string]any{"name": "Short coiled antenna", "kind": "coiled"}
		if a := testkit.Want[antennaNow](owner, 200, "PUT", antennaPath, "", coiled); a.Name != "Short coiled antenna" || a.Kind != "coiled" || a.From != nil || a.To != nil || a.Assumed {
			t.Errorf("antenna %+v", a)
		}
		w.Stop()
		w.Start()
		f := list()
		if f.Antenna.Kind != "coiled" || f.Antenna.From != nil || f.Antenna.Assumed {
			t.Errorf("after a restart: %+v", f.Antenna)
		}
		for _, e := range f.Entries {
			if e.Antenna != "unknown" || !strings.Contains(e.Advice, "not known") || strings.Contains(e.Advice, "Pull") || strings.Contains(e.Advice, " cm") {
				t.Errorf("%s: %+v", e.ID, e)
			}
			if e.ID == "fm-radio" && e.Rank != "good_start" {
				t.Errorf("FM radio is %s", e.Rank)
			}
		}

		w.Owner().Submit("check-0001", testkit.Scan{ProfileID: check, StartWithin: 60})
		w.Sleep(30 * time.Second)
		state := func(id string) (string, string) {
			for _, e := range list().Entries {
				if e.ID == id {
					return e.Reception.State, e.Reception.Detail
				}
			}
			return "", ""
		}
		if s, detail := state("ship-positions"); s != "nothing" || !strings.Contains(detail, "not known") {
			t.Errorf("ships: %s, %s", s, detail)
		}

		// Someone finds the marking on it. It is still the same antenna, so its results stay.
		testkit.Want[any](w.Owner(), 200, "PUT", antennaPath, "", map[string]any{"name": "Short coiled antenna", "kind": "coiled", "from_hz": 400_000_000, "to_hz": 470_000_000})
		if s, _ := state("fm-radio"); s != "active" {
			t.Errorf("FM radio is %s after the antenna was described better", s)
		}
		for _, e := range list().Entries {
			if want := map[string]string{"fm-radio": "outside", "sensors-433": "fits"}[e.ID]; want != "" && e.Antenna != want {
				t.Errorf("%s: %s, want %s", e.ID, e.Antenna, want)
			}
		}
		if e := w.Events("antenna.changed"); len(e) != 2 {
			t.Errorf("%d events", len(e))
		}
	})
}

func TestP_AnAntennaIsDescribedInFullOrNotAtAll(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		owner := w.Owner()
		for _, bad := range []map[string]any{
			{"kind": "coiled"},
			{"name": "Half", "from_hz": 400_000_000},
			{"name": "Half", "to_hz": 400_000_000},
			{"name": "Odd", "kind": "magic"},
		} {
			owner.Refused(400, "invalid_parameter", "PUT", antennaPath, "", bad)
		}
		// Whoever names the usual antenna the old way does not lose what is known about it.
		a := testkit.Want[antennaNow](owner, 200, "PUT", antennaPath, "", map[string]any{"name": "ANT500", "from_hz": 75_000_000, "to_hz": 1_000_000_000})
		if a.Kind != "telescopic" || a.Assumed {
			t.Errorf("antenna %+v", a)
		}
	})
}

func TestP_AnAgentSeesThatTheRangeIsUnknown(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		helper := w.Agent(w.Enroll("helper", "standalone", []string{"observe", "manage"}, []string{"fm_baseline"}).Secret)
		testkit.Use[args](helper, "aetherrf_set_antenna", args{"name": "Short coiled antenna", "kind": "coiled"})
		f := testkit.Use[antennaFinder](helper, "aetherrf_find_signals", args{"entry_id": "ship-positions"})
		if f.Antenna.Kind != "coiled" || f.Antenna.From != nil || f.Entries[0].Antenna != "unknown" || !strings.Contains(f.Entries[0].Advice, "not known") {
			t.Errorf("%+v", f)
		}
	})
}
