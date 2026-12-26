package scenario

import (
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type mcpFound struct {
	Antenna struct {
		Name    string
		Assumed bool
	}
	Check struct {
		LookedAt string `json:"looked_at"`
	}
	Entries []mcpEntry
	Total   int                  `json:"entries_total"`
	Next    []testkit.NextAction `json:"next_actions"`
}

type mcpEntry struct {
	ID        string `json:"entry_id"`
	ProfileID string `json:"profile_id"`
	Usable    bool
	Look      string
	Output    string
	Reception struct{ State string }
}

// An agent that knows no frequency finds out what is on the air, and looks at one kind.
func TestP_AnAgentUsesTheFinder(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		carriers(w, 98_500_000)
		broker := w.As(w.Enroll("scouts", "broker", []string{"observe", "submit", "cancel"}, []string{"finder"}).Secret)
		r := testkit.ForRun("run-1", "observe", "submit")
		r.Profiles = []string{"finder"}
		agent := w.Agent(broker.Mint("mint-run-1", r).Token)
		find := func(a args) mcpFound { return testkit.Use[mcpFound](agent, "aetherrf_find_signals", a) }
		wait := func(id string) string {
			j := testkit.Use[mcpJobs](agent, "aetherrf_read_jobs", args{"job_id": id, "wait_seconds": 20}).Jobs[0]
			if j.State != "succeeded" {
				t.Fatalf("job %+v", j)
			}
			return j.ObservationID
		}

		// "finder" is a word in its list and no profile, so nothing suggests to scan with it.
		if st := testkit.Use[mcpStatus](agent, "aetherrf_get_status", args{}); suggests(st.Next, "aetherrf_submit_scan") || !suggests(st.Next, "aetherrf_find_signals") {
			t.Errorf("status suggests %+v", st.Next)
		}
		all := find(args{})
		if len(all.Entries) != 10 || all.Total < 40 || all.Check.LookedAt != "" || !all.Antenna.Assumed || !all.Entries[0].Usable {
			t.Errorf("%+v", all)
		}
		if f := find(args{"rank": "active_now"}); f.Total != 0 || len(f.Entries) != 0 {
			t.Errorf("active before anything was measured: %+v", f)
		}
		// Nobody has looked yet, so it is told how to.
		i := slices.IndexFunc(all.Next, func(n testkit.NextAction) bool { return n.Tool == "aetherrf_submit_scan" })
		if i < 0 || all.Next[i].Arguments["profile_id"] != "reception-check" {
			t.Fatalf("next %+v", all.Next)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("searching used the receiver %d times", n)
		}
		wait(testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", all.Next[i].Arguments).Job.ID)

		now := find(args{"rank": "active_now"})
		// The station's own FM recipe is an entry too.
		if now.Total != 2 || now.Entries[1].ID != "fm_baseline" || now.Entries[0].ID != "fm-radio" || now.Entries[0].Reception.State != "active" || now.Entries[0].Look != "" {
			t.Fatalf("on the air %+v", now)
		}
		if suggests(now.Next, "aetherrf_submit_scan") || !suggests(now.Next, "aetherrf_read_observations") {
			t.Errorf("after a check %+v", now.Next)
		}

		planes := find(args{"query": "1090"})
		if !slices.ContainsFunc(planes.Entries, func(e mcpEntry) bool {
			return e.ID == "aircraft-positions" && e.Reception.State == "nothing"
		}) {
			t.Errorf("1090 finds %+v", planes.Entries)
		}
		one := find(args{"entry_id": "aircraft-positions"})
		if one.Total != 1 || one.Entries[0].Look == "" || one.Entries[0].Output == "" || one.Entries[0].ProfileID != "find-aircraft-positions" {
			t.Fatalf("%+v", one)
		}
		i = slices.IndexFunc(one.Next, func(n testkit.NextAction) bool { return n.Tool == "aetherrf_submit_scan" })
		if i < 0 {
			t.Fatalf("next %+v", one.Next)
		}
		wait(testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", one.Next[i].Arguments).Job.ID)

		agent.UseRefused("not_found", "aetherrf_find_signals", args{"entry_id": "submarine-sandwich"})
		agent.UseRefused("invalid_parameter", "aetherrf_find_signals", args{"entry_id": "fm-radio", "query": "ships"})
	})
}

func TestP_AReaderIsNotToldToScan(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		old := w.Agent(w.Enroll("old", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		f := testkit.Use[mcpFound](old, "aetherrf_find_signals", args{"entry_id": "fm-radio"})
		if f.Entries[0].Usable || suggests(f.Next, "aetherrf_submit_scan") {
			t.Errorf("without permission %+v", f)
		}
		carriers(w, 98_500_000)
		w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(30 * time.Second)
		for hz, want := range map[int]int{98_000_000: 1, 100_000_000: 0} {
			got := testkit.Use[struct{ Observations []args }](old, "aetherrf_read_observations", args{"signal_from_hz": hz, "signal_to_hz": hz + 1_000_000})
			if len(got.Observations) != want {
				t.Errorf("signals from %d Hz: %d records, want %d", hz, len(got.Observations), want)
			}
		}
		old.UseRefused("invalid_parameter", "aetherrf_read_observations", args{"signal_from_hz": 98_000_000})
	})
}

func TestP_ATrustedClientNamesTheAntenna(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		client := w.Enroll("helper", "standalone", []string{"observe", "manage"}, []string{"fm_baseline"})
		helper := w.Agent(client.Secret)
		testkit.Use[args](helper, "aetherrf_set_antenna", args{"name": "Discone on the roof", "from_hz": 25_000_000, "to_hz": 1_300_000_000})
		if f := testkit.Use[mcpFound](helper, "aetherrf_find_signals", args{}); f.Antenna.Name != "Discone on the roof" || f.Antenna.Assumed {
			t.Errorf("antenna %+v", f.Antenna)
		}
		if e := w.Events("antenna.changed"); len(e) != 1 || e[0].ClientID != client.ID {
			t.Errorf("events %+v", e)
		}
		helper.UseRefused("invalid_parameter", "aetherrf_set_antenna", args{"name": "Backwards", "from_hz": 2_000_000_000, "to_hz": 1_000_000_000})
	})
}
