package scenario

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type visual struct {
	Visual, Title, Signal, Nature string
	Shows, Read, Use, Missing     string
	Ready, Simulated              bool
	ObservationID                 string `json:"observation_id"`
	ProfileID                     string `json:"profile_id"`
	Hz                            int64  `json:"frequency_hz"`
	Kind, Page                    string
	Hours                         int
	Newest                        *time.Time `json:"newest_at"`
}

func visuals(w *testkit.World, q url.Values) []visual {
	w.T.Helper()
	return testkit.Get[struct{ Visuals []visual }](w, "/v1/visuals", q).Visuals
}

func namesOf(all []visual) string {
	var out []string
	for _, v := range all {
		out = append(out, v.Visual)
	}
	return strings.Join(out, " ")
}

func tuned(hz int64) url.Values { return url.Values{"frequency_hz": {fmt.Sprint(hz)}} }

func only(q url.Values, name string) url.Values { q.Set("visual", name); return q }

// AH. A place gets a map, a broadcast its spectrum and sound, and bursts their on and off.
func TestAH_TheVisualFitsTheSignal(t *testing.T) {
	reading(t, func(w *testkit.World) {
		for hz, want := range map[int64][2]string{
			98_500_000:    {"analog", "spectrum sound waterfall level activity"},
			162_550_000:   {"analog", "spectrum sound waterfall level activity"},
			1_090_000_000: {"digital", "map messages activity spectrum waterfall level"},
			161_975_000:   {"digital", "map messages activity spectrum waterfall level"},
			433_920_000:   {"digital", "messages activity waterfall spectrum level"},
			// Only levels are known of these, whatever they are.
			978_000_000:   {"digital", "activity waterfall spectrum level"},
			2_440_000_000: {"digital", "waterfall activity spectrum level"},
			462_600_000:   {"mixed", "activity waterfall spectrum level"},
			600_000_000:   {"digital", "spectrum level waterfall activity"},
		} {
			got := visuals(w, tuned(hz))
			if namesOf(got) != want[1] || got[0].Nature != want[0] {
				t.Errorf("%d Hz: %s, %s", hz, namesOf(got), got[0].Nature)
			}
			for _, v := range got {
				// Nobody has looked yet, and that is not the same as nothing there.
				if v.Ready || v.Missing == "" || v.Newest != nil || v.Read == "" || v.Use == "" || v.Hz != hz && v.Visual != "map" {
					t.Errorf("%d Hz: %+v", hz, v)
				}
			}
		}
		for _, k := range bands.Kinds {
			if i := slices.IndexFunc(bands.Plan, func(b bands.Band) bool { return b.Type == k.Type }); i >= 0 && len(visuals(w, tuned(bands.Plan[i].FromHz))) < 4 {
				t.Errorf("%s has too few visuals", k.Type)
			}
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

// AH. One that does not fit is refused, with the reason and what fits.
func TestAH_WhatDoesNotFitSaysSo(t *testing.T) {
	reading(t, func(w *testkit.World) {
		record := readPlanes(w, "planes-01")
		refused := func(q url.Values, words ...string) {
			t.Helper()
			p := testkit.GetStatus[testkit.Problem](w, http.StatusBadRequest, "/v1/visuals", q)
			for _, word := range words {
				if p.Code != "invalid_parameter" || !strings.Contains(p.Detail, word) {
					t.Errorf("%v: %+v does not say %q", q, p, word)
				}
			}
		}
		refused(only(tuned(98_500_000), "map"), "where", "spectrum")
		refused(only(tuned(98_500_000), "messages"), "spectrum")
		refused(only(tuned(1_090_000_000), "sound"), "map")
		refused(url.Values{"visual": {"sound"}, "observation_id": {record}}, "map")
		refused(url.Values{"visual": {"map"}, "kind": {"devices"}}, "aircraft")
		refused(url.Values{"visual": {"spectrogram"}})
		refused(url.Values{"hours": {"1000"}})
		refused(url.Values{"visual": {"spectrum"}, "observation_id": {record}, "frequency_hz": {"98500000"}}, "1090")
		testkit.GetStatus[testkit.Problem](w, http.StatusNotFound, "/v1/visuals", url.Values{"observation_id": {"obs_none"}})
	})
}

// AH. What is shown leads to the records behind it.
func TestAH_AVisualNamesItsRecord(t *testing.T) {
	reading(t, func(w *testkit.World) {
		if got := visuals(w, nil); len(got) != 0 {
			t.Errorf("an empty station shows %+v", got)
		}
		first := visuals(w, url.Values{"visual": {"map"}})[0]
		if first.Ready || first.Kind != "" || !strings.Contains(first.Missing, "Nobody has looked") {
			t.Errorf("%+v", first)
		}
		air := readPlanes(w, "planes-01")
		sea := w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		ships := w.Owner().Job(sea.ID).ObservationID

		all := visuals(w, url.Values{"visual": {"map"}, "hours": {"1"}})[0]
		if !all.Ready || all.Kind != "" || all.Hours != 1 || all.ObservationID != "" || all.Page != "#/look?hours=1&visual=map" || all.Newest == nil {
			t.Errorf("all of them: %+v", all)
		}
		of := visuals(w, url.Values{"observation_id": {air}})
		if namesOf(of) != "map messages activity spectrum waterfall level" || of[0].ObservationID != air || of[0].Kind != "aircraft" || !of[0].Ready || of[0].Page != "#/look?observation_id="+air+"&visual=map" {
			t.Errorf("the record: %+v", of)
		}
		// The newest record that heard some, also by frequency and by kind.
		for _, q := range []url.Values{only(tuned(161_975_000), "messages"), {"visual": {"messages"}, "kind": {"ships"}}, {"visual": {"messages"}}} {
			if v := visuals(w, q)[0]; v.ObservationID != ships || v.Kind != "ships" || !v.Ready {
				t.Errorf("%v: %+v", q, v)
			}
		}
		if n := len(w.Rx.Calls()); n != 2 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

func TestAH_ABroadcast(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
		w.Start()
		defer w.Stop()
		w.Sleep(150 * time.Second)
		newest := w.Records()[0].ID
		got := visuals(w, tuned(98_500_000))
		if v := got[0]; v.Visual != "spectrum" || !v.Ready || v.ObservationID != newest || v.ProfileID != "fm_baseline" || v.Newest == nil {
			t.Errorf("%+v", v)
		}
		if v := got[1]; v.Visual != "sound" || v.Ready || !strings.Contains(v.Missing, "98.5 MHz") {
			t.Errorf("nobody recorded it: %+v", v)
		}
		j := w.Owner().Submit("listen-01", tune(98_500_000, 10))
		w.Sleep(30 * time.Second)
		if v := visuals(w, only(tuned(98_500_000), "sound"))[0]; !v.Ready || v.ObservationID != w.Owner().Job(j.ID).ObservationID {
			t.Errorf("%+v", v)
		}
		// The one next to it was not recorded.
		if v := visuals(w, only(tuned(101_100_000), "sound"))[0]; v.Ready {
			t.Errorf("%+v", v)
		}
		// Without a frequency, the strongest signal of the record is followed.
		if v := visuals(w, url.Values{"visual": {"level"}, "observation_id": {newest}})[0]; v.Hz < 88_000_000 || v.Hz > 108_000_000 || !v.Ready || v.Hours != 24 {
			t.Errorf("%+v", v)
		}
	})
}

// AH. No code of a remote, and made-up data says so.
func TestAH_RemotesAndSimulation(t *testing.T) {
	reading(t, func(w *testkit.World) {
		j := w.Owner().Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		id := w.Owner().Job(j.ID).ObservationID
		_, raw := w.Owner().Call("GET", "/v1/visuals?observation_id="+id, "", nil)
		noCodes(t, "the visuals", string(raw))
		if got := visuals(w, url.Values{"observation_id": {id}}); got[0].Visual != "messages" || !got[0].Ready || got[0].Simulated {
			t.Errorf("%+v", got)
		}
	})
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Rx.AsMode = evidence.ModeSimulation, evidence.ModeSimulation
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		if got := visuals(w, nil); len(got) == 0 || !got[0].Simulated {
			t.Errorf("%+v", got)
		}
	})
}

type shownVisual struct {
	Visual, Title, Missing, Kind, Page, Link string

	Ready         bool
	ObservationID string               `json:"observation_id"`
	AlsoFits      []string             `json:"also_fits"`
	Next          []testkit.NextAction `json:"next_actions"`
}

const showTool = "aetherrf_show_visual"

// AH. A connected agent gets the same, with a link for its person.
func TestAH_AnAgentShowsOne(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		w.Rx.Reads = true
		record := readPlanes(w, "planes-01")
		calls := len(w.Rx.Calls())
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		v := testkit.Use[shownVisual](agent, showTool, args{"frequency_hz": 1_090_000_000})
		if v.Visual != "map" || !v.Ready || v.Kind != "aircraft" || !strings.HasPrefix(v.Page, "#/look?") || v.Link != "http://localhost/"+v.Page || !slices.Contains(v.AlsoFits, "messages") {
			t.Errorf("%+v", v)
		}
		if v = testkit.Use[shownVisual](agent, showTool, args{"observation_id": record, "visual": "messages"}); v.ObservationID != record {
			t.Errorf("%+v", v)
		}
		if e := agent.UseRefused("invalid_parameter", showTool, args{"visual": "map", "frequency_hz": 98_500_000}); e.Error.Retry != "fix_arguments" || !strings.Contains(e.Error.Detail, "spectrum") {
			t.Errorf("%+v", e.Error)
		}
		// Nothing to see is an answer, with a way to get some.
		if v = testkit.Use[shownVisual](agent, showTool, args{"visual": "map", "kind": "ships"}); v.Ready || v.Missing == "" || !suggests(v.Next, "aetherrf_read_library") {
			t.Errorf("%+v", v)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("showing used the receiver")
		}
	})
}

// AH. The local agent chooses one, and it is no source of the answer.
func TestAH_TheLocalAgentShowsOne(t *testing.T) {
	s := says(
		uses(showTool, `{"visual":"map","frequency_hz":98500000}`),
		uses(showTool, `{"frequency_hz":98500000}`),
		testkit.ModelSay{Text: "It is a steady station [1]."},
	)
	discussing(t, s, func(w *testkit.World) {
		calls := len(w.Rx.Calls())
		d := testkit.Want[struct {
			State string
			Turns []struct{ Show *visual }

			Sources []struct {
				Tool  string
				Shows *struct {
					Visual        string
					ObservationID string `json:"observation_id"`
					Hz            int64  `json:"frequency_hz"`
				}
			}
		}](w.Owner(), 200, "GET", discussPath+"/"+ask(w, w.Owner(), discussPath, question("How does it look?", map[string]any{"frequency_hz": 98_500_000})).ID, "", nil)
		if d.State != "answered" || d.Turns[0].Show == nil || d.Turns[0].Show.Visual != "spectrum" || d.Turns[0].Show.ObservationID == "" || d.Turns[0].Show.Hz != 98_500_000 {
			t.Fatalf("%+v", d)
		}
		// What leads somewhere says where, and the visual itself is no source.
		if len(d.Sources) != 1 || d.Sources[0].Shows == nil || d.Sources[0].Shows.Hz != 98_500_000 {
			t.Errorf("%+v", d.Sources)
		}
		if got := told(s.asks()[1]); !strings.Contains(got, "spectrum") {
			t.Errorf("the model is not told what fits: %s", got)
		}
		if got := told(s.asks()[2]); !strings.Contains(got, "The person sees a visual") || strings.Contains(got, "#/look") {
			t.Errorf("the model is told %s", got)
		}
		if n := len(w.Rx.Calls()) - calls; n > 1 {
			t.Errorf("%d receiver calls", n)
		}
	})
}

// AH. A model that only describes what someone asked to see does not leave them without it.
func TestAH_TheStationShowsWhatTheModelForgot(t *testing.T) {
	const words = "It is a steady station."
	discussing(t, says(testkit.ModelSay{Text: words}, testkit.ModelSay{Text: words}, testkit.ModelSay{Text: words}, testkit.ModelSay{Text: words}), func(w *testkit.World) {
		look := func(text string) *visual {
			d := testkit.Want[struct {
				State string
				Turns []struct{ Show *visual }
			}](w.Owner(), 200, "GET", discussPath+"/"+ask(w, w.Owner(), discussPath, question(text, nil)).ID, "", nil)
			if d.State != "answered" {
				t.Fatalf("%q: %+v", text, d)
			}
			return d.Turns[0].Show
		}
		if v := look("Show me the signal at 98.5 MHz, please"); v == nil || v.Hz != 98_500_000 || v.ObservationID == "" {
			t.Errorf("shown: %+v", v)
		}
		if v := look("How strong is 98.5 MHz?"); v != nil {
			t.Errorf("nobody asked to see something, and %+v is shown", v)
		}
	})
}

// AH. An answer without a visual has none, and what its sources are about can be shown.
func TestAH_SourcesLeadToVisuals(t *testing.T) {
	s := says(
		uses("aetherrf_read_history", `{"frequency_hz":98500000}`),
		uses("aetherrf_read_processing", `{"id":"changes"}`),
		testkit.ModelSay{Text: "It was steady [2]."},
	)
	discussing(t, s, func(w *testkit.World) {
		record := w.Records()[0].ID
		id := ask(w, w.Owner(), discussPath, question("Is it steady?", map[string]any{"observation_id": record})).ID
		d := testkit.Want[struct {
			Turns   []struct{ Show *visual }
			Sources []struct{ Shows map[string]any }
		}](w.Owner(), 200, "GET", discussPath+"/"+id, "", nil)
		if d.Turns[0].Show != nil || len(d.Sources) != 3 {
			t.Fatalf("%+v", d)
		}
		if d.Sources[0].Shows["observation_id"] != record || d.Sources[1].Shows["visual"] != "level" || d.Sources[1].Shows["frequency_hz"] != 98.5e6 || d.Sources[2].Shows != nil {
			t.Errorf("%+v", d.Sources)
		}
	})
}
