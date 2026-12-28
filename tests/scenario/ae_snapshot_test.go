package scenario

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type judged struct {
	Hz      int64  `json:"frequency_hz"`
	KindID  string `json:"kind_id"`
	Pattern string
	Fits    string
	Reading string
	Because []string
	Earlier *struct {
		Scans  int
		SeenIn int `json:"seen_in"`
	}
}

type snapshot struct {
	Summary    string
	Empty      string `json:"empty_means"`
	Found      int
	ByReceiver int `json:"by_receiver"`
	Looked     struct {
		From      int64 `json:"from_hz"`
		To        int64 `json:"to_hz"`
		Simulated bool
	}
	Signals []judged
	Kinds   []struct {
		KindID string `json:"kind_id"`
		Count  int
	}
	Closer []struct {
		Hz        int64 `json:"frequency_hz"`
		Action    string
		ProfileID string `json:"profile_id"`
		Range     *rangeHz
	} `json:"look_closer"`
	Messages *struct{ Kind, Reading, Because string }
	Check    []struct {
		KindID  string   `json:"kind_id"`
		LookFor []string `json:"look_for"`
	}
}

func snapshotOf(w *testkit.World, id string) snapshot {
	w.T.Helper()
	return testkit.Get[snapshot](w, "/v1/observations/"+id+"/snapshot", nil)
}

// AE. The station measures and ranks one general scan, and an agent goes on from there.
func TestAE_AGeneralScanComesJudgedAndRanked(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		carriers(w, 98_500_000, 385_000_000, 433_920_000)
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		w.Owner().Submit("check-0001", testkit.Scan{ProfileID: check, StartWithin: 60})
		w.Sleep(time.Minute)
		id := w.Records()[0].ID
		used := len(w.Rx.Calls())
		raw := testkit.Use[struct {
			Snapshot json.RawMessage
			Next     []testkit.NextAction `json:"next_actions"`
		}](agent, "aetherrf_read_snapshot", args{"observation_id": id})
		if !strings.HasPrefix(string(raw.Snapshot), `{"summary":`) {
			t.Errorf("what matters most does not come first: %.80s", raw.Snapshot)
		}
		var s snapshot
		if err := json.Unmarshal(raw.Snapshot, &s); err != nil {
			t.Fatal(err)
		}
		if s.Found != 3 || len(s.Signals) != 3 || len(s.Kinds) != 3 || len(s.Check) != 3 || s.Looked.From != 1e6 || s.Looked.To != 6e9 {
			t.Errorf("%+v", s)
		}
		if len(s.Closer) == 0 || s.Closer[0].Hz/1e6 != 385 || s.Closer[0].Action != "look_closer" || s.Closer[0].Range == nil {
			t.Fatalf("look closer %+v", s.Closer)
		}
		if !slices.ContainsFunc(s.Signals, func(m judged) bool { return m.KindID == "unknown" && m.Fits == "unknown" }) {
			t.Errorf("nobody knows what is at 385 MHz: %+v", s.Signals)
		}
		i := slices.IndexFunc(raw.Next, func(n testkit.NextAction) bool { return n.Arguments["profile_id"] == closer })
		if i < 0 {
			t.Fatalf("nothing leads on: %+v", raw.Next)
		}
		if len(w.Rx.Calls()) != used {
			t.Error("reading used the receiver")
		}
		testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", raw.Next[i].Arguments)
	})
}

func TestAE_NothingFoundNamesItsRange(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		carriers(w)
		w.Owner().Submit("empty-0001", testkit.Scan{ProfileID: "find-aircraft-voice", StartWithin: 60})
		w.Sleep(time.Minute)
		s := snapshotOf(w, w.Records()[0].ID)
		if s.Found != 0 || !strings.Contains(s.Summary, "118 to 137 MHz") || !strings.Contains(s.Empty, "Calls last seconds") || !strings.Contains(s.Empty, "118 to 137 MHz") {
			t.Errorf("%+v", s)
		}
	})
}

func TestAE_EarlierScansAndMessagesCount(t *testing.T) {
	quietWith(t, func(w *testkit.World) { w.Rx.Reads = true }, func(t *testing.T, w *testkit.World) {
		carriers(w, 98_500_000)
		for _, key := range []string{"fm-scan-0001", "fm-scan-0002", "fm-scan-0003"} {
			w.Owner().Submit(key, testkit.Scan{ProfileID: "find-fm-radio", StartWithin: 60})
			w.Sleep(time.Minute)
		}
		if s := snapshotOf(w, w.Records()[0].ID).Signals; len(s) != 1 || s[0].Earlier == nil || s[0].Earlier.Scans != 2 || s[0].Earlier.SeenIn != 2 || s[0].Pattern != "unknown" {
			t.Errorf("%+v", s)
		}
		w.Owner().Submit("aircraft-0001", testkit.Scan{ProfileID: "find-aircraft-messages", StartWithin: 60})
		w.Sleep(2 * time.Minute)
		s := snapshotOf(w, w.Records()[0].ID)
		if s.Messages == nil || s.Messages.Kind != "aircraft" || s.Messages.Because == "" || s.Messages.Reading == "nothing" {
			t.Errorf("%+v", s)
		}
	})
}

func TestAE_AKindSaysWhatToLookFor(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		type kind struct {
			ID     string
			Limits []struct{ Says, Basis, Source string }
		}
		list := func(q string) []kind {
			query := url.Values{}
			if q != "" {
				query.Set("q", q)
			}
			return testkit.Get[struct{ Kinds []kind }](w, "/v1/kinds", query).Kinds
		}
		if got := list("162.55 MHz"); len(got) != 1 || got[0].ID != "weather-radio" {
			t.Errorf("%+v", got)
		}
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		for _, k := range list("") {
			one := testkit.Get[kind](w, "/v1/kinds/"+k.ID, nil)
			for _, l := range one.Limits {
				if (l.Basis == "source") != (l.Source != "") {
					t.Errorf("%s: %+v", k.ID, l)
				}
			}
			raw := testkit.Use[json.RawMessage](agent, "aetherrf_read_library", args{"kind_id": k.ID})
			if len(raw) > 3500 {
				t.Errorf("%s has %d characters, which is too long for a small model", k.ID, len(raw))
			}
		}
		testkit.GetStatus[testkit.Problem](w, 404, "/v1/kinds/no-such-kind", nil)
		testkit.GetStatus[testkit.Problem](w, 400, "/v1/kinds", url.Values{"q": {""}})
		testkit.GetStatus[testkit.Problem](w, 404, "/v1/observations/no-such-record/snapshot", nil)
		agent.UseRefused("not_found", "aetherrf_read_library", args{"kind_id": "no-such-kind"})
		agent.UseRefused("invalid_parameter", "aetherrf_read_library", args{"kind_id": "fm-radio", "query": "fm"})
		found := testkit.Use[struct {
			Kinds []struct {
				KindID string `json:"kind_id"`
			}
		}](agent, "aetherrf_read_library", args{"query": "ships"})
		if len(found.Kinds) == 0 || found.Kinds[0].KindID != "ship-messages" {
			t.Errorf("%+v", found)
		}
		if len(w.Rx.Calls()) != 0 {
			t.Error("reading used the receiver")
		}
	})
}
