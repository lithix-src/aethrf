package scenario

import (
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	atticBoard = "00000000000000000000000000000a11"
	thirdBoard = "00000000000000000000000000000a33"
)

// twoRadios starts a station without duties whose first radio has worked and whose second one,
// attic, is registered and has not.
func twoRadios(t *testing.T, f func(w *testkit.World, attic *testkit.Receiver)) {
	t.Helper()
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		attic := w.Host.Plug(atticBoard)
		w.Start()
		defer func() { w.Stop() }()
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		w.Register("attic", atticBoard, "In the attic")
		f(w, attic)
	})
}

func on(radio string) testkit.Scan { s := fm; s.ReceiverID = radio; return s }

func eventData(t *testing.T, e testkit.Event) map[string]any {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal(e.Data, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func filtered(w *testkit.World, radio string) []testkit.Observation {
	return testkit.Get[struct{ Observations []testkit.Observation }](w, "/v1/observations", url.Values{"receiver_id": {radio}}).Observations
}

// AI. Two radios work side by side, and each record says which one made it.
func TestAI_TwoRadiosWorkAtTheSameTime(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		attic.Took = 6 * time.Second // So main is free first.
		one, two, three := w.Owner().Submit("scan-0001", fm), w.Owner().Submit("scan-0002", fm), w.Owner().Submit("scan-0003", fm)
		w.Sleep(time.Second)
		all := w.Radios()
		if len(all) != 2 || all[0].ID != "main" || all[1].ID != "attic" || all[1].Name != "In the attic" || all[1].Serial != atticBoard {
			t.Fatalf("radios %+v", all)
		}
		if all[0].ActiveJobID != one.ID || all[1].ActiveJobID != two.ID {
			t.Errorf("main does %q and attic %q, want %s and %s", all[0].ActiveJobID, all[1].ActiveJobID, one.ID, two.ID)
		}
		if s := w.Status().Receiver; s.ActiveJobID != one.ID {
			t.Errorf("GET /v1/station is about main, and shows %+v", s)
		}
		if j := w.Owner().Job(three.ID); j.State != "queued" || j.ReceiverID != "" {
			t.Errorf("the third job: %+v", j)
		}
		w.Sleep(20 * time.Second)
		for id, want := range map[string]struct{ radio, serial string }{
			one.ID: {"main", testkit.Serial}, two.ID: {"attic", atticBoard}, three.ID: {"main", testkit.Serial},
		} {
			j := w.Owner().Job(id)
			o := testkit.Get[testkit.Observation](w, "/v1/observations/"+j.ObservationID, nil)
			if j.State != "succeeded" || j.ReceiverID != want.radio || o.ReceiverID != want.radio || o.ReceiverKind != "hackrf" || o.HardwareSerial != want.serial {
				t.Errorf("want %+v, got job %+v and record %+v", want, j, o)
			}
		}
		if w.Rx.Peak() != 1 || attic.Peak() != 1 {
			t.Errorf("one radio did %d and the other %d things at once", w.Rx.Peak(), attic.Peak())
		}
		if c := attic.Calls(); len(c) != 1 || c[0].Expected != atticBoard {
			t.Errorf("attic was asked for %+v", c)
		}
		if got := filtered(w, "attic"); len(got) != 1 || got[0].JobID != two.ID {
			t.Errorf("records of attic: %+v", got)
		}
	})
}

// AI. Who waits for a busy radio holds up nobody who can use another one.
func TestAI_ABusyRadioHoldsUpNobodyElse(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		w.Rx.Took = 20 * time.Second
		running := w.Owner().Submit("scan-0001", on("main"))
		waits := w.Owner().Submit("scan-0002", on("main"))
		w.Sleep(time.Second)
		now := on("main")
		now.StartWithin = 0
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "scan-0003", now); p.Reason != "receiver_busy" {
			t.Errorf("a job for main now: %+v", p)
		}
		now.ReceiverID = ""
		quick := w.Owner().Submit("scan-0004", now)
		w.Sleep(7 * time.Second)
		if j := w.Owner().Job(quick.ID); j.State != "succeeded" || j.ReceiverID != "attic" {
			t.Errorf("a job that any radio may do: %+v", j)
		}
		if j := w.Owner().Job(waits.ID); j.State != "queued" || j.ReceiverID != "main" {
			t.Errorf("the job that waits for main: %+v", j)
		}
		if j := w.Owner().Job(running.ID); j.State != "running" {
			t.Errorf("the running job: %+v", j)
		}
		w.Sleep(35 * time.Second)
		if j := w.Owner().Job(waits.ID); j.State != "succeeded" || j.ReceiverID != "main" {
			t.Errorf("the job that waited for main: %+v", j)
		}
		if n := len(attic.Calls()); n != 1 {
			t.Errorf("attic was used %d times", n)
		}
	})
}

// AI. A radio gets only what it can do.
func TestAI_ScansGoToARadioThatCanDoThem(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.Radio("listen"))
		attic := w.Host.Plug(atticBoard)
		attic.Deaf = true
		w.Start()
		defer w.Stop()
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		w.Register("attic", atticBoard, "Attic")
		listen := testkit.Scan{ProfileID: "listen", StartWithin: 60, ReceiverID: "attic"}
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "listen-0001", listen); p.Reason != "adapter_unavailable" {
			t.Errorf("listening with a deaf radio: %+v", p)
		}
		w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/jobs", "scan-0001", on("cellar"))
		w.Owner().Submit("scan-0002", on("main"))
		listen.ReceiverID = ""
		j := w.Owner().Submit("listen-0002", listen)
		w.Sleep(2 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "queued" {
			t.Errorf("it must wait for main: %+v", j)
		}
		w.Sleep(time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" || j.ReceiverID != "main" {
			t.Errorf("after main was free: %+v", j)
		}
		if c := w.Radios(); len(c[0].Classes) != 2 || len(c[1].Classes) != 1 {
			t.Errorf("classes %v and %v", c[0].Classes, c[1].Classes)
		}
	})
}

// AI. A baseline comes from one radio, so a duty does not move to another one.
func TestAI_ADutyStaysWithItsRadio(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		owner := w.Owner()
		put := func(id, radio string) testkit.Duty {
			body := map[string]any{"profile_id": "fm_baseline", "cadence_seconds": 60}
			if radio != "" {
				body["receiver_id"] = radio
			}
			return testkit.Want[testkit.Duty](owner, 200, "PUT", "/v1/admin/duties/"+id, "", body)
		}
		w.Rx.Took = 30 * time.Second
		busy := owner.Submit("scan-0001", on("main"))
		w.Sleep(time.Second)
		if d := put("anywhere", ""); d.ReceiverID != "" {
			t.Errorf("duty %+v", d)
		}
		if d := put("upstairs", "attic"); d.ReceiverID != "attic" {
			t.Errorf("duty %+v", d)
		}
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/duties/nowhere", "", map[string]any{"profile_id": "fm_baseline", "cadence_seconds": 60, "receiver_id": "cellar"})
		w.Sleep(10 * time.Second)
		if w.Owner().Job(busy.ID).State != "running" || len(attic.Calls()) != 1 {
			t.Errorf("attic was used %d times while main was busy, want once for its own duty", len(attic.Calls()))
		}
		w.Sleep(5 * time.Minute)
		w.Stop()
		w.Start()
		w.Sleep(2 * time.Minute)
		for _, o := range w.Observations() {
			if want := map[string]string{"anywhere": "main", "upstairs": "attic"}[o.DutyID]; want != "" && o.ReceiverID != want {
				t.Errorf("%s was done by %s", o.DutyID, o.ReceiverID)
			}
		}
		if n := len(filtered(w, "attic")); n < 6 {
			t.Errorf("attic made %d records in 7 minutes", n)
		}
		owner.Refused(409, "invalid_state", "DELETE", "/v1/admin/receivers/attic", "", nil)
	})
}

// AI. A radio that fails changes nothing for the others, and is not hidden behind them.
func TestAI_AFaultBelongsToOneRadio(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		attic.Fail("hardware_fault", "device_not_found")
		from := w.Now()
		w.Owner().Submit("scan-0001", on("attic"))
		w.Sleep(30 * time.Second)
		w.Owner().Submit("scan-0002", on("main"))
		w.Sleep(30 * time.Second)
		if r := w.Radios(); r[0].State != "ok" || r[1].State != "error" || r[1].Reason != "device_not_found" {
			t.Errorf("radios %+v", r)
		}
		if s := w.Status().Receiver.State; s != "ok" {
			t.Errorf("GET /v1/station is about main, and says %s", s)
		}
		attic.Script(nil)
		w.Owner().Submit("scan-0003", on("attic"))
		w.Sleep(30 * time.Second)

		window := func(radio string) testkit.Coverage {
			q := url.Values{"from": {testkit.Stamp(from)}, "to": {testkit.Stamp(from.Add(90 * time.Second))}}
			if radio != "" {
				q.Set("receiver_id", radio)
			}
			return testkit.Get[testkit.Coverage](w, "/v1/coverage", q)
		}
		wantSegments(t, window("main"), seg{"idle", "", 30 * time.Second}, seg{"observed", "", 5 * time.Second}, seg{"idle", "", 55 * time.Second})
		wantSegments(t, window("attic"), seg{"hardware_fault", "device_not_found", time.Minute}, seg{"observed", "", 5 * time.Second}, seg{"idle", "", 25 * time.Second})
		whole := window("")
		wantSegments(t, whole, seg{"hardware_fault", "device_not_found", 30 * time.Second}, seg{"observed", "", 5 * time.Second},
			seg{"hardware_fault", "device_not_found", 25 * time.Second}, seg{"observed", "", 5 * time.Second}, seg{"idle", "", 25 * time.Second})
		for i, want := range []string{"attic", "main", "attic", "attic", ""} {
			if got := whole.Segments[i].ReceiverID; got != want {
				t.Errorf("segment %d is about %q, want %q", i, got, want)
			}
		}
		e := w.Events("receiver.fault", "receiver.recovered")
		if len(e) != 2 || eventData(t, e[0])["receiver_id"] != "attic" || eventData(t, e[1])["receiver_id"] != "attic" {
			t.Errorf("events %+v", e)
		}
	})
}

// AI. The adapter is supposed to use the right board. If it does not, the station must notice.
func TestAI_EvidenceOfAnotherBoardIsRefused(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		attic.Connect(testkit.Serial)
		j := w.Owner().Submit("scan-0001", on("attic"))
		w.Sleep(10 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "failed" || j.Reason != "device_identity_mismatch" {
			t.Errorf("job %+v", j)
		}
		if r := w.Radios(); r[1].Found != testkit.Serial || r[0].State != "ok" {
			t.Errorf("radios %+v", r)
		}
	})
}

// AI. The emergency stop stops every radio, and the end of a permission only its own work.
func TestAI_StoppingAllAndStoppingOne(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		_, broker := w.Broker("broker")
		g := broker.Mint("mint-0001", testkit.ForRun("run-1", "observe", "submit"))
		theirs := w.As(g.Token).Submit("scan-0001", on("attic"))
		mine := w.Owner().Submit("scan-0002", on("main"))
		w.Sleep(time.Second)
		testkit.Want[testkit.Grant](broker, 200, "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		w.Sleep(10 * time.Second)
		if a, b := w.Owner().Job(theirs.ID), w.Owner().Job(mine.ID); a.State != "cancelled" || b.State != "succeeded" {
			t.Errorf("after a revocation: %s and %s", a.State, b.State)
		}

		one, two := w.Owner().Submit("scan-0003", fm), w.Owner().Submit("scan-0004", fm)
		w.Sleep(time.Second)
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/admin/emergency-stop", "", nil)
		w.Sleep(time.Second)
		for _, id := range []string{one.ID, two.ID} {
			if j := w.Owner().Job(id); j.State != "cancelled" || j.Reason != "emergency_stop" {
				t.Errorf("after the emergency stop: %+v", j)
			}
		}
		if r := w.Radios(); r[0].ActiveJobID != "" || r[1].ActiveJobID != "" {
			t.Errorf("still busy: %+v", r)
		}
	})
}

// AI. Two people can watch two live sessions, and each ends without the other.
func TestAI_TwoLiveSessions(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		one, two := w.Owner().Submit("live-0001", live), w.Owner().Submit("live-0002", live)
		a, b := w.Owner().Watch(one.ID), w.Owner().Watch(two.ID)
		w.Sleep(5 * time.Second)
		if len(a.Messages("spectrum")) == 0 || len(b.Messages("spectrum")) == 0 {
			t.Error("one of them shows nothing")
		}
		finish(t, w.Owner(), one.ID)
		w.Sleep(time.Second)
		if j := w.Owner().Job(one.ID); j.State != "succeeded" || !a.Ended() {
			t.Errorf("the finished one: %+v", j)
		}
		if j := w.Owner().Job(two.ID); j.State != "running" || b.Ended() {
			t.Errorf("the other one: %+v", j)
		}
		w.Stop()
		w.Start()
		if j := w.Owner().Job(two.ID); j.State != "succeeded" || j.Reason != "station_stopping" || j.ReceiverID != "attic" {
			t.Errorf("after a shutdown: %+v", j)
		}
	})
}

// AI. Everything that was running when the power failed is named, on every radio.
func TestAI_PowerLossInterruptsBoth(t *testing.T) {
	twoRadios(t, func(w *testkit.World, _ *testkit.Receiver) {
		one, two := w.Owner().Submit("scan-0001", fm), w.Owner().Submit("scan-0002", fm)
		w.Sleep(time.Second)
		w.PowerLoss()
		w.Start()
		for _, id := range []string{one.ID, two.ID} {
			if j := w.Owner().Job(id); j.State != "interrupted" || j.ObservationID != "" {
				t.Errorf("job %+v", j)
			}
		}
		if r := w.Radios(); len(r) != 2 || r[1].ID != "attic" || r[1].Serial != atticBoard {
			t.Errorf("radios after a restart: %+v", r)
		}
	})
}
