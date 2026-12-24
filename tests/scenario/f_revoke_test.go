package scenario

import (
	"context"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// twoJobs gives a grant one running and one queued job, with a receiver that needs a
// moment to stop.
func twoJobs(w *testkit.World) (broker, agent testkit.Caller, g testkit.Grant, running, queued testkit.Job) {
	w.Cfg.Duties = nil
	w.Rx.Took = 20 * time.Second
	w.Start()
	_, broker = w.Broker("mycelis")
	g = broker.Mint("mint-run-1", testkit.ForRun("run-1", "submit", "observe", "cancel"))
	agent = w.As(g.Token)
	running = agent.Submit("scan-0001", fm)
	queued = agent.Submit("scan-0002", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 600})
	w.Sleep(5 * time.Second)
	return broker, agent, g, running, queued
}

// stubborn finishes the observation although it was told to stop.
func stubborn(w *testkit.World, delay time.Duration) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		start := w.Now()
		<-ctx.Done()
		time.Sleep(delay)
		e, err := w.Rx.Healthy(context.Background(), req)
		e.StartedAt = start
		return e, err
	})
}

func TestF_RevocationStopsEverything(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Rx.Took = time.Second
		stubborn(w, time.Second)
		broker, agent, g, running, queued := twoJobs(w)
		defer w.Stop()
		w.Rx.Took = time.Second // It hands over good evidence 2 s after the stop.
		if s := testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil); s.State != "revoked" {
			t.Errorf("grant %+v", s)
		}
		agent.Refused(401, "unauthenticated", "GET", "/v1/jobs", "", nil)
		if j := broker.Job(queued.ID); j.State != "cancelled" || j.Reason != "grant_revoked" {
			t.Errorf("queued job %+v", j)
		}
		if j := broker.Job(running.ID); j.State != "stopping" {
			t.Errorf("running job %+v", j)
		}
		w.Sleep(3 * time.Second)
		if j := broker.Job(running.ID); j.State != "cancelled" || j.Reason != "grant_revoked" || j.ObservationID != "" {
			t.Errorf("running job %+v", j)
		}
		if n := len(w.Observations()); n != 0 {
			t.Errorf("%d observations from a revoked grant", n)
		}
		if e := w.Events("receiver.fault", "observation.recorded"); len(e) != 0 {
			t.Errorf("a stop is not a fault and not evidence: %+v", e)
		}
		testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		if n := len(w.Events("grant.revoked")); n != 1 {
			t.Errorf("%d grant.revoked events, want 1", n)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("the receiver ran %d times, want 1", n)
		}
	})
}

func TestF_ReceiverThatIgnoresTheStop(t *testing.T) {
	world(t, func(w *testkit.World) {
		stubborn(w, time.Minute)
		broker, _, g, running, _ := twoJobs(w)
		defer w.Stop()
		w.Rx.Took = time.Second
		testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		next := w.Owner().Submit("scan-next", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 600})
		w.Rx.Script(nil)
		w.Sleep(6 * time.Second)
		if j := broker.Job(running.ID); j.State != "cancelled" {
			t.Errorf("job %+v", j)
		}
		if r := w.Status().Receiver; r.State != "error" || r.Reason != "unresponsive" {
			t.Errorf("receiver %+v", r)
		}
		w.Sleep(3 * time.Minute)
		if j := w.Owner().Job(next.ID); j.State != "succeeded" || w.Rx.Peak() != 1 {
			t.Errorf("next job %+v, %d at once", j, w.Rx.Peak())
		}
		if n := len(w.Observations()); n != 1 {
			t.Errorf("%d observations, want only the next one", n)
		}
	})
}

func TestF_ExpiryLetsTheRunningJobFinish(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Rx.Took = 20 * time.Second
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		req := testkit.ForRun("run-1", "submit")
		req.TTL = 10
		agent := w.As(broker.Mint("mint-run-1", req).Token)
		running, queued := agent.Submit("scan-0001", fm), agent.Submit("scan-0002", fm)
		w.Sleep(10 * time.Second)
		agent.Refused(401, "unauthenticated", "POST", "/v1/jobs", "scan-0003", fm)
		if j := broker.Job(queued.ID); j.State != "cancelled" || j.Reason != "grant_expired" {
			t.Errorf("queued job %+v", j)
		}
		w.Sleep(11 * time.Second)
		if j := broker.Job(running.ID); j.State != "succeeded" {
			t.Errorf("running job %+v", j)
		}
	})
}

func TestF_ClockStepsNeverLengthenAGrant(t *testing.T) {
	for name, back := range map[string]func(w *testkit.World){
		"while running":  func(w *testkit.World) { w.StepClock(-24 * time.Hour); w.Sleep(11 * time.Second) },
		"across restart": func(w *testkit.World) { w.Stop(); w.StepClock(-24 * time.Hour); w.Start() },
	} {
		t.Run(name, func(t *testing.T) {
			world(t, func(w *testkit.World) {
				w.Start()
				defer func() { w.Stop() }()
				_, broker := w.Broker("mycelis")
				short, long := testkit.ForRun("run-1", "observe"), testkit.ForRun("run-2", "observe")
				short.TTL, long.TTL = 60, 600
				expired, alive := w.As(broker.Mint("mint-run-1", short).Token), w.As(broker.Mint("mint-run-2", long).Token)
				w.Sleep(2 * time.Minute)
				back(w)
				expired.Refused(401, "unauthenticated", "GET", "/v1/station", "", nil)
				testkit.Want[any](alive, 200, "GET", "/v1/station", "", nil)
				w.Sleep(9 * time.Minute)
				alive.Refused(401, "unauthenticated", "GET", "/v1/station", "", nil)
			})
		})
	}
}

func TestF_CancelIsNarrowAndHarmlessToRepeat(t *testing.T) {
	world(t, func(w *testkit.World) {
		broker, agent, _, running, queued := twoJobs(w)
		defer w.Stop()
		peer := w.As(broker.Mint("mint-peer", testkit.ForRun("run-1", "cancel", "observe")).Token)
		peer.Job(queued.ID) // The same run may look, but the job is not its own.
		peer.Refused(403, "forbidden", "POST", "/v1/jobs/"+queued.ID+"/cancel", "", nil)
		stranger := w.As(broker.Mint("mint-other", testkit.ForRun("run-2", "cancel", "observe")).Token)
		stranger.Refused(404, "not_found", "POST", "/v1/jobs/"+queued.ID+"/cancel", "", nil)

		for range 2 {
			if j := testkit.Want[testkit.Job](agent, 200, "POST", "/v1/jobs/"+queued.ID+"/cancel", "", nil); j.State != "cancelled" || j.Reason != "cancel_requested" {
				t.Errorf("queued job %+v", j)
			}
		}
		if j := testkit.Want[testkit.Job](broker, 200, "POST", "/v1/jobs/"+running.ID+"/cancel", "", nil); j.State != "stopping" {
			t.Errorf("running job %+v", j)
		}
		w.Sleep(time.Second)
		if j := agent.Job(running.ID); j.State != "cancelled" {
			t.Errorf("running job %+v", j)
		}
		done := agent.Submit("scan-0003", fm)
		w.Sleep(21 * time.Second)
		agent.Refused(409, "invalid_state", "POST", "/v1/jobs/"+done.ID+"/cancel", "", nil)
	})
}

func TestF_ShutdownWhileStopping(t *testing.T) {
	world(t, func(w *testkit.World) {
		stubborn(w, 3*time.Second)
		broker, _, g, running, _ := twoJobs(w)
		w.Rx.Took = 0
		testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		w.PowerLoss() // The frozen disk says "stopping".
		w.Start()
		defer w.Stop()
		if j := w.Owner().Job(running.ID); j.State != "interrupted" || j.ObservationID != "" {
			t.Errorf("job %+v", j)
		}
	})
}
