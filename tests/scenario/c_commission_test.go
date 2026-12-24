package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

var fm = testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60}

func TestC_AgentRunsOneBoundedScan(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		mycelis, broker := w.Broker("mycelis")
		req := testkit.ForRun("run-1", "observe", "submit")
		req.MaxJobs, req.TTL = 1, 600
		g := broker.Mint("mint-run-1", req)
		agent := w.As(g.Token)
		asked := w.Now()
		job := agent.Submit("scan-0001", fm)
		if job.Kind != "commissioned" || job.State != "queued" {
			t.Errorf("accepted job %+v", job)
		}
		w.Sleep(10 * time.Second)

		job = agent.Job(job.ID)
		want := testkit.Attribution{ClientID: mycelis.ID, GrantID: g.ID, AgentID: "agent-run-1", TeamID: "team", RunID: "run-1"}
		if job.State != "succeeded" || job.Attribution != want {
			t.Errorf("job %+v, want succeeded by %+v", job, want)
		}
		obs := w.Observations()
		if len(obs) != 1 || obs[0].ID != job.ObservationID || obs[0].StartedAt.Before(asked) ||
			obs[0].DutyID != "" || obs[0].ConfigSource != "profile_default" {
			t.Fatalf("observations %+v", obs)
		}
		if e := w.Events("observation.recorded"); len(e) != 1 || e[0].Attribution != want {
			t.Errorf("recorded events %+v", e)
		}

		agent.Refused(429, "budget_exhausted", "POST", "/v1/jobs", "scan-0002", fm)
		if s := testkit.Want[testkit.Grant](broker, 200, "GET", "/v1/grants/"+g.ID, "", nil); s.State != "exhausted" || s.JobsUsed != 1 {
			t.Errorf("grant %+v", s)
		}
		agent.Job(job.ID) // Reads still work.
		w.Sleep(590 * time.Second)
		agent.Refused(401, "unauthenticated", "GET", "/v1/jobs/"+job.ID, "", nil)
		agent.Refused(401, "unauthenticated", "POST", "/v1/jobs", "scan-0003", fm)
		if s := testkit.Want[testkit.Grant](broker, 200, "GET", "/v1/grants/"+g.ID, "", nil); s.State != "expired" {
			t.Errorf("grant %+v", s)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("the receiver ran %d times, want 1", n)
		}
	})
}

func TestC_AgentCannotReachPastItsGrant(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("other"))
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		agent := w.As(broker.Mint("mint-run-1", testkit.ForRun("run-1", "submit")).Token)
		agent.Refused(403, "forbidden", "POST", "/v1/jobs", "scan-0001", testkit.Scan{ProfileID: "other", StartWithin: 1})
		agent.Refused(403, "forbidden", "GET", "/v1/observations", "", nil)
		agent.Refused(403, "forbidden", "POST", "/v1/grants", "mint-more", testkit.ForRun("run-1", "submit"))
		// Attribution comes from the grant. The body has nowhere to claim another.
		agent.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "scan-0002",
			map[string]any{"profile_id": "fm_baseline", "start_within_seconds": 1, "run_id": "run-2"})

		// A broker cannot delegate what it was not given.
		more := testkit.ForRun("run-1", "submit")
		more.Profiles = []string{"other"}
		broker.Refused(403, "forbidden", "POST", "/v1/grants", "mint-other", more)
		reader := w.As(w.Enroll("reader", "broker", []string{"observe"}, []string{"fm_baseline"}).Secret)
		reader.Refused(403, "forbidden", "POST", "/v1/grants", "mint-submit", testkit.ForRun("run-9", "submit"))
		broker.Refused(403, "forbidden", "POST", "/v1/jobs", "scan-0003", fm)
		w.Sleep(time.Second)
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("the receiver ran %d times", n)
		}
	})
}

func TestC_OverridesNeedPolicyAndScope(t *testing.T) {
	loud := fm
	loud.Gains = &profile.Gains{LNAGainDB: 32, VGAGainDB: 40}
	loud.BinWidthHz = 50_000
	for _, allowed := range []bool{false, true} {
		world(t, func(w *testkit.World) {
			w.Cfg.Duties = nil
			w.Cfg.Policy.AllowManualOverrides = allowed
			w.Start()
			defer w.Stop()
			_, broker := w.Broker("mycelis")
			plain := w.As(broker.Mint("mint-plain", testkit.ForRun("run-1", "submit")).Token)
			tuner := w.As(broker.Mint("mint-tuner", testkit.ForRun("run-2", "submit", "override_rf_params")).Token)
			plain.Refused(403, "forbidden", "POST", "/v1/jobs", "scan-0001", loud)
			ran := 0
			if allowed {
				tuner.Submit("scan-0002", loud)
				ran++
				bad := loud
				bad.Gains = &profile.Gains{LNAGainDB: 33, VGAGainDB: 40}
				tuner.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "scan-0003", bad)
			} else {
				tuner.Refused(403, "forbidden", "POST", "/v1/jobs", "scan-0002", loud)
			}
			w.Owner().Submit("scan-owner", loud) // The owner may always.
			ran++
			w.Sleep(20 * time.Second)
			calls := w.Rx.Calls()
			if len(calls) != ran {
				t.Fatalf("%d receiver calls, want %d", len(calls), ran)
			}
			for _, c := range calls {
				if c.Sweep.Gains != *loud.Gains || c.Sweep.BinWidthHz != 50_000 {
					t.Errorf("receiver was asked for %+v", c.Sweep)
				}
			}
			for _, o := range w.Observations() {
				if o.ConfigSource != "manual_override" || o.AppliedGains.LNA != 32 {
					t.Errorf("observation %+v", o)
				}
			}
			// The station's own profile is untouched.
			w.Owner().Submit("scan-plain", fm)
			w.Sleep(10 * time.Second)
			if o := w.Observations()[0]; o.ConfigSource != "profile_default" || o.AppliedGains.LNA != 16 {
				t.Errorf("observation after an override %+v", o)
			}
		})
	}
}

func TestC_ParentJobMustBeVisible(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		one := w.As(broker.Mint("mint-one", testkit.ForRun("run-1", "submit", "observe")).Token)
		two := w.As(broker.Mint("mint-two", testkit.ForRun("run-2", "submit", "observe")).Token)
		first := one.Submit("scan-0001", fm)
		follow := fm
		follow.Parent = first.ID
		if j := one.Submit("scan-0002", follow); j.ParentJobID != first.ID {
			t.Errorf("job %+v", j)
		}
		two.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "scan-0003", follow)
	})
}
