package scenario

import (
	"net/url"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BE. Joining never makes a duty wait longer that waits already.
func TestBE_AWaitingDutyStartsNoLater(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Duties = []config.Duty{{ID: "fm", ProfileID: "fm_baseline", Cadence: time.Minute}}
		w.Start()
		defer w.Stop()
		w.Sleep(50 * time.Second)
		one := w.Owner().Submit("listen-0001", tune(94_900_000, 30)) // Until 1:20. The duty waits from 1:00.
		w.Sleep(12 * time.Second)
		short, long, open := w.Owner().Submit("listen-0002", tune(95_700_000, 10)), w.Owner().Submit("listen-0003", tune(96_500_000, 30)), w.Owner().Submit("hear-00004", hearLive(96_100_000))
		w.Sleep(time.Second)
		running(t, w, one, short)
		for _, j := range []testkit.Job{long, open} {
			if got := w.Owner().Job(j.ID); got.State != "queued" {
				t.Errorf("%+v holds the duty up", got)
			}
		}
		w.Sleep(20 * time.Second)
		calls := w.Rx.Calls()
		if got := calls[len(calls)-1]; len(calls) != 4 || got.ProfileID != "fm_baseline" || got.At.Sub(calls[1].At) > 31*time.Second {
			t.Errorf("the duty did not run right after the first broadcast: %+v", calls)
		}
	})
}

// BE. A reception ends when the first session would have ended at the latest, however many join.
func TestBE_JoiningDoesNotProlongIt(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Limits.Own = map[limits.Name]int64{limits.LiveSession: 600}
		w.Start()
		defer w.Stop()
		began := w.Now()
		one := w.Owner().Submit("hear-0001", hearLive(94_900_000))
		follow(w, w.Owner(), one.ID)
		w.Sleep(5 * time.Minute)
		two := w.Owner().Submit("hear-0002", hearLive(95_700_000))
		s := follow(w, w.Owner(), two.ID)
		if got := s.Messages("status")[0].EndsAt.Sub(began).Round(time.Second); got != 10*time.Minute {
			t.Errorf("the second one ends after %s", got)
		}
		w.Sleep(4*time.Minute + 30*time.Second)
		late := w.Owner().Submit("hear-0003", hearLive(96_500_000)) // Half a minute is not worth it.
		w.Sleep(10 * time.Second)
		if j := w.Owner().Job(late.ID); j.State != "queued" {
			t.Errorf("the late one is %s", j.State)
		}
		if got := together(w.Owner(), "frequency_hz=96500000").Broadcasts[0]; got.Fits || got.Reason != "ends_soon" {
			t.Errorf("it says %+v", got)
		}
		w.Sleep(30 * time.Second)
		for _, j := range []testkit.Job{one, two} {
			if got := w.Owner().Job(j.ID); got.State != "succeeded" || got.Reason != "live_time_limit" {
				t.Errorf("job %+v", got)
			}
		}
		running(t, w, late)
	})
}

// BE. Broadcasts of different callers share a radio, and neither sees nor stops the other.
func TestBE_CallersStayApart(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		client := func(name string) (testkit.Client, testkit.Caller) {
			c := w.Enroll(name, "standalone", testkit.AllScopes, []string{"listen"})
			return c, w.As(c.Secret)
		}
		_, ann := client("ann")
		second, ben := client("ben")
		one := ann.Submit("hear-0001", hearLive(94_900_000))
		follow(w, ann, one.ID)
		two := ben.Submit("hear-0002", hearLive(95_700_000))
		follow(w, ben, two.ID)
		w.Sleep(5 * time.Second)
		running(t, w, one, two)
		see := func(c testkit.Caller) *testkit.Receiving {
			return testkit.Want[struct{ Receivers []testkit.RadioState }](c, 200, "GET", "/v1/receivers", "", nil).Receivers[0].Receiving
		}
		if r := see(ann); r.Broadcasts != 2 || len(r.Jobs) != 1 || r.Jobs[0].JobID != one.ID {
			t.Errorf("ann sees %+v", r)
		}
		if r := see(ben); r.Broadcasts != 2 || len(r.Jobs) != 1 || r.Jobs[0].JobID != two.ID {
			t.Errorf("ben sees %+v", r)
		}
		for _, what := range []string{"cancel", "finish"} {
			ann.Refused(404, "not_found", "POST", "/v1/jobs/"+two.ID+"/"+what, "", nil)
		}
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/admin/clients/"+second.ID+"/revoke", "", nil)
		w.Sleep(2 * time.Second)
		running(t, w, one)
		if j := w.Owner().Job(two.ID); j.State != "cancelled" || j.Reason != "client_revoked" || j.ObservationID != "" {
			t.Errorf("the revoked one: %+v", j)
		}
		if rx := w.Radios()[0]; rx.StopRequested || rx.ActiveJobID != one.ID {
			t.Errorf("radio %+v", rx)
		}
	})
}

// BE. The emergency stop ends all of them.
func TestBE_TheEmergencyStopEndsAll(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		one, two := w.Owner().Submit("hear-0001", hearLive(94_900_000)), w.Owner().Submit("hear-0002", hearLive(95_700_000))
		follow(w, w.Owner(), one.ID)
		follow(w, w.Owner(), two.ID)
		w.Sleep(5 * time.Second)
		if got := together(w.Owner(), "frequency_hz=95300000").Broadcasts[0]; !got.Fits || !got.Joins {
			t.Errorf("before: %+v", got)
		}
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/admin/emergency-stop", "", nil)
		w.Sleep(time.Second)
		for _, j := range []testkit.Job{one, two} {
			if got := w.Owner().Job(j.ID); got.State != "cancelled" || got.Reason != "emergency_stop" {
				t.Errorf("job %+v", got)
			}
		}
		if len(w.Records()) != 0 || w.Radios()[0].Receiving != nil {
			t.Error("something was kept")
		}
		if got := together(w.Owner(), "frequency_hz=95300000").Broadcasts[0]; got.Fits || got.Reason != "emergency_stop" {
			t.Errorf("afterwards: %+v", got)
		}
	})
}

// BE. An unplugged radio is one fault, whatever it was receiving.
func TestBE_AFaultIsReportedOnce(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		defer w.Stop()
		began := w.Now()
		w.Rx.Unplug(20 * time.Second)
		one := w.Owner().Submit("hear-0001", hearLive(94_900_000))
		follow(w, w.Owner(), one.ID)
		w.Sleep(10 * time.Second)
		two := w.Owner().Submit("hear-0002", hearLive(95_700_000))
		follow(w, w.Owner(), two.ID)
		w.Sleep(15 * time.Second)
		for _, j := range []testkit.Job{one, two} {
			if got := w.Owner().Job(j.ID); got.State != "failed" || got.Reason != evidence.ReasonUSBDisconnected {
				t.Errorf("job %+v", got)
			}
		}
		if n := len(w.Events("receiver.fault")); n != 1 {
			t.Errorf("%d faults", n)
		}
		faults := 0
		for _, s := range testkit.Get[testkit.Coverage](w, "/v1/coverage", url.Values{"from": {testkit.Stamp(began)}, "to": {testkit.Stamp(w.Now())}}).Segments {
			if s.State == "hardware_fault" {
				faults++
				if s.From.Sub(began) > time.Second {
					t.Errorf("the gap begins at %s, and the radio was in use since %s", s.From, began)
				}
			}
		}
		if faults != 1 {
			t.Errorf("%d gaps", faults)
		}
	})
}

// BE. If only one of them cannot go on, the radio is not blamed, and the others play.
func TestBE_OneCanFailAlone(t *testing.T) {
	world(t, func(w *testkit.World) {
		television(w)
		w.Start()
		defer w.Stop()
		one := w.Owner().Submit("watch-0001", watch(539_000_000, 0, 3))
		follow(w, w.Owner(), one.ID)
		w.Sleep(5 * time.Second)
		w.Rx.FailAlone(evidence.ReceiverUnavailable, evidence.ReasonAdapterError)
		two := w.Owner().Submit("watch-0002", watch(539_000_000, 0, 4))
		w.Sleep(2 * time.Second)
		if j := w.Owner().Job(two.ID); j.State != "failed" || j.Reason != evidence.ReasonAdapterError {
			t.Errorf("job %+v", j)
		}
		running(t, w, one)
		if n := len(w.Events("receiver.fault")); n != 0 || w.Radios()[0].State == "unavailable" {
			t.Errorf("%d faults, radio %+v", n, w.Radios()[0])
		}
	})
}

// BE. Losing power interrupts all of them, and nothing of them is kept.
func TestBE_PowerLoss(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		one, two := w.Owner().Submit("hear-0001", hearLive(94_900_000)), w.Owner().Submit("hear-0002", hearLive(95_700_000))
		follow(w, w.Owner(), one.ID)
		follow(w, w.Owner(), two.ID)
		w.Sleep(5 * time.Second)
		running(t, w, one, two)
		w.PowerLoss()
		w.Start()
		defer w.Stop()
		for _, j := range []testkit.Job{one, two} {
			if got := w.Owner().Job(j.ID); got.State != "interrupted" || got.ObservationID != "" {
				t.Errorf("job %+v", got)
			}
		}
	})
}

// BE. A planned stop keeps what each of them has.
func TestBE_StoppingTheStationKeepsAll(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Start()
		one, two := w.Owner().Submit("hear-0001", hearLive(94_900_000)), w.Owner().Submit("hear-0002", hearLive(95_700_000))
		w.Sleep(5 * time.Second)
		w.Stop()
		w.Start()
		defer w.Stop()
		for _, j := range []testkit.Job{one, two} {
			if got := w.Owner().Job(j.ID); got.State != "succeeded" || got.Reason != "station_stopping" || got.ObservationID == "" {
				t.Errorf("job %+v", got)
			}
		}
	})
}

// BE. Each broadcast takes one of the decoders that the owner allows, and a lower limit ends none that plays.
func TestBE_TheOwnerDecidesHowMany(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Cfg.Limits.Own = map[limits.Name]int64{limits.Decoders: 2}
		w.Start()
		defer w.Stop()
		var jobs []testkit.Job
		for i, hz := range []int64{94_900_000, 95_700_000, 96_500_000} {
			j := w.Owner().Submit("hear-000"+string(rune('1'+i)), hearLive(hz))
			if i < 2 {
				follow(w, w.Owner(), j.ID)
			}
			jobs = append(jobs, j)
		}
		w.Sleep(5 * time.Second)
		running(t, w, jobs[0], jobs[1])
		if j := w.Owner().Job(jobs[2].ID); j.State != "queued" {
			t.Errorf("the third is %s", j.State)
		}
		got := together(w.Owner(), "frequency_hz=96500000")
		if b := got.Broadcasts[0]; got.All || b.Reason != "decoders_at_once" || got.Decoders.Limit != 2 || got.Decoders.InUse != 2 {
			t.Errorf("it says %+v", got)
		}
		setLimits(w.Owner(), "normal", map[string]int64{"decoders_at_once": 1})
		w.Sleep(5 * time.Second)
		running(t, w, jobs[0], jobs[1])
		setLimits(w.Owner(), "normal", map[string]int64{"decoders_at_once": 3})
		w.Sleep(2 * time.Second)
		if j := w.Owner().Job(jobs[2].ID); j.StartedAt.IsZero() {
			t.Error("the third did not start when there was room")
		}
	})
}
