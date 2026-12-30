package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BN. The usual page is made of panels, too. Fixed rules choose them from the records, and nobody is needed for it.
func TestBN_TheUsualPageShowsWhatMatters(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
		w.Rx.Reads = true
		w.Start()
		defer w.Stop()
		is := func(when, third, why string) shownPanel {
			t.Helper()
			d := shown(w.Owner())
			if d.View != nil || d.Usual.Layout != "main_left" || len(d.Usual.Panels) != 3 {
				t.Fatalf("%s: %+v", when, d)
			}
			first, board, last := d.Usual.Panels[0], d.Usual.Panels[1], d.Usual.Panels[2]
			if first.Panel != "spectrum_focus" || first.FromHz != 88_000_000 || first.ToHz != 108_000_000 || board.Panel != "situation_board" {
				t.Errorf("%s: %+v", when, d.Usual)
			}
			if last.Panel != third || !strings.Contains(d.Usual.Why, why) {
				t.Errorf("%s: %+v, because %q", when, last, d.Usual.Why)
			}
			return last
		}
		if p := is("before the first scan", "waterfall_slice", "no station"); p.Ready || p.FromHz != 88_000_000 {
			t.Errorf("an empty waterfall says %+v", p)
		}
		carriers(w, 90_150_000, 94_950_000)
		w.Sleep(150 * time.Second)
		calls := len(w.Rx.Calls())
		if p := is("after some scans", "live_tuner", "strongest station"); !p.Ready || p.Hz < 88_000_000 || p.Hz > 108_000_000 {
			t.Errorf("the player %+v", p)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading it used the receiver %d times", n-calls)
		}
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(2 * time.Minute)
		if p := is("after aircraft said where they are", "geo_map", "Aircraft"); !p.Ready || p.Kind != "aircraft" {
			t.Errorf("the map %+v", p)
		}
		w.Sleep(2 * time.Hour)
		is("when that is long ago", "live_tuner", "strongest station")

		// It is there beside an arranged view, so a page can change it by hand and go back to it.
		d := arrange(w.Owner(), panels(panel("geo_map")))
		if d.View == nil || len(d.Usual.Panels) != 3 {
			t.Errorf("%+v", d)
		}
		body := panels()
		for _, p := range d.Usual.Panels {
			one := panel(p.Panel)
			if p.FromHz > 0 {
				one["from_hz"], one["to_hz"] = p.FromHz, p.ToHz
			}
			if p.Hz > 0 {
				one["frequency_hz"] = p.Hz
			}
			body["panels"] = append(body["panels"].([]map[string]any), one)
		}
		body["layout"] = d.Usual.Layout
		if v := arrange(w.Owner(), body).View; len(v.Panels) != 3 || v.Layout != "main_left" {
			t.Errorf("its own panels are %+v", v)
		}
		if d := testkit.Want[dashboard](w.Owner(), 200, "DELETE", viewPath, "", nil); d.View != nil || len(d.Usual.Panels) != 3 {
			t.Errorf("after the reset %+v", d)
		}
	})
}
