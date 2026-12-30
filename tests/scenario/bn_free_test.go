package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type sizedPanel struct {
	Panel         string
	Width, Height int
}

func sizes(w *testkit.World) (layout string, out []sizedPanel) {
	d := testkit.Get[struct {
		View struct {
			Layout string
			Panels []sizedPanel
		}
	}](w, dashPath, nil)
	return d.View.Layout, d.View.Panels
}

// BN. In a free layout there are up to eight panels, and each is as large as someone made it.
func TestBN_PanelsOfAnySize(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(90 * time.Second)
		first := arrange(w.Owner(), panels(panel("spectrum_focus", "width", 8, "height", 6), panel("situation_board"), panel("geo_map", "height", 3))).View
		layout, got := sizes(w)
		want := []sizedPanel{{"spectrum_focus", 8, 6}, {"situation_board", 6, 5}, {"geo_map", 6, 3}}
		if layout != "free" || len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
			t.Fatalf("%s %+v", layout, got)
		}
		// Another size is another view, and one step back leads to the first. The usual size, said or not, is the same.
		if again := arrange(w.Owner(), panels(panel("spectrum_focus", "width", 8, "height", 6), panel("situation_board", "width", 6), panel("geo_map", "height", 3))).View; again.ID != first.ID {
			t.Errorf("the same view has a new ID")
		}
		second := arrange(w.Owner(), panels(panel("spectrum_focus", "width", 12, "height", 6), panel("situation_board"), panel("geo_map", "height", 3))).View
		if second.ID == first.ID {
			t.Error("a wider panel is no new view")
		}
		if d := testkit.Want[dashboard](w.Owner(), 200, "POST", backPath, "", nil); d.View == nil || d.View.ID != first.ID {
			t.Errorf("one step back leads to %+v", d.View)
		}
		type guide struct {
			Layouts []struct {
				Name    string
				Panels  int
				AtLeast int `json:"at_least"`
			}
		}
		if all := testkit.Want[guide](w.Owner(), 200, "GET", "/v1/page", "", nil).Layouts; all[len(all)-1].Name != "free" || all[len(all)-1].Panels != 8 || all[len(all)-1].AtLeast != 1 {
			t.Errorf("an agent is told of the layouts %+v", all)
		}
		eight := panels(panel("spectrum_focus"), panel("waterfall_slice"), panel("situation_board"), panel("geo_map"), panel("geo_map", "kind", "ships"),
			panel("band_context"), panel("live_tuner", "frequency_hz", 98_500_000), panel("live_tuner", "frequency_hz", 94_900_000))
		eight["layout"] = "free"
		if v := arrange(w.Owner(), eight).View; v.Layout != "free" || len(v.Panels) != 8 {
			t.Errorf("%+v", v)
		}
		was := shown(w.Owner()).View.ID
		nine := panels(append(eight["panels"].(pointers), panel("geo_map", "kind", "aircraft"))...)
		nine["layout"] = "free"
		four := panels(panel("spectrum_focus"), panel("waterfall_slice"), panel("situation_board"), panel("geo_map"))
		fixed := panels(panel("geo_map", "width", 6))
		fixed["layout"] = "single"
		for why, body := range map[string]any{
			"nine": nine, "four without saying free": four, "a size in a fixed layout": fixed,
			"too narrow": panels(panel("geo_map", "width", 2)), "too wide": panels(panel("geo_map", "width", 13)), "too high": panels(panel("geo_map", "height", 13)), "no height": panels(panel("geo_map", "height", 0)),
			"the same in two sizes": panels(panel("geo_map", "width", 6), panel("geo_map", "width", 4)),
		} {
			testkit.Want[testkit.Problem](w.Owner(), 400, "PUT", viewPath, "", body)
			if now := shown(w.Owner()).View.ID; now != was {
				t.Errorf("%s changed the page", why)
			}
		}
	})
}
