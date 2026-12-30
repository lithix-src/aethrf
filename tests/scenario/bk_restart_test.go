package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func restart(radio string) string { return "/v1/admin/receivers/" + radio + "/restart" }

type restarted struct {
	CameBack bool `json:"came_back"`
	Reason   string
	Detail   string
}

// BK. Only that board restarts, what waits goes on afterwards, and the event names who did it.
func TestBK_RestartsOneBoard(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		w.Rx.Restarts = 5 * time.Second
		manager := w.Enroll("manager", "standalone", []string{"manage", "submit"}, []string{fm.ProfileID})
		began := time.Now()
		answer := make(chan restarted, 1)
		go func() { answer <- testkit.Want[restarted](w.As(manager.Secret), 200, "POST", restart("main"), "", nil) }()
		w.Sleep(time.Second)
		job := w.Owner().Submit("scan-0001", on("main"))
		w.Owner().Refused(409, "invalid_state", "POST", restart("main"), "", nil)
		w.Sleep(time.Second)
		if j := w.Owner().Job(job.ID); j.State != "queued" {
			t.Errorf("the job is %s while the board restarts", j.State)
		}
		if a := <-answer; !a.CameBack || a.Reason != "" {
			t.Errorf("answer %+v", a)
		}
		if took := time.Since(began); took < 5*time.Second || took > 6*time.Second {
			t.Errorf("it took %v", took)
		}
		w.Sleep(10 * time.Second)
		if j := w.Owner().Job(job.ID); j.State != "succeeded" {
			t.Errorf("the job is %s afterwards", j.State)
		}
		if n, m := len(w.Rx.Restarted()), len(attic.Restarted()); n != 1 || m != 0 || w.Rx.Restarted()[0] != testkit.Serial {
			t.Errorf("main restarted %v, attic %d times", w.Rx.Restarted(), m)
		}
		e := w.Events("receiver.restarted")
		if len(e) != 1 || e[0].ClientID != manager.ID || eventData(t, e[0])["receiver_id"] != "main" {
			t.Errorf("events %+v", e)
		}
	})
}

// BK. The answer says that the board did not come back, and what to do.
func TestBK_DoesNotComeBack(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		w.Rx.Restarts = time.Minute
		began := time.Now()
		a := testkit.Want[restarted](w.Owner(), 200, "POST", restart("main"), "", nil)
		if a.CameBack || a.Reason != evidence.ReasonDeviceNotFound || a.Detail == "" {
			t.Errorf("answer %+v", a)
		}
		if took := time.Since(began); took > 16*time.Second {
			t.Errorf("it took %v", took)
		}
		w.Owner().Submit("scan-0001", on("main"))
		w.Sleep(10 * time.Second)
		if n := len(filtered(w, "main")); n != 2 {
			t.Errorf("%d records of main, want one before and one after", n)
		}
	})
}

// BK. Nothing that works is disturbed, and what cannot be restarted says so.
func TestBK_Refused(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		owner := w.Owner()
		refused := func(radio string) {
			t.Helper()
			owner.Refused(409, "invalid_state", "POST", restart(radio), "", nil)
		}
		owner.Refused(404, "not_found", "POST", restart("roof"), "", nil)
		job := owner.Submit("scan-0001", on("attic"))
		w.Sleep(time.Second)
		refused("attic")
		w.Sleep(20 * time.Second)
		if j := owner.Job(job.ID); j.State != "succeeded" {
			t.Errorf("the job that was running is %s", j.State)
		}
		w.Host.PlugRTLSDR("00000007")
		testkit.Want[any](owner, 200, "PUT", "/v1/admin/receivers/shelf", "", map[string]any{"kind": "rtlsdr", "serial": "00000007", "name": "Shelf"})
		refused("shelf")
		testkit.Want[any](owner, 200, "POST", "/v1/admin/emergency-stop", "", nil)
		refused("main")
		testkit.Want[any](owner, 200, "DELETE", "/v1/admin/emergency-stop", "", nil)
		if n := len(w.Rx.Restarted()) + len(attic.Restarted()); n != 0 {
			t.Errorf("%d restarts", n)
		}
		if e := w.Events("receiver.restarted"); len(e) != 0 {
			t.Errorf("events %+v", e)
		}
	})
}

// BK. Before a board has worked nobody knows which one is meant.
func TestBK_UnknownBoard(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		w.Owner().Refused(409, "invalid_state", "POST", restart("main"), "", nil)
	})
}
