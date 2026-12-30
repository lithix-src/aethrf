package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type shownPanel struct {
	Panel, Title, Missing, Kind string

	Ready         bool
	Hz            int64  `json:"frequency_hz"`
	FromHz        int64  `json:"from_hz"`
	ToHz          int64  `json:"to_hz"`
	ObservationID string `json:"observation_id"`
	BaselineID    string `json:"baseline_id"`
	Hours         int
}

type shownView struct {
	ID, By, Layout, Summary string

	SetAt  time.Time `json:"set_at"`
	Speak  bool      `json:"speak_summary"`
	Panels []shownPanel
	testkit.Attribution
}

type dashboard struct {
	View      *shownView
	CanGoBack bool `json:"can_go_back"`
	Usual     struct {
		Layout, Why string
		Panels      []shownPanel
	}
}

type dashboardChange struct {
	ID, Action, By string
	At             time.Time
	ViewID         string `json:"view_id"`
	Request        *struct {
		Layout string
		Speak  bool `json:"speak_summary"`
		Panels []map[string]any
	}
	testkit.Attribution
}

const (
	dashPath = "/v1/dashboard"
	viewPath = "/v1/dashboard/view"
	backPath = "/v1/dashboard/back"
)

type pointers = []map[string]any

// panels is a request for some, without a layout.
func panels(all ...map[string]any) map[string]any { return map[string]any{"panels": all} }

func panel(name string, more ...any) map[string]any {
	out := map[string]any{"panel": name}
	for i := 0; i < len(more); i += 2 {
		out[more[i].(string)] = more[i+1]
	}
	return out
}

func arrange(c testkit.Caller, body any) dashboard {
	return testkit.Want[dashboard](c, 200, "PUT", viewPath, "", body)
}

func shown(c testkit.Caller) dashboard {
	return testkit.Want[dashboard](c, 200, "GET", dashPath, "", nil)
}

func dashboardChanges(c testkit.Caller) []dashboardChange {
	type list struct{ Changes []dashboardChange }
	return testkit.Want[list](c, 200, "GET", dashPath+"/changes", "", nil).Changes
}

func viewInStatus(w *testkit.World) string {
	type status struct {
		ID string `json:"dashboard_view_id"`
	}
	return testkit.Get[status](w, "/v1/station", nil).ID
}

// BN. Pointers become panels that the station fills, and nothing uses the receiver.
func TestBN_PointersBecomePanels(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(150 * time.Second)
		if d := shown(w.Owner()); d.View != nil || d.CanGoBack || viewInStatus(w) != "" {
			t.Fatalf("a new station shows %+v", d)
		}
		calls, records := len(w.Rx.Calls()), len(w.Records())
		newest := w.Records()[0].ID
		d := arrange(w.Owner(), panels(panel("spectrum_focus", "frequency_hz", 98_500_000), panel("geo_map", "kind", "aircraft")))
		v := d.View
		if v == nil || v.ID == "" || v.By != "owner" || v.Layout != "side_by_side" || v.Speak || !d.CanGoBack || !v.SetAt.Equal(w.Now().Truncate(time.Millisecond)) {
			t.Fatalf("%+v %+v", d, v)
		}
		if p := v.Panels[0]; p.Panel != "spectrum_focus" || !p.Ready || p.Missing != "" || p.Hz != 98_500_000 || p.ObservationID != "" || !strings.Contains(p.Title, "98.5 MHz") {
			t.Errorf("the spectrum %+v", p)
		}
		// Nobody looked for aircraft. That is not the same as none.
		if p := v.Panels[1]; p.Panel != "geo_map" || p.Ready || p.Kind != "aircraft" || !strings.Contains(p.Missing, "Nobody has looked") {
			t.Errorf("the map %+v", p)
		}
		for _, words := range []string{"98.5 MHz", "map", "Nobody has looked"} {
			if !strings.Contains(v.Summary, words) {
				t.Errorf("%q does not say %q", v.Summary, words)
			}
		}
		if got := shown(w.Owner()); got.View == nil || got.View.ID != v.ID || viewInStatus(w) != v.ID {
			t.Errorf("then %+v", got)
		}
		// Everything that has a panel, each with what it takes.
		for layout, asks := range map[string]pointers{
			"single":       {panel("situation_board")},
			"stacked":      {panel("spectrum_focus", "observation_id", newest, "baseline_id", w.Records()[1].ID), panel("band_context", "frequency_hz", 98_500_000)},
			"main_left":    {panel("waterfall_slice", "from_hz", 88_000_000, "to_hz", 108_000_000, "hours", 6), panel("live_tuner", "frequency_hz", 94_900_000), panel("band_context", "observation_id", newest)},
			"columns":      {panel("geo_map"), panel("waterfall_slice", "frequency_hz", 98_500_000, "from", testkit.Stamp(w.Now().Add(-time.Hour)), "to", testkit.Stamp(w.Now())), panel("situation_board")},
			"side_by_side": {panel("spectrum_focus"), panel("band_context")},
		} {
			body := panels(asks...)
			body["layout"], body["speak_summary"] = layout, true
			got := arrange(w.Owner(), body).View
			if got.Layout != layout || !got.Speak || len(got.Panels) != len(asks) || got.Summary == "" {
				t.Errorf("%s: %+v", layout, got)
			}
			for i, p := range got.Panels {
				if p.Panel != asks[i]["panel"] || p.Title == "" || p.Ready == (p.Missing != "") {
					t.Errorf("%s: %+v", layout, p)
				}
			}
		}
		if n := len(w.Rx.Calls()); n != calls || len(w.Records()) != records {
			t.Errorf("arranging made %d receiver calls and %d records", n-calls, len(w.Records())-records)
		}
	})
}

// BN. What does not fit is refused with the reason, and what is shown stays.
func TestBN_WhatDoesNotFitChangesNothing(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(90 * time.Second)
		id := w.Records()[0].ID
		was := arrange(w.Owner(), panels(panel("situation_board"))).View.ID
		for _, c := range []struct {
			why  string
			says string
			body any
		}{
			{"no panels", "", map[string]any{}},
			{"none", "", panels()},
			{"four", "", panels(panel("geo_map"), panel("geo_map"), panel("geo_map"), panel("geo_map"))},
			{"twice the same", "twice", panels(panel("geo_map"), panel("geo_map"))},
			{"a layout for another number", "main_left", map[string]any{"layout": "main_left", "panels": pointers{panel("geo_map")}}},
			{"no such layout", "", map[string]any{"layout": "fullscreen", "panels": pointers{panel("geo_map")}}},
			{"the stop button", "", panels(panel("emergency_stop"))},
			{"a text", "", panels(panel("situation_board", "text", "All is well."))},
			{"a value", "", panels(panel("spectrum_focus", "frequency_hz", 98_500_000, "level_db", -20))},
			{"code", "", `{"panels":[{"panel":"geo_map"}],"html":"<b>x</b>"}`},
			{"a pointer it does not take", "frequency_hz", panels(panel("situation_board", "frequency_hz", 98_500_000))},
			{"a kind for a spectrum", "kind", panels(panel("spectrum_focus", "kind", "ships"))},
			{"half a band", "to_hz", panels(panel("spectrum_focus", "from_hz", 88_000_000))},
			{"a band backwards", "from_hz", panels(panel("waterfall_slice", "from_hz", 108_000_000, "to_hz", 88_000_000))},
			{"a mark outside of the band", "frequency_hz", panels(panel("spectrum_focus", "frequency_hz", 433_000_000, "from_hz", 88_000_000, "to_hz", 108_000_000))},
			{"half a time", "to", panels(panel("waterfall_slice", "frequency_hz", 98_500_000, "from", testkit.Stamp(w.Now())))},
			{"two times", "hours", panels(panel("waterfall_slice", "hours", 3, "from", testkit.Stamp(w.Now().Add(-time.Hour)), "to", testkit.Stamp(w.Now())))},
			{"a month", "7 days", panels(panel("waterfall_slice", "from", testkit.Stamp(w.Now().Add(-720*time.Hour)), "to", testkit.Stamp(w.Now())))},
			{"a tuner for nothing", "frequency_hz", panels(panel("live_tuner"))},
			{"a tuner for aircraft", "cannot be played", panels(panel("live_tuner", "frequency_hz", 121_500_000))},
			{"a map of sensors", "kind", panels(panel("geo_map", "kind", "devices"))},
			{"a record that is not about it", "does not cover", panels(panel("spectrum_focus", "observation_id", id, "frequency_hz", 433_920_000))},
			{"a map of a scan", "", panels(panel("geo_map", "observation_id", id))},
		} {
			code, raw := w.Owner().Call("PUT", viewPath, "", c.body)
			if code != http.StatusBadRequest || !strings.Contains(string(raw), `"invalid_parameter"`) || !strings.Contains(string(raw), c.says) {
				t.Errorf("%s: got %d %s", c.why, code, raw)
			}
		}
		w.Owner().Refused(404, "not_found", "PUT", viewPath, "", panels(panel("spectrum_focus", "observation_id", "obs_unknown")))
		w.Owner().Refused(404, "not_found", "PUT", viewPath, "", panels(panel("spectrum_focus", "observation_id", id, "baseline_id", "obs_unknown")))
		if got := shown(w.Owner()).View; got == nil || got.ID != was || len(dashboardChanges(w.Owner())) != 1 {
			t.Errorf("afterwards %+v", got)
		}
	})
}

// BN. Every step can be undone, and the journal says who did what, apart from the evidence.
func TestBN_BackResetAndHistory(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		w.Sleep(90 * time.Second)
		o := w.Owner()
		o.Refused(409, "invalid_state", "POST", backPath, "", nil)
		testkit.Want[dashboard](o, 200, "DELETE", viewPath, "", nil)
		if n := len(dashboardChanges(o)); n != 0 {
			t.Errorf("a reset of the usual page is in the list: %d", n)
		}
		first := arrange(o, panels(panel("situation_board"))).View
		w.Sleep(time.Second)
		if again := arrange(o, panels(panel("situation_board"))); again.View.ID != first.ID || !again.View.SetAt.Equal(first.SetAt) {
			t.Errorf("the same view again: %+v", again.View)
		}
		second := arrange(o, panels(panel("geo_map"), panel("band_context", "frequency_hz", 98_500_000))).View
		third := arrange(o, panels(panel("spectrum_focus"))).View
		if second.ID == first.ID || third.ID == second.ID {
			t.Fatal("different views have the same ID")
		}
		back := func() dashboard { return testkit.Want[dashboard](o, 200, "POST", backPath, "", nil) }
		if d := back(); d.View == nil || d.View.ID != second.ID || !d.CanGoBack || len(d.View.Panels) != 2 {
			t.Errorf("one step back: %+v", d.View)
		}
		// A restart, also one without warning, keeps what is shown and the way back.
		w.PowerLoss()
		w.Start()
		o = w.Owner()
		if d := shown(o); d.View == nil || d.View.ID != second.ID || viewInStatus(w) != second.ID {
			t.Errorf("after a power cut: %+v", d.View)
		}
		if d := back(); d.View == nil || d.View.ID != first.ID {
			t.Errorf("two steps back: %+v", d.View)
		}
		if d := back(); d.View != nil || d.CanGoBack || viewInStatus(w) != "" {
			t.Errorf("before the first view comes the usual page: %+v", d.View)
		}
		o.Refused(409, "invalid_state", "POST", backPath, "", nil)
		arrange(o, panels(panel("geo_map")))
		arrange(o, panels(panel("situation_board")))
		for range 2 {
			if d := testkit.Want[dashboard](o, 200, "DELETE", viewPath, "", nil); d.View != nil || d.CanGoBack {
				t.Errorf("a reset leaves %+v", d.View)
			}
		}
		var did []string
		all := dashboardChanges(o)
		for _, c := range all {
			did = append(did, c.Action)
			if (c.Request != nil) != (c.Action == "set") || c.By != "owner" || c.ClientID != "owner" {
				t.Errorf("change %+v", c)
			}
		}
		if got := strings.Join(did, " "); got != "reset set set back back back set set set" {
			t.Errorf("changes, newest first: %s", got)
		}
		if c := all[7]; c.ViewID != second.ID || c.Request.Panels[1]["frequency_hz"] != 98_500_000.0 || len(c.Request.Panels[1]) != 2 {
			t.Errorf("the second view was asked for with %+v", c.Request)
		}
		if e := w.Events("dashboard.changed"); len(e) != 9 || e[0].ClientID != "owner" || !strings.Contains(string(e[0].Data), first.ID) || !strings.Contains(string(e[0].Data), "situation_board") || strings.Contains(string(e[8].Data), "view_id") {
			t.Errorf("events %+v", e)
		}
	})
}

// BN. Old changes go with the events of their time. What is shown stays, and the way back ends at
// the usual page.
func TestBN_TheHistoryGoesWithTheEvents(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Cfg.Retention.Events = 24 * time.Hour
		w.Start()
		defer func() { w.Stop() }()
		arrange(w.Owner(), panels(panel("geo_map")))
		v := arrange(w.Owner(), panels(panel("situation_board"))).View
		w.Sleep(50 * time.Hour)
		if got := dashboardChanges(w.Owner()); len(got) != 1 || got[0].ViewID != v.ID {
			t.Errorf("changes %+v", got)
		}
		w.Stop()
		w.Start()
		if got := shown(w.Owner()); got.View == nil || got.View.ID != v.ID || got.View.Layout != "single" {
			t.Errorf("shown %+v", got.View)
		}
		if d := testkit.Want[dashboard](w.Owner(), 200, "POST", backPath, "", nil); d.View != nil {
			t.Errorf("one step back %+v", d.View)
		}
	})
}
