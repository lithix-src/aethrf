package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestE_SameKeyIsTheSameJob(t *testing.T) {
	for name, between := range map[string]func(w *testkit.World){
		"while queued":        func(*testkit.World) {},
		"after it ended":      func(w *testkit.World) { w.Sleep(20 * time.Second) },
		"after a restart":     func(w *testkit.World) { w.Sleep(20 * time.Second); w.Stop(); w.Start() },
		"after a power cut":   func(w *testkit.World) { w.PowerLoss(); w.Start() },
		"restart, still busy": func(w *testkit.World) { w.Stop(); w.Start() },
	} {
		t.Run(name, func(t *testing.T) {
			world(t, func(w *testkit.World) {
				w.Cfg.Duties = nil
				w.Start()
				defer func() { w.Stop() }()
				_, broker := w.Broker("mycelis")
				req := testkit.ForRun("run-1", "submit")
				req.MaxJobs = 2
				agent := w.As(broker.Mint("mint-run-1", req).Token)
				w.Owner().Submit("scan-first", fm) // Keeps the receiver busy, so the next one waits.
				job := agent.Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 600})
				between(w)
				again := testkit.Want[testkit.Job](agent, 200, "POST", "/v1/jobs", "scan-0001",
					`{ "start_within_seconds": 600, "profile_id": "fm_baseline" }`)
				if again.ID != job.ID {
					t.Errorf("retry made job %s, want %s", again.ID, job.ID)
				}
				agent.Refused(409, "idempotency_conflict", "POST", "/v1/jobs", "scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 601})
				w.Sleep(time.Minute)
				if j := w.Owner().Job(job.ID); j.State != "succeeded" {
					t.Errorf("job %+v", j)
				}
				runs := 0
				for _, c := range w.Rx.Calls() {
					if c.JobID == job.ID {
						runs++
					}
				}
				if runs != 1 {
					t.Errorf("the receiver ran %d times for one job", runs)
				}
				// The retry used no budget: one job of two is left, and then none.
				agent.Submit("scan-0002", fm)
				agent.Refused(429, "budget_exhausted", "POST", "/v1/jobs", "scan-0003", fm)
				testkit.Want[testkit.Job](agent, 200, "POST", "/v1/jobs", "scan-0002", fm)
			})
		})
	}
}

func TestE_KeysBelongToOnePrincipal(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		one := w.As(broker.Mint("same-key", testkit.ForRun("run-1", "submit")).Token)
		two := w.As(broker.Mint("mint-two", testkit.ForRun("run-2", "submit")).Token)
		if one.Submit("same-key", fm).ID == two.Submit("same-key", fm).ID {
			t.Error("two agents share a job because they chose the same key")
		}
		// One principal cannot use a key for two kinds of request.
		w.Owner().Submit("owner-key", fm)
		w.Owner().Refused(409, "idempotency_conflict", "POST", "/v1/grants", "owner-key", testkit.ForRun("run-3", "observe"))
	})
}

func TestE_MintRetryDoesNotRepeatTheToken(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		g := broker.Mint("mint-run-1", testkit.ForRun("run-1", "submit", "observe"))
		reordered := testkit.ForRun("run-1", "observe", "submit") // A set has no order.
		again := testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants", "mint-run-1", reordered)
		if again.ID != g.ID || again.Token != "" || g.Token == "" {
			t.Errorf("first %+v, then %+v", g, again)
		}
		broker.Refused(409, "idempotency_conflict", "POST", "/v1/grants", "mint-run-1", testkit.ForRun("run-2", "observe"))
	})
}

func TestE_QueuedJobSurvivesARestartButNotItsDeadline(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		short := w.Owner().Submit("scan-short", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 30})
		long := w.Owner().Submit("scan-long1", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 600})
		w.PowerLoss()
		w.Sleep(time.Minute)
		w.Start()
		w.Sleep(30 * time.Second)
		if j := w.Owner().Job(short.ID); j.State != "expired" {
			t.Errorf("short job %+v", j)
		}
		if j := w.Owner().Job(long.ID); j.State != "succeeded" {
			t.Errorf("long job %+v", j)
		}
	})
}
