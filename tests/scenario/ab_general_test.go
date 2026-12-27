package scenario

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const closer = "look-closer"

type rangeHz struct {
	From int64 `json:"from_hz"`
	To   int64 `json:"to_hz"`
}

type closerRecord struct {
	ID      string
	Source  string `json:"config_source"`
	Holds   []string
	Profile struct {
		ID    string
		Sweep *profile.Sweep `json:"spectrum_sweep"`
	}
	Signals []closerSignal
}

type closerSignal struct {
	Hz    int64 `json:"frequency_hz"`
	Type  string
	Basis string
}

func look(from, to int64) testkit.Scan {
	return testkit.Scan{ProfileID: closer, StartWithin: 120, Range: &profile.Range{FromHz: from * 1e6, ToHz: to * 1e6}}
}

// AB. An agent looks at everything, finds something that nobody has a name for, and looks closer.
func TestAB_AnAgentSurveysAndLooksCloserAtTheUnknown(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		carriers(w, 98_500_000, 385_000_000)
		broker := w.As(w.Enroll("scouts", "broker", []string{"observe", "submit", "cancel"}, []string{"finder"}).Secret)
		r := testkit.ForRun("run-1", "observe", "submit")
		r.Profiles, r.MaxJobs = []string{"finder"}, 2
		agent := w.Agent(broker.Mint("mint-run-1", r).Token)
		scan := func(a args) string {
			id := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", a).Job.ID
			j := testkit.Use[mcpJobs](agent, "aetherrf_read_jobs", args{"job_id": id, "wait_seconds": 20}).Jobs[0]
			if j.State != "succeeded" {
				t.Fatalf("%v ended as %+v", a, j)
			}
			return j.ObservationID
		}
		type read struct {
			Observations []closerRecord
			Next         []testkit.NextAction `json:"next_actions"`
		}

		survey := testkit.Use[read](agent, "aetherrf_read_observations", args{"observation_id": scan(args{"profile_id": check, "idempotency_key": "survey-0001"})})
		unknown := slices.DeleteFunc(survey.Observations[0].Signals, func(s closerSignal) bool { return s.Type != "unknown" })
		if len(unknown) != 1 || unknown[0].Hz/1e6 != 385 || unknown[0].Basis != "band_plan" {
			t.Fatalf("unknown signals %+v", unknown)
		}
		i := slices.IndexFunc(survey.Next, func(n testkit.NextAction) bool {
			return n.Tool == "aetherrf_submit_scan" && n.Arguments["profile_id"] == closer
		})
		if i < 0 {
			t.Fatalf("nothing suggests a closer look: %+v", survey.Next)
		}

		id := scan(survey.Next[i].Arguments)
		o := testkit.Use[read](agent, "aetherrf_read_observations", args{"observation_id": id}).Observations[0]
		if len(o.Signals) != 1 || o.Signals[0].Hz/1e6 != 385 || o.Signals[0].Type != "unknown" {
			t.Errorf("closer look %+v", o)
		}
		if used := testkit.Get[closerRecord](w, "/v1/observations/"+id, nil).Profile; used.Sweep.StartHz != 380e6 || used.Sweep.StopHz != 390e6 || used.Sweep.BinWidthHz != 10_000 {
			t.Errorf("used %+v", used.Sweep)
		}
		// Its grant allowed two scans, and a closer look counts like any other.
		agent.UseRefused("budget_exhausted", "aetherrf_submit_scan", args{"profile_id": closer, "idempotency_key": "look-0002", "range": rangeHz{380e6, 390e6}})
	})
}

func TestAB_ACloserLookNamesItsRangeAndCanBeCompared(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		carriers(w, 385_000_000)
		owner := w.Owner()
		first := owner.Submit("look-0001", look(380, 390))
		if first.Range == nil || first.Range.FromHz != 380e6 || first.Range.ToHz != 390e6 {
			t.Errorf("the job says %+v", first.Range)
		}
		owner.Submit("look-0002", look(300, 500))
		again := owner.Submit("look-0003", look(380, 390))
		w.Sleep(2 * time.Minute)
		j := owner.Job(again.ID)
		o := testkit.Get[closerRecord](w, "/v1/observations/"+j.ObservationID, nil)
		if o.Source != "profile_default" || o.Profile.ID != closer || !slices.Equal(o.Holds, []string{"spectrum"}) {
			t.Errorf("record %+v", o)
		}
		wide := testkit.Get[closerRecord](w, "/v1/observations/"+owner.Job(jobs(w)[1].ID).ObservationID, nil).Profile.Sweep
		if wide.StopHz-wide.StartHz != 200e6 || wide.BinWidthHz <= o.Profile.Sweep.BinWidthHz {
			t.Errorf("a wide look %+v is not coarser than %+v", wide, o.Profile.Sweep)
		}
		// Only the looks at the same range count as earlier ones.
		levels := testkit.Get[struct {
			Points []struct{ Scans int }
			Left   int `json:"scans_left_out"`
		}](w, "/v1/frequencies/385000000/levels", nil)
		if levels.Left != 1 {
			t.Errorf("levels %+v", levels)
		}
	})
}

func jobs(w *testkit.World) []testkit.Job {
	return testkit.Get[struct{ Jobs []testkit.Job }](w, "/v1/jobs", nil).Jobs
}

func TestAB_OnlyThisRecipeTakesARangeAndOnlyASensibleOne(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		owner := w.Owner()
		refused := func(why string, s testkit.Scan) {
			t.Helper()
			if p := owner.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "look-"+strings.ReplaceAll(why, " ", "-"), s); !strings.Contains(p.Detail, why) {
				t.Errorf("%q does not say %q", p.Detail, why)
			}
		}
		refused("range", testkit.Scan{ProfileID: closer, StartWithin: 60})
		refused("200 MHz", look(100, 301))
		refused("below", look(200, 200))
		refused("whole MHz", testkit.Scan{ProfileID: closer, StartWithin: 60, Range: &profile.Range{FromHz: 100_500_000, ToHz: 110_000_000}})
		refused("outside", look(5_990, 6_001))
		live := look(100, 110)
		live.Live = true
		refused("live", live)
		other := look(100, 110)
		other.ProfileID = "fm_baseline"
		refused(closer, other)

		if p := owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/duties/roam", "", map[string]any{"profile_id": closer, "cadence_seconds": 900}); !strings.Contains(p.Detail, "recipe") {
			t.Errorf("a duty: %q", p.Detail)
		}
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/profiles/"+closer, "", map[string]any{
			"class": "spectrum_sweep", "max_duration_seconds": 30, "spectrum_sweep": profile.Sweep{StartHz: 1e8, StopHz: 2e8, BinWidthHz: 1e5, Sweeps: 1}})
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("%d refused requests reached the receiver", n)
		}
	})
}

func TestAB_ItNeedsPermission(t *testing.T) {
	quiet(t, func(_ *testing.T, w *testkit.World) {
		scopes := []string{"observe", "submit"}
		w.As(w.Enroll("plain", "standalone", scopes, []string{"fm_baseline"}).Secret).Refused(403, "forbidden", "POST", "/v1/jobs", "look-0001", look(380, 390))
		w.As(w.Enroll("roamer", "standalone", scopes, []string{closer}).Secret).Submit("look-0001", look(380, 390))
		finds := w.As(w.Enroll("finds", "standalone", scopes, []string{"finder"}).Secret)
		finds.Submit("look-0001", look(380, 390))
		sharper := look(380, 390)
		sharper.BinWidthHz = 20_000
		finds.Refused(403, "forbidden", "POST", "/v1/jobs", "look-0002", sharper)
	})
}

func TestAB_ItsCostIsKnownBeforeAndNothingIsStarted(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		type cost struct {
			Ms   int64 `json:"duration_ms"`
			Bins int   `json:"bin_count"`
		}
		path := "/v1/profiles/" + closer + "/estimate"
		narrow := testkit.Get[cost](w, path, url.Values{"from_hz": {"380000000"}, "to_hz": {"390000000"}})
		if narrow.Ms <= 0 || narrow.Ms > 10_000 || narrow.Bins < 900 {
			t.Errorf("a narrow look costs %+v", narrow)
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", path, "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", path+"?from_hz=380000000", "", nil)
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		type explained struct {
			Abilities []struct {
				What, Detail string
				ProfileID    string `json:"profile_id"`
				Usable       bool
				Range        *rangeHz
			}
			Next []testkit.NextAction `json:"next_actions"`
		}
		// 385 MHz is in no kind and no recipe, except for the look at everything.
		e := testkit.Use[explained](agent, "aetherrf_explain_frequency", args{"frequency_hz": 385_000_000})
		if a := e.Abilities[0]; a.What != "measure" || a.ProfileID != closer || !a.Usable || a.Range == nil || *a.Range != (rangeHz{380e6, 390e6}) {
			t.Errorf("abilities %+v", e.Abilities)
		}
		if !slices.ContainsFunc(e.Next, func(n testkit.NextAction) bool {
			return n.Arguments["profile_id"] == closer && n.Arguments["range"] != nil
		}) {
			t.Errorf("next %+v", e.Next)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("reading used the receiver %d times", n)
		}
	})
}

// The local agent on the page proposes the same looks, and the person starts them.
func TestAB_TheLocalAgentProposesWhereToLook(t *testing.T) {
	s := says(
		uses("propose_scan", `{"profile_id":"look-closer","why":"Something is there."}`),
		uses("propose_scan", `{"profile_id":"look-closer","why":"All of it.","range":{"from_hz":100000000,"to_hz":900000000}}`),
		uses("propose_scan", `{"profile_id":"look-closer","why":"No name at 385 MHz.","range":{"from_hz":380000000,"to_hz":390000000}}`),
		uses("propose_scan", `{"profile_id":"look-closer","why":"The same again.","range":{"from_hz":380000000,"to_hz":390000000}}`),
		uses("propose_scan", `{"profile_id":"look-closer","why":"Nor at 425 MHz.","range":{"from_hz":420000000,"to_hz":430000000}}`),
		testkit.ModelSay{Text: "Two places have no name."},
	)
	discussing(t, s, func(w *testkit.World) {
		p := ask(w, w.Owner(), discussPath, question("Scan generally, and decide yourself where to look.", nil)).last().Proposals
		if len(p) != 2 || p[0].Range == nil || *p[0].Range != (profile.Range{FromHz: 380e6, ToHz: 390e6}) || p[1].Range.FromHz != 420e6 || p[0].Title != "Closer look, 380 to 390 MHz" {
			t.Fatalf("%+v", p)
		}
		asks := s.asks()
		if !strings.Contains(asks[0].Messages[0].Content, "aetherrf_read_library") || !slices.Contains(asks[0].Tools, "aetherrf_read_library") {
			t.Error("nothing leads to the library")
		}
		for i, want := range map[int]string{1: "needs a range", 2: "200 MHz", 4: "already"} {
			if !strings.Contains(asks[i].Last(), want) {
				t.Errorf("answer %d: %q", i, asks[i].Last())
			}
		}
		w.Owner().Submit("proposed-1", testkit.Scan{ProfileID: p[0].ProfileID, StartWithin: 60, Range: p[0].Range})
	})
}
