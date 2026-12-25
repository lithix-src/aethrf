package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

var live = testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60, Live: true}

func finish(t *testing.T, c testkit.Caller, id string) testkit.Job {
	t.Helper()
	return testkit.Want[testkit.Job](c, 200, "POST", "/v1/jobs/"+id+"/finish", "", nil)
}

// K. Someone goes live, watches for as long as they like, and ends it with one click.
func TestK_LiveRunsUntilItIsFinished(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second) // The duty's first run is over.
		began := w.Now()
		j := w.Owner().Submit("live-0001", live)
		if !j.Live {
			t.Errorf("job %+v does not say that it is live", j)
		}
		w.Sleep(time.Second)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(3 * time.Minute)
		if got := w.Owner().Job(j.ID); got.State != "running" || watch.Status != 200 {
			t.Fatalf("after three minutes: %+v, stream %d", got, watch.Status)
		}
		if m := watch.Messages(""); m[0].Type != "status" || m[0].EndsAt.Sub(began) < time.Hour-time.Second {
			t.Errorf("first message %+v", m[0])
		}
		if n := len(watch.Messages("spectrum")); n < 600 {
			t.Errorf("%d spectra in three minutes", n)
		}
		if n := len(w.Rx.Calls()); n != 2 || w.Rx.Peak() != 1 {
			t.Errorf("%d calls, %d at once: a duty must wait", n, w.Rx.Peak())
		}
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" || j.Reason != "live_finished" || !watch.Ended() {
			t.Errorf("finished job %+v", j)
		}
		end := watch.Messages("end")
		if len(end) != 1 || end[0].State != "succeeded" || end[0].ObservationID != j.ObservationID || j.ObservationID == "" {
			t.Errorf("end %+v", end)
		}
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if o.Capture != "live" || o.Averaged < 700 || o.EndedAt.Sub(o.StartedAt) < 3*time.Minute {
			t.Errorf("observation %+v", o)
		}
		w.Sleep(10 * time.Second)
		if missed := w.Events("duty.slots_missed"); len(missed) != 1 || len(w.Rx.Calls()) != 3 {
			t.Errorf("missed %+v after %d calls", missed, len(w.Rx.Calls()))
		}
		// Finishing twice does no harm; nor does it revive anything.
		w.Owner().Refused(409, "invalid_state", "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Owner().Refused(409, "invalid_state", "GET", "/v1/jobs/"+j.ID+"/live", "", nil)
	})
}

func TestK_ForgottenSessionEndsByItself(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		never := w.Owner().Submit("live-0001", live)
		w.Sleep(29 * time.Second)
		if j := w.Owner().Job(never.ID); j.State != "running" {
			t.Errorf("before anyone could watch: %+v", j)
		}
		w.Sleep(2 * time.Second)
		if j := w.Owner().Job(never.ID); j.State != "succeeded" || j.Reason != "live_unattended" {
			t.Errorf("never watched: %+v", j)
		}

		closed := w.Owner().Submit("live-0002", live)
		w.Sleep(time.Second)
		watch, second := w.Owner().Watch(closed.ID), w.Owner().Watch(closed.ID)
		w.Sleep(2 * time.Minute)
		watch.Leave()
		w.Sleep(time.Minute) // The second page is still open.
		if j := w.Owner().Job(closed.ID); j.State != "running" {
			t.Errorf("still watched: %+v", j)
		}
		second.Leave()
		w.Sleep(19 * time.Second)
		again := w.Owner().Watch(closed.ID) // A reload of the page.
		w.Sleep(30 * time.Second)
		if j := w.Owner().Job(closed.ID); j.State != "running" {
			t.Errorf("watched again: %+v", j)
		}
		again.Leave()
		w.Sleep(21 * time.Second)
		if j := w.Owner().Job(closed.ID); j.State != "succeeded" || j.Reason != "live_unattended" || j.ObservationID == "" {
			t.Errorf("page closed: %+v", j)
		}
	})
}

func TestK_LiveHasALimit(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Cfg.Live.MaxSession = nil, 5*time.Minute
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("live-0001", live)
		w.Sleep(time.Second)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(5 * time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" || j.Reason != "live_time_limit" || !watch.Ended() {
			t.Errorf("job %+v", j)
		}
		c := testkit.Get[struct{ Live map[string]int }](w, "/v1/admin/configuration", nil)
		if c.Live["max_session_seconds"] != 300 || c.Live["unattended_seconds"] != 20 {
			t.Errorf("configuration %+v", c)
		}
	})
}

// Finish keeps, cancel discards, and the emergency stop needs nobody's cooperation.
func TestK_StoppingDiscards(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		for i, stop := range []string{"/v1/jobs/%s/cancel", stopPath} {
			j := w.Owner().Submit("live-000"+string(rune('1'+i)), live)
			w.Sleep(time.Second)
			watch := w.Owner().Watch(j.ID)
			w.Sleep(5 * time.Second)
			path := stop
			if i == 0 {
				path = "/v1/jobs/" + j.ID + "/cancel"
			}
			testkit.Want[any](w.Owner(), 200, "POST", path, "", nil)
			w.Sleep(time.Second)
			if j = w.Owner().Job(j.ID); j.State != "cancelled" || !watch.Ended() {
				t.Errorf("%s: %+v", stop, j)
			}
			if end := watch.Messages("end"); len(end) != 1 || end[0].State != "cancelled" {
				t.Errorf("%s: end %+v", stop, end)
			}
		}
		if n := len(w.Observations()); n != 0 {
			t.Errorf("%d observations were kept", n)
		}
	})
}

func TestK_AgentsNeedPermissionToGoLive(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("broker")
		plain := w.As(broker.Mint("mint-plain", testkit.ForRun("run-1", "observe", "submit", "cancel")).Token)
		plain.Refused(403, "forbidden", "POST", "/v1/jobs", "live-0001", live)

		r := testkit.ForRun("run-2", "observe", "submit", "live")
		r.TTL = 120
		g := broker.Mint("mint-trusted", r)
		agent := w.As(g.Token)
		j := agent.Submit("live-0001", live)
		w.Sleep(time.Second)
		watch := agent.Watch(j.ID)
		plain.Refused(404, "not_found", "GET", "/v1/jobs/"+j.ID+"/live", "", nil)
		plain.Refused(403, "forbidden", "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Sleep(2 * time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" || j.Reason != "grant_expired" || !watch.Ended() {
			t.Errorf("after the grant expired: %+v", j)
		}

		g = broker.Mint("mint-revoked", testkit.ForRun("run-3", "observe", "submit", "live"))
		j = w.As(g.Token).Submit("live-0001", live)
		w.Sleep(time.Second)
		watch = w.As(g.Token).Watch(j.ID)
		w.Sleep(time.Second)
		testkit.Want[any](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		w.Sleep(2 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "cancelled" || !watch.Ended() {
			t.Errorf("after revocation: %+v", j)
		}
	})
}

// Someone who may see the work of others can watch it, but does not keep it going.
func TestK_OnlyItsOwnerKeepsASessionAlive(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		c := w.Enroll("alone", "standalone", testkit.AllScopes, []string{"fm_baseline"})
		j := w.As(c.Secret).Submit("live-0001", live)
		w.Sleep(time.Second)
		auditor := w.As(w.Enroll("auditor", "standalone", []string{"observe", "audit"}, nil).Secret)
		watch := auditor.Watch(j.ID)
		w.Sleep(35 * time.Second)
		if j = w.Owner().Job(j.ID); j.Reason != "live_unattended" || len(watch.Messages("spectrum")) == 0 {
			t.Errorf("job %+v", j)
		}
	})
}

func TestK_ShutdownKeepsWhatWasSeen(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		j := w.Owner().Submit("live-0001", live)
		w.Sleep(time.Second)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(10 * time.Second)
		w.Stop()
		if !watch.Ended() {
			t.Error("the stream is still open")
		}
		w.Start()
		defer w.Stop()
		if j = w.Owner().Job(j.ID); j.State != "succeeded" || j.Reason != "station_stopping" || len(w.Observations()) != 1 {
			t.Errorf("job %+v", j)
		}
	})
}

func TestK_UnpluggedWhileLive(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		j := w.Owner().Submit("live-0001", live)
		w.Sleep(time.Second)
		if j = w.Owner().Job(j.ID); j.State != "failed" || j.Reason != "usb_disconnected" || len(w.Observations()) != 0 {
			t.Errorf("job %+v", j)
		}
		if s := w.Status(); s.Receiver.State != "error" {
			t.Errorf("receiver %+v", s.Receiver)
		}
	})
}

// Finish means nothing to a scan, which ends by itself.
func TestK_OnlyLiveSessionsCanBeFinished(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Rx.Took = nil, 20*time.Second
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("scan-0001", fm)
		w.Sleep(time.Second)
		w.Owner().Refused(409, "invalid_state", "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Owner().Refused(409, "invalid_state", "GET", "/v1/jobs/"+j.ID+"/live", "", nil)
		waiting := w.Owner().Submit("live-0001", live)
		w.Owner().Refused(409, "invalid_state", "GET", "/v1/jobs/"+waiting.ID+"/live", "", nil)
		// One that has not begun has nothing to keep.
		if got := finish(t, w.Owner(), waiting.ID); got.State != "cancelled" {
			t.Errorf("finished while waiting: %+v", got)
		}
	})
}
