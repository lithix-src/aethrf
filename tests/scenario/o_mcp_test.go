package scenario

import (
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type args = map[string]any

type mcpStatus struct {
	Receiver struct {
		State  string
		Free   bool
		HeldBy string `json:"held_by"`
		JobID  string `json:"job_id"`
	}
	You struct {
		Kind        string
		AgentID     string    `json:"agent_id"`
		MayScanWith []string  `json:"may_scan_with"`
		ScansLeft   *int      `json:"scans_left"`
		EndsAt      time.Time `json:"access_ends_at"`
	}
	Open []mcpJob             `json:"open_jobs"`
	Next []testkit.NextAction `json:"next_actions"`
}

type mcpJob struct {
	ID            string `json:"job_id"`
	State, Reason string
	Mine          bool
	ObservationID string `json:"observation_id"`
	AgentID       string `json:"agent_id"`
}

type mcpSubmitted struct {
	Job      mcpJob
	Repeated bool                 `json:"already_requested"`
	Next     []testkit.NextAction `json:"next_actions"`
}

type mcpJobs struct {
	Jobs []mcpJob
	Next []testkit.NextAction `json:"next_actions"`
}

func suggests(next []testkit.NextAction, tool string) bool {
	return slices.ContainsFunc(next, func(n testkit.NextAction) bool { return n.Tool == tool })
}

// quiet runs f in a station whose schedule is empty.
func quiet(t *testing.T, f func(t *testing.T, w *testkit.World)) {
	quietWith(t, func(*testkit.World) {}, f)
}

// quietWith is the same, and changes the configuration before the station starts.
func quietWith(t *testing.T, change func(w *testkit.World), f func(t *testing.T, w *testkit.World)) {
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Cfg.Duties = nil
		change(w)
		w.Start()
		defer w.Stop()
		f(t, w)
	})
}

func TestO_AnAgentScansThroughMCP(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		_, broker := w.Broker("broker")
		r := testkit.ForRun("run-1", "observe", "submit", "cancel")
		r.MaxJobs = 1
		grant := broker.Mint("mint-run-1", r)
		agent := w.Agent(grant.Token)

		st := testkit.Use[mcpStatus](agent, "aetherrf_get_status", args{})
		if !st.Receiver.Free || st.Receiver.HeldBy != "nobody" || st.You.AgentID != "agent-run-1" || *st.You.ScansLeft != 1 ||
			!st.You.EndsAt.After(w.Now()) || !slices.Equal(st.You.MayScanWith, []string{"fm_baseline"}) || !suggests(st.Next, "aetherrf_submit_scan") {
			t.Fatalf("status %+v", st)
		}
		scan := args{"profile_id": "fm_baseline", "idempotency_key": "run-1-scan-1"}
		got := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", scan)
		if got.Repeated || !got.Job.Mine || !suggests(got.Next, "aetherrf_read_jobs") {
			t.Fatalf("submitted %+v", got)
		}
		// The reply was lost, so the agent asks again.
		again := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", scan)
		if !again.Repeated || again.Job.ID != got.Job.ID {
			t.Errorf("retry %+v", again)
		}
		w.Sleep(time.Second)
		if st = testkit.Use[mcpStatus](agent, "aetherrf_get_status", args{}); st.Receiver.Free || st.Receiver.HeldBy != "you" ||
			st.Receiver.JobID != got.Job.ID || *st.You.ScansLeft != 0 || len(st.Open) != 1 {
			t.Errorf("while it runs: %+v", st)
		}

		// One call waits until the scan has ended, and not longer.
		before := w.Now()
		done := testkit.Use[mcpJobs](agent, "aetherrf_read_jobs", args{"job_id": got.Job.ID, "wait_seconds": 20})
		if waited := w.Now().Sub(before); done.Jobs[0].State != "succeeded" || waited < 3*time.Second || waited > 5*time.Second {
			t.Fatalf("after %v: %+v", waited, done.Jobs)
		}
		id := done.Jobs[0].ObservationID
		if !suggests(done.Next, "aetherrf_read_observations") {
			t.Errorf("next %+v", done.Next)
		}
		seen := testkit.Use[struct {
			Observations []struct {
				ID       string `json:"observation_id"`
				JobID    string `json:"job_id"`
				Examined bool   `json:"signals_examined"`
				Total    int    `json:"signals_total"`
				Signals  []struct{ Type string }
				Serial   string `json:"hardware_serial"`
			}
		}](agent, "aetherrf_read_observations", args{"observation_id": id}).Observations
		if len(seen) != 1 || seen[0].ID != id || seen[0].JobID != got.Job.ID || !seen[0].Examined || seen[0].Total != 1 ||
			seen[0].Signals[0].Type != "fm_broadcast" || seen[0].Serial != testkit.Serial {
			t.Errorf("observation %+v", seen)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("the receiver ran %d times", n)
		}
		if j := w.Owner().Job(got.Job.ID); j.AgentID != "agent-run-1" || j.RunID != "run-1" || j.GrantID != grant.ID {
			t.Errorf("attribution %+v", j)
		}

		other := args{"profile_id": "fm_baseline", "idempotency_key": "run-1-scan-1", "start_within_seconds": 7}
		if e := agent.UseRefused("idempotency_conflict", "aetherrf_submit_scan", other); e.Error.Retry != "no" {
			t.Errorf("%+v", e.Error)
		}
		scan["idempotency_key"] = "run-1-scan-2"
		if e := agent.UseRefused("budget_exhausted", "aetherrf_submit_scan", scan); e.Error.Retry != "no" {
			t.Errorf("%+v", e.Error)
		}

		testkit.Want[testkit.Grant](broker, http.StatusOK, "POST", "/v1/grants/"+grant.ID+"/revoke", "", nil)
		if rec := agent.Post("tools/list", "", map[string]any{}, nil); rec.Code != http.StatusUnauthorized {
			t.Errorf("after the run ended: %d, want 401", rec.Code)
		}
	})
}

func TestO_ReadingNeverUsesTheReceiver(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		owner := w.Owner()
		owner.Submit("first-scan", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(10 * time.Second)
		id := w.Observations()[0].ID
		reader := w.Agent(w.Enroll("reader", "standalone", []string{"observe", "audit"}, nil).Secret)
		calls, events := len(w.Rx.Calls()), len(w.Events())
		with := map[string][]args{
			"aetherrf_estimate_scan":        {{"profile_id": "fm_baseline"}},
			"aetherrf_read_changes":         {{"observation_id": id}, {"observation_id": id, "baseline_id": id}},
			"aetherrf_explain_frequency":    {{"frequency_hz": 98_500_000}, {"frequency_hz": 0}},
			"aetherrf_read_snapshot":        {{"observation_id": id}},
			"aetherrf_read_interpretations": {{"observation_id": id}},
			"aetherrf_read_spectrum":        {{"observation_id": id}, {"observation_id": id, "points": 3}},
			"aetherrf_read_history":         {{"frequency_hz": 98_500_000}, {"frequency_hz": 850_000_000}},
			"aetherrf_read_processing":      {{"id": "spectrum_sweep"}},
			"aetherrf_check_together":       {{"frequencies_hz": []int64{94_900_000, 96_500_000}}},
			"aetherrf_read_bands":           {{}, {"frequency_hz": 98_500_000}, {"frequency_hz": 1}},
			"aetherrf_read_observations":    {{}, {"profile_id": "fm_baseline", "limit": 1}, {"signal_type": "fm_broadcast"}, {"observation_id": id}},
			"aetherrf_read_jobs":            {{}, {"limit": 1}},
			"aetherrf_read_events":          {{}, {"limit": 1}},
		}
		for _, tool := range testkit.ContractTools(t) {
			if tool.Needs != "observe" && tool.Needs != "audit" {
				continue
			}
			list := with[tool.Name]
			if list == nil {
				list = []args{{}}
			}
			for _, a := range list {
				testkit.Use[args](reader, tool.Name, a)
			}
		}
		w.Sleep(time.Minute)
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading used the receiver %d times", n-calls)
		}
		if n := len(w.Events()); n != events {
			t.Errorf("reading caused %d events", n-events)
		}
		reader.UseRefused("not_found", "aetherrf_read_observations", args{"observation_id": "obs_unknown"})
		if e := reader.UseRefused("invalid_parameter", "aetherrf_read_observations", args{"limit": 1000}); e.Error.Retry != "fix_arguments" {
			t.Errorf("%+v", e.Error)
		}
		reader.UseRefused("invalid_parameter", "aetherrf_read_observations", args{"tx": true})
		reader.UseRefused("invalid_parameter", "aetherrf_read_jobs", args{"wait_seconds": 5})
	})
}

func TestO_WhoseTurnItIs(t *testing.T) {
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t) // Its duty starts at once and takes 5 s.
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("broker")
		agent := w.Agent(broker.Mint("mint-one", testkit.ForRun("one", "observe", "submit", "cancel")).Token)
		auditor := w.Agent(w.Enroll("auditor", "standalone", []string{"observe", "audit"}, nil).Secret)
		held := func(a testkit.Agent) string {
			return testkit.Use[mcpStatus](a, "aetherrf_get_status", args{}).Receiver.HeldBy
		}
		if a, b := held(agent), held(auditor); a != "other" || b != "standing_duty" {
			t.Errorf("during a duty the agent sees %s and the auditor %s", a, b)
		}

		job := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", args{"profile_id": "fm_baseline", "idempotency_key": "one-scan-1"}).Job
		before := w.Now()
		if j := testkit.Use[mcpJobs](agent, "aetherrf_read_jobs", args{"job_id": job.ID, "wait_seconds": 2}).Jobs[0]; j.State != "queued" || w.Now().Sub(before) > 3*time.Second {
			t.Errorf("after waiting %v: %+v", w.Now().Sub(before), j)
		}
		if j := testkit.Use[struct{ Job mcpJob }](agent, "aetherrf_cancel_scan", args{"job_id": job.ID}).Job; j.State != "cancelled" {
			t.Errorf("cancelled %+v", j)
		}

		w.Owner().Call("POST", "/v1/admin/emergency-stop", "", nil)
		w.Sleep(time.Second)
		st := testkit.Use[mcpStatus](agent, "aetherrf_get_status", args{})
		if st.Receiver.Free || st.Receiver.HeldBy != "owner_stop" || suggests(st.Next, "aetherrf_submit_scan") {
			t.Errorf("stopped by the owner: %+v", st)
		}
		e := agent.UseRefused("declined", "aetherrf_submit_scan", args{"profile_id": "fm_baseline", "idempotency_key": "one-scan-2"})
		if e.Error.Reason != "emergency_stop" || e.Error.Retry != "no" {
			t.Errorf("%+v", e.Error)
		}
	})
}

func TestO_CoverageNamesEveryGap(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		w.Sleep(time.Hour)
		w.Stop()
		w.Sleep(2 * time.Hour)
		w.Start()
		reader := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		got := testkit.Use[struct {
			Seconds map[string]float64
			Total   int `json:"gaps_total"`
			Gaps    []struct {
				State, Reason string
				Seconds       float64
			}
		}](reader, "aetherrf_read_coverage", args{})
		sum := 0.0
		for _, s := range got.Seconds {
			sum += s
		}
		if sum != 24*3600 || got.Seconds["station_offline"] != 7200 {
			t.Errorf("seconds %v add up to %v", got.Seconds, sum)
		}
		if got.Total != len(got.Gaps) || !slices.ContainsFunc(got.Gaps, func(g struct {
			State, Reason string
			Seconds       float64
		}) bool {
			return g.State == "station_offline" && g.Reason == "planned_shutdown" && g.Seconds == 7200
		}) {
			t.Errorf("gaps %+v", got.Gaps)
		}
	})
}

func TestO_ATrustedClientRunsTheStation(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		client := w.Enroll("soma", "broker", []string{"observe", "audit", "manage"}, []string{"fm_baseline"})
		soma := w.Agent(client.Secret)
		gains := args{"lna_gain_db": 16, "vga_gain_db": 20, "amp_enabled": false, "bias_tee_enabled": false}
		for _, step := range []struct {
			tool string
			args args
		}{
			{"aetherrf_save_profile", args{
				"profile_id": "sensors", "title": "Sensors", "class": "spectrum_sweep", "max_duration_seconds": 30,
				"spectrum_sweep": args{"start_hz": 430_000_000, "stop_hz": 440_000_000, "bin_width_hz": 50_000, "sweeps": 1, "gains": gains},
			}},
			{"aetherrf_set_duty", args{"duty_id": "watch", "profile_id": "sensors", "cadence_seconds": 600}},
			{"aetherrf_remove_duty", args{"duty_id": "watch"}},
			{"aetherrf_remove_profile", args{"profile_id": "sensors"}},
			{"aetherrf_set_hardware_defaults", args{"lna_gain_db": 24, "vga_gain_db": 20}},
			{"aetherrf_accept_receiver", args{"expected_serial": "0000000000000000aaaaaaaaaaaaaaaa"}},
			{"aetherrf_set_page_settings", args{"advanced_rf_controls": true}},
		} {
			testkit.Use[args](soma, step.tool, step.args)
			if step.tool == "aetherrf_set_duty" && (len(w.Duties()) != 1 || w.Duties()[0].Source != "api") {
				t.Errorf("duties %+v", w.Duties())
			}
		}
		for _, kind := range []string{"duty.registered", "duty.retired", "recipe.saved", "recipe.removed", "hardware_defaults.changed", "receiver.expected_changed", "ui.changed"} {
			found := w.Events(kind)
			if len(found) == 0 || found[len(found)-1].ClientID != client.ID {
				t.Errorf("%s does not name the client: %+v", kind, found)
			}
		}
		if e := soma.UseRefused("invalid_state", "aetherrf_remove_profile", args{"profile_id": "fm_baseline"}); e.Error.Retry != "no" {
			t.Errorf("%+v", e.Error)
		}
	})
}

func TestO_MissedEventsAreNamed(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		w.Cfg.Retention.Events = time.Hour
		w.Stop()
		w.Start()
		reader := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		type page struct {
			Events []args
			Next   string `json:"next_cursor"`
			More   bool   `json:"has_more"`
		}
		first := testkit.Use[page](reader, "aetherrf_read_events", args{"limit": 1})
		if len(first.Events) != 1 || !first.More {
			t.Fatalf("first page %+v", first)
		}
		w.Sleep(5 * time.Hour)
		w.Owner().Submit("later-scan", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(10 * time.Second)
		e := reader.UseRefused("cursor_expired", "aetherrf_read_events", args{"after": first.Next})
		if e.Error.OldestCursor == "" || e.Error.MissedEvents == 0 || !suggests(e.Next, "aetherrf_read_events") {
			t.Errorf("%+v", e)
		}
	})
}

func TestO_ARunawayAgentIsSlowedDown(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		_, broker := w.Broker("broker")
		busy, calm := w.Agent(broker.Mint("mint-busy", testkit.ForRun("busy", "observe")).Token), w.Agent(broker.Mint("mint-calm", testkit.ForRun("calm", "observe")).Token)
		handler := w.MCPHandler()
		for range 30 {
			testkit.Use[args](busy.On(handler), "aetherrf_read_bands", args{"frequency_hz": 98_500_000})
		}
		if e := busy.On(handler).UseRefused("rate_limited", "aetherrf_read_bands", args{}); e.Error.Retry != "later" {
			t.Errorf("%+v", e.Error)
		}
		testkit.Use[args](calm.On(handler), "aetherrf_read_bands", args{})
		w.Sleep(time.Second)
		testkit.Use[args](busy.On(handler), "aetherrf_read_bands", args{})
	})
}

func TestO_OffUnlessTurnedOn(t *testing.T) {
	for _, on := range []bool{false, true} {
		addr := freeAddress(t)
		bootWith(t, func(c *config.Config) { c.Network.Listen, c.MCP.Enabled = addr, on })
		base := "http://" + addr
		eventually(t, "the port answers", func() bool { return status(&http.Client{}, base+"/v1/health", "") == 200 })
		want := http.StatusNotFound
		if on {
			want = http.StatusUnauthorized
		}
		if resp, body := fetch(t, "POST", base+"/mcp"); resp.StatusCode != want {
			t.Errorf("on=%v: %d %s, want %d", on, resp.StatusCode, body, want)
		}
		if resp, _ := fetch(t, "GET", base+"/"); resp.StatusCode != 200 {
			t.Errorf("on=%v: the page answers %d", on, resp.StatusCode)
		}
	}
}
