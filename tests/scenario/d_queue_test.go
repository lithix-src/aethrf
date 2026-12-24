package scenario

import (
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestD_DutyAndTwoAgentsShareTheReceiver(t *testing.T) {
	var first []string
	for range 3 {
		world(t, func(w *testkit.World) {
			w.Rx.Took = 20 * time.Second
			w.Start() // The duty holds the receiver from 0 s to 20 s, and is due again at 60 s.
			defer w.Stop()
			_, broker := w.Broker("mycelis")
			a := w.As(broker.Mint("mint-aaaa", testkit.ForRun("a", "submit", "observe")).Token)
			b := w.As(broker.Mint("mint-bbbb", testkit.ForRun("b", "submit", "observe")).Token)
			w.Sleep(time.Second)
			name := map[string]string{
				a.Submit("scan-a-01", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 100}).ID: "a1",
				b.Submit("scan-b-01", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 100}).ID: "b1",
				a.Submit("scan-a-02", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 100}).ID: "a2",
			}
			late := b.Submit("scan-b-02", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 30})
			w.Sleep(119 * time.Second)

			var order []string
			for _, c := range w.Rx.Calls() {
				order = append(order, name[c.JobID])
			}
			if first == nil {
				first = order
			}
			if !slices.Equal(order, first) {
				t.Errorf("order changed between runs: %v, then %v", first, order)
			}
			if w.Rx.Peak() != 1 {
				t.Errorf("%d observations ran at once", w.Rx.Peak())
			}
			if j := b.Job(late.ID); j.State != "expired" || j.Reason != "start_deadline_passed" || !j.EndedAt.Equal(j.RequestedAt.Add(30*time.Second)) {
				t.Errorf("late job %+v", j)
			}
			if n := len(w.Observations()); n != 5 {
				t.Errorf("%d observations, want 5: something was preempted", n)
			}
		})
	}
	// a2 has waited since 1 s and the duty only since 60 s, so a2 goes first at 60 s.
	if want := []string{"", "a1", "b1", "a2", "", ""}; !slices.Equal(first, want) {
		t.Errorf("order %q, want %q", first, want)
	}
}

func TestD_SlotsLostToAJobAreReported(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = []config.Duty{{ID: "quick", ProfileID: "fm_baseline", Cadence: 30 * time.Second}}
		w.Start()
		defer w.Stop()
		w.Sleep(20 * time.Second)
		w.Rx.Took = 29 * time.Second
		w.Owner().Submit("scan-0001", fm)
		w.Owner().Submit("scan-0002", fm)
		w.Sleep(60 * time.Second) // Jobs hold the receiver from 20 s to 78 s, over the slots at 30 and 60.
		m := w.Events("duty.slots_missed")
		if len(m) != 1 || m[0].DutyID != "quick" || !contains(m[0].Data, `"count":1`) || !contains(m[0].Data, `"receiver_busy"`) {
			t.Errorf("slots missed %+v", m)
		}
	})
}

func TestD_NowOrNotAtAll(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		now := testkit.Scan{ProfileID: "fm_baseline", StartWithin: 0}
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "scan-0001", now); p.Reason != "receiver_busy" {
			t.Errorf("declined because of %q", p.Reason)
		}
		w.Sleep(10 * time.Second)
		// The key belongs to the answer it got. A new intention needs a new key.
		w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "scan-0001", now)
		j := w.Owner().Submit("scan-0002", now)
		w.Sleep(6 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Errorf("job %+v", j)
		}
		if n := len(testkit.Want[struct{ Jobs []testkit.Job }](w.Owner(), 200, "GET", "/v1/jobs?state=declined", "", nil).Jobs); n != 1 {
			t.Errorf("%d declined jobs on record, want 1", n)
		}
	})
}

func TestD_TheQueueIsBounded(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start() // The duty holds the receiver.
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		req := testkit.ForRun("greedy", "submit")
		req.MaxJobs = 100
		greedy := w.As(broker.Mint("mint-greedy", req).Token)
		for i := range 16 {
			greedy.Submit("scan-00"+string(rune('a'+i)), testkit.Scan{ProfileID: "fm_baseline", StartWithin: 3600})
		}
		if p := greedy.Refused(422, "declined", "POST", "/v1/jobs", "scan-over", fm); p.Reason != "queue_full" {
			t.Errorf("declined because of %q", p.Reason)
		}
		w.Owner().Submit("scan-owner", fm) // One caller cannot shut out the others.
	})
}

func TestD_FailedJobSaysWhy(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		w.Rx.Fail("hardware_fault", "usb_disconnected")
		j := w.Owner().Submit("scan-0001", fm)
		w.Sleep(time.Second)
		if j = w.Owner().Job(j.ID); j.State != "failed" || j.Reason != "usb_disconnected" {
			t.Errorf("job %+v", j)
		}
		if e := w.Events("job.queued", "job.failed", "receiver.fault"); len(e) != 3 || e[1].JobID != j.ID {
			t.Errorf("events %+v", e)
		}
	})
}
