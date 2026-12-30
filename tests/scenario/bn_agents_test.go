package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const arrangeTool = "aetherrf_set_dashboard_view"

type arranged struct {
	View *struct {
		ID, Layout, Summary string
		Panels              []shownPanel
	}
	CanGoBack bool `json:"can_go_back"`
	Link      string
	Next      []testkit.NextAction `json:"next_actions"`
}

// BN. An agent arranges the page through its tool, and only who may see its work learns that it did.
func TestBN_AnAgentArrangesOverMCP(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		broker := w.As(w.Enroll("soma", "broker", []string{"observe", "arrange"}, []string{"fm_baseline"}).Secret)
		grant := broker.Mint("mint-run-1", testkit.ForRun("run-1", "observe", "arrange"))
		agent := w.Agent(grant.Token)
		if !slices.Contains(agent.Listed(), arrangeTool) {
			t.Fatalf("it has %v", agent.Listed())
		}
		got := testkit.Use[arranged](agent, arrangeTool, args{"panels": pointers{panel("spectrum_focus", "frequency_hz", 98_500_000), panel("geo_map")}, "speak_summary": true})
		if got.View == nil || got.View.Layout != "side_by_side" || !got.CanGoBack || !strings.HasPrefix(got.Link, "http://localhost/#/") {
			t.Fatalf("%+v", got)
		}
		if p := got.View.Panels[0]; p.Ready || !strings.Contains(p.Missing, "Nobody has looked") {
			t.Errorf("an empty station shows %+v", p)
		}
		v := shown(w.Owner()).View
		if v.ID != got.View.ID || v.By != "agent" || !v.Speak || v.ClientID != grant.ClientID || v.GrantID != grant.ID || v.AgentID != "agent-run-1" || v.RunID != "run-1" {
			t.Errorf("the owner sees %+v", v)
		}
		if v.Summary != got.View.Summary {
			t.Errorf("two summaries: %q and %q", v.Summary, got.View.Summary)
		}
		stranger := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		if v := shown(stranger).View; v == nil || v.By != "agent" || v.Attribution != (testkit.Attribution{}) {
			t.Errorf("a stranger sees %+v", v)
		}
		if c := dashboardChanges(stranger); len(c) != 1 || c[0].Attribution != (testkit.Attribution{}) || c[0].Request == nil {
			t.Errorf("a stranger sees %+v", c)
		}
		stranger.Refused(403, "forbidden", "DELETE", viewPath, "", nil)
		w.Agent(broker.Mint("mint-run-2", testkit.ForRun("run-2", "observe")).Token).UseRefused("forbidden", arrangeTool, args{"action": "reset"})
		if why := agent.UseRefused("invalid_parameter", arrangeTool, args{"action": "set"}).Error; !strings.Contains(why.Detail, "panels") {
			t.Errorf("without panels: %+v", why)
		}
		if why := agent.UseRefused("invalid_parameter", arrangeTool, args{"panels": pointers{panel("live_tuner", "frequency_hz", 1_090_000_000)}}).Error; !strings.Contains(why.Detail, "cannot be played") {
			t.Errorf("a tuner for aircraft: %+v", why)
		}
		if got := testkit.Use[arranged](agent, arrangeTool, args{"action": "previous"}); got.View != nil || got.CanGoBack {
			t.Errorf("one step back: %+v", got)
		}
		testkit.Use[arranged](agent, arrangeTool, args{"panels": pointers{panel("situation_board")}})
		if got := testkit.Use[arranged](agent, arrangeTool, args{"action": "reset"}); got.View != nil {
			t.Errorf("a reset: %+v", got)
		}
		if len(w.Rx.Calls()) != 0 {
			t.Error("the receiver was used")
		}
	})
}

// BN. No permission level has the right, so an owner has to name it.
func TestBN_NoLevelMayArrange(t *testing.T) {
	quiet(t, func(_ *testing.T, w *testkit.World) {
		c := testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "", map[string]any{"name": "full", "kind": "standalone", "level": "full"})
		w.As(c.Secret).Refused(403, "forbidden", "PUT", viewPath, "", panels(panel("geo_map")))
	})
}

// BN. Simple words arrange the page before a model says anything, so they work with any model.
func TestBN_WordsWork(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Hm."})
	onPage(t, s, func(w *testkit.World) {
		calls := len(w.Rx.Calls())
		ask := func(text string) string {
			t.Helper()
			d := askPage(w, w.Owner(), discussPath, say(text, false))
			if got := told(s.asks()[len(s.asks())-1]); !strings.Contains(got, "The dashboard") {
				t.Errorf("%s: the model is not told what happened:\n%s", text, got)
			}
			return d.ID
		}
		id := ask("Show me the situation board")
		v := shown(w.Owner()).View
		if v == nil || v.Panels[0].Panel != "situation_board" || v.By != "local_agent" || v.AgentID != "local-agent" || v.RunID != id || v.ClientID != "owner" {
			t.Fatalf("%+v", v)
		}
		arrange(w.Owner(), panels(panel("geo_map")))
		ask("go back to the previous view please")
		if got := shown(w.Owner()).View; got == nil || got.ID != v.ID {
			t.Errorf("previous: %+v", got)
		}
		for _, text := range []string{"reset the view", "Reset view.", "please reset the dashboard", "bring the usual page back"} {
			arrange(w.Owner(), panels(panel("situation_board")))
			ask(text)
			if got := shown(w.Owner()).View; got != nil {
				t.Errorf("%s: %+v", text, got)
			}
		}
		// Questions about it, and programs that did not ask for actions, change nothing.
		arrange(w.Owner(), panels(panel("situation_board")))
		for _, body := range []any{say("What does reset the view do?", true), say("don't reset the view", true), looking("reset the view", false)} {
			askPage(w, w.Owner(), discussPath, body)
		}
		if got := shown(w.Owner()).View; got == nil {
			t.Error("a question reset the page")
		}
		if n := len(w.Rx.Calls()) - calls; n > int(time.Hour/time.Minute) || slices.ContainsFunc(w.Rx.Calls()[calls:], func(c testkit.Call) bool { return c.ProfileID != "fm_baseline" }) {
			t.Errorf("something other than the duty used the receiver: %d calls", n)
		}
	})
}

// BN. The model arranges what the words ask for, with the right of the person and no other.
func TestBN_TheLocalAgentArranges(t *testing.T) {
	const text = "Put the planes next to the FM band"
	s := says(uses(arrangeTool, `{"panels":[{"panel":"geo_map","kind":"aircraft"},{"panel":"spectrum_focus","frequency_hz":98500000}]}`), testkit.ModelSay{Text: "Done."})
	onPage(t, s, func(w *testkit.World) {
		askPage(w, w.Owner(), discussPath, say(text, true))
		v := shown(w.Owner()).View
		if v == nil || v.By != "local_agent" || len(v.Panels) != 2 || v.Panels[1].Hz != 98_500_000 {
			t.Fatalf("%+v", v)
		}
		if got := told(s.asks()[1]); !strings.Contains(got, v.Panels[0].Missing) {
			t.Errorf("the model does not learn that the map is empty:\n%s", got)
		}
	})
	// A panel that cannot fit: it hears why, and nothing changes.
	s = says(uses(arrangeTool, `{"panels":[{"panel":"live_tuner","frequency_hz":121500000}]}`), testkit.ModelSay{Text: "That is not possible."})
	onPage(t, s, func(w *testkit.World) {
		askPage(w, w.Owner(), discussPath, say("put a player for the tower there", true))
		if got := told(s.asks()[1]); shown(w.Owner()).View != nil || !strings.Contains(got, "cannot be played") {
			t.Errorf("%s", got)
		}
	})
	// Without the scope the model has no such tool, and the words lead to the reason.
	s = says(testkit.ModelSay{Text: "That is not possible."})
	onPage(t, s, func(w *testkit.World) {
		arrange(w.Owner(), panels(panel("situation_board")))
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		askPage(w, ann, discussPath, say(text, false))
		if tools := s.asks()[0].Tools; slices.Contains(tools, arrangeTool) {
			t.Errorf("it has %v", tools)
		}
		askPage(w, ann, discussPath, say("reset the view", false))
		if got := told(s.asks()[len(s.asks())-1]); shown(w.Owner()).View == nil || !strings.Contains(got, "login may not") {
			t.Errorf("%s", got)
		}
		may := w.As(w.Enroll("may", "standalone", []string{"observe", "discuss", "arrange"}, nil).Secret)
		askPage(w, may, discussPath, say("reset the view", false))
		if shown(w.Owner()).View != nil {
			t.Error("a login with the scope could not reset the page")
		}
	})
}
