package scenario

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/library"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type method struct {
	ID       string `json:"id"`
	MethodID string `json:"method_id"`
	Title    string
	Source   string
	Recipes  []struct {
		ProfileID string `json:"profile_id"`
		Available bool
		Usable    bool
		Seconds   int
		Gains     *struct {
			LNA int `json:"lna_gain_db"`
		}
	}
	Steps []struct {
		Do, Tool     string
		Arguments    args
		FillIn       map[string]string `json:"fill_in"`
		UsesReceiver bool              `json:"uses_receiver"`
		Usable       *bool
	}
	Results []struct{ See, Means, Then string }
	Tried   struct {
		WithRadio string `json:"with_radio"`
	}
}

type mcpLibrary struct {
	Methods []method
	Method  *method
	Next    []testkit.NextAction `json:"next_actions"`
}

func methodsFor(w *testkit.World, q string) []string {
	w.T.Helper()
	query := url.Values{}
	if q != "" {
		query.Set("q", q)
	}
	ids := []string{}
	for _, m := range testkit.Get[struct{ Methods []method }](w, "/v1/library", query).Methods {
		ids = append(ids, m.ID)
	}
	return ids
}

// Z. Someone names a task or a frequency, and gets the method for it first.
func TestZ_ATaskLeadsToItsMethod(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		all := methodsFor(w, "")
		if len(all) < 12 {
			t.Fatalf("only %v", all)
		}
		for q, want := range map[string]string{
			"which planes are flying near me?": "read-aircraft", "1090": "read-aircraft", "162 MHz": "read-ships",
			"ships": "read-ships", "are there any boats": "read-ships", "temperature sensors at home": "read-sensors", "433.92 MHz": "read-sensors",
			"why did 98.5 MHz become weaker": "explain-a-drop", "signal dropped": "explain-a-drop", "what changed today": "find-what-changed",
			"what is on the air here": "survey-the-air", "1450 MHz": "look-at-a-frequency", "is the antenna working": "check-reception",
		} {
			if got := methodsFor(w, q); len(got) == 0 || got[0] != want {
				t.Errorf("%q gives %v, want %s first", q, got, want)
			}
		}
		if got := methodsFor(w, "xyzzy"); len(got) != 0 {
			t.Errorf("nothing fits, but %v", got)
		}
		testkit.GetStatus[testkit.Problem](w, 400, "/v1/library", url.Values{"q": {""}})
		testkit.GetStatus[testkit.Problem](w, 404, "/v1/library/no-such-method", nil)
		if len(w.Rx.Calls()) != 0 {
			t.Error("reading the library used the receiver")
		}
	})
}

// What a method scans with is what the station has now, and not a copy that can grow old.
func TestZ_AMethodShowsTheStationsOwnRecipes(t *testing.T) {
	quietWith(t, func(w *testkit.World) { w.Rx.Reads = true }, func(t *testing.T, w *testkit.World) {
		m := testkit.Get[method](w, "/v1/library/read-ships", nil)
		if len(m.Recipes) != 1 || m.Recipes[0].ProfileID != "find-ship-messages" || !m.Recipes[0].Available || m.Recipes[0].Seconds != 120 || m.Recipes[0].Gains == nil {
			t.Errorf("%+v", m.Recipes)
		}
		if m.Tried.WithRadio == "yes" {
			t.Error("no ship was ever read with a radio")
		}
	})
}

// Every step of every method works as it is written, with only the named values filled in.
// A method that a small model reads has to be short, too.
func TestZ_AnAgentFollowsEveryMethod(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Policy.AllowManualOverrides, w.Rx.Reads, w.Rx.Shows, w.Rx.Space = true, true, true, true
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"), testkit.Watch("watch"))
		w.Start()
		defer w.Stop()
		w.Sleep(20 * time.Minute)
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit", "cancel", "manage", "override_rf_params"}, []string{"finder", "fm_baseline", "listen", "watch"}).Secret)
		list := testkit.Use[mcpLibrary](agent, "aetherrf_read_library", args{})
		if len(list.Methods) < 12 || list.Method != nil {
			t.Fatalf("%+v", list)
		}
		for _, short := range list.Methods {
			raw := testkit.Use[json.RawMessage](agent, "aetherrf_read_library", args{"method_id": short.MethodID})
			if len(raw) > 7500 {
				t.Errorf("%s has %d characters, which is too long for a small model", short.MethodID, len(raw))
			}
			var one mcpLibrary
			if err := json.Unmarshal(raw, &one); err != nil {
				t.Fatal(err)
			}
			values := args{
				"observation_id": w.Records()[0].ID, "frequency_hz": 98_500_000, "entry_id": "two-way-uhf",
				"profile_id": "fm_baseline", "from": testkit.Stamp(w.Now().Add(-15 * time.Minute)), "to": testkit.Stamp(w.Now()),
				"tune": args{"frequency_hz": 98_500_000, "seconds": 5}, "range": args{"from_hz": 94_000_000, "to_hz": 104_000_000}, "signal_from_hz": 98_000_000, "signal_to_hz": 99_000_000,
				"from_hz": 98_000_000, "to_hz": 99_000_000, "duty_id": "often", "query": "radio",
				"gain_overrides": args{"lna_gain_db": 24, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false},
			}
			broadcast := "listen"
			if short.MethodID == "watch-television" {
				broadcast, values["tune"] = "watch", args{"frequency_hz": 539_000_000, "seconds": 5}
			}
			for i, s := range one.Method.Steps {
				if s.Tool == "" {
					continue
				}
				if s.Usable == nil || !*s.Usable {
					t.Errorf("%s, step %d: this login may do it", short.MethodID, i+1)
				}
				given := args{}
				for k, v := range s.Arguments {
					given[k] = v
				}
				for k := range s.FillIn {
					if values[k] == nil {
						t.Fatalf("%s, step %d wants %s, which this test does not know", short.MethodID, i+1, k)
					}
					given[k] = values[k]
				}
				if given["tune"] != nil {
					given["profile_id"] = broadcast
				}
				switch s.Tool {
				case "aetherrf_submit_scan":
					j := testkit.Use[mcpSubmitted](agent, s.Tool, given).Job
					w.Sleep(6 * time.Minute)
					if short.MethodID == "receive-space-pictures" {
						w.Sleep(5 * time.Minute) // A whole pass.
					}
					done := testkit.Use[mcpJobs](agent, "aetherrf_read_jobs", args{"job_id": j.ID}).Jobs[0]
					if done.State != "succeeded" {
						t.Fatalf("%s, step %d: %+v", short.MethodID, i+1, done)
					}
					values["job_id"], values["observation_id"], values["parent_job_id"] = j.ID, done.ObservationID, j.ID
				default:
					testkit.Use[any](agent, s.Tool, given)
				}
				w.Sleep(5 * time.Second) // The limit on calls is not what this is about.
			}
		}
	})
}

// Whoever may only read sees which steps to propose, and is never told to do them.
func TestZ_AReaderSeesWhatItMayNotDo(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		reader := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		found := testkit.Use[mcpLibrary](reader, "aetherrf_read_library", args{"query": "ships"})
		if len(found.Methods) == 0 || found.Methods[0].MethodID != "read-ships" || found.Next[0].Arguments["method_id"] != "read-ships" {
			t.Fatalf("%+v", found)
		}
		m := testkit.Use[mcpLibrary](reader, "aetherrf_read_library", args{"method_id": "read-ships"}).Method
		scans := 0
		for _, s := range m.Steps {
			if s.UsesReceiver {
				scans++
			}
			if (s.Tool == "") != (s.Usable == nil) || s.Usable != nil && s.UsesReceiver == *s.Usable {
				t.Errorf("%+v", s)
			}
		}
		if scans == 0 || m.Recipes[0].Usable {
			t.Errorf("%+v", m)
		}
		reader.UseRefused("not_found", "aetherrf_read_library", args{"method_id": "no-such-method"})
		reader.UseRefused("invalid_parameter", "aetherrf_read_library", args{"method_id": "read-ships", "query": "ships"})
		if e := testkit.Use[struct {
			Next []testkit.NextAction `json:"next_actions"`
		}](reader, "aetherrf_find_signals", args{"entry_id": "ship-positions"}); !suggests(e.Next, "aetherrf_read_library") {
			t.Errorf("the finder does not lead to the method: %+v", e.Next)
		}
		if len(w.Rx.Calls()) != 0 {
			t.Error("reading used the receiver")
		}
	})
}

// Two readings of a method are two intentions, so the second scan is a new one.
func TestZ_EachReadingHasKeysOfItsOwn(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		seen := map[any]bool{}
		for range 2 {
			for _, s := range testkit.Use[mcpLibrary](agent, "aetherrf_read_library", args{"method_id": "read-aircraft"}).Method.Steps {
				if s.Tool != "aetherrf_submit_scan" {
					continue
				}
				if key := s.Arguments["idempotency_key"]; key == nil || seen[key] {
					t.Errorf("key %v", key)
				} else {
					seen[key] = true
				}
			}
		}
		if len(seen) != 2 {
			t.Errorf("%d scans", len(seen))
		}
	})
}

// An owner adds what they know about their place, and can replace what is built in.
func TestZ_TheOwnerAddsMethods(t *testing.T) {
	testkit.Validator(t)
	own := func(id, title string) library.Method {
		return library.Method{
			ID: id, Title: title, UseWhen: "Someone asks about the gate.", Words: "gate driveway", Needs: "Nothing.", Time: "Once.", Complete: "One scan is enough.",
			Recipes: []string{"fm_baseline"}, CannotTell: "Who opened it.",
			Steps:   []library.Step{{Do: "Scan.", Tool: "aetherrf_submit_scan", Arguments: map[string]any{"profile_id": "fm_baseline"}}},
			Results: []library.Result{{See: "A signal", Means: "It is on.", Then: "Say so."}},
		}
	}
	quietWith(t, func(w *testkit.World) {
		w.Cfg.Library = []library.Method{own("our-gate", "Our gate"), own("read-ships", "Ships in our harbor")}
	}, func(t *testing.T, w *testkit.World) {
		if got := methodsFor(w, "is the gate open"); len(got) == 0 || !slices.Contains(got, "our-gate") {
			t.Errorf("%v", got)
		}
		gate, ships := testkit.Get[method](w, "/v1/library/our-gate", nil), testkit.Get[method](w, "/v1/library/read-ships", nil)
		if gate.Source != "config" || gate.Tried.WithRadio != "no" || ships.Title != "Ships in our harbor" || ships.Source != "config" {
			t.Errorf("%+v %+v", gate, ships)
		}
		if n := strings.Count(fmt.Sprint(methodsFor(w, "")), "read-ships"); n != 1 {
			t.Errorf("read-ships is there %d times", n)
		}
	})
}
