package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const stopPath = "/v1/admin/emergency-stop"

func TestHold_EmergencyStop(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Rx.Took = 20 * time.Second
		w.Start()
		defer func() { w.Stop() }()
		waiting := w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 3600})
		brief := w.Owner().Submit("scan-0002", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(5 * time.Second)
		for range 2 {
			if s := testkit.Want[testkit.StationStatus](w.Owner(), 200, "POST", stopPath, "", nil); s.Hold == nil {
				t.Error("the station does not say that it is held")
			}
		}
		w.Sleep(time.Second)
		if j := w.Jobs(); j[len(j)-1].State != "cancelled" || j[len(j)-1].Reason != "emergency_stop" {
			t.Errorf("duty job %+v", j[len(j)-1])
		}
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "scan-0003", fm); p.Reason != "emergency_stop" {
			t.Errorf("declined because of %q", p.Reason)
		}
		w.Sleep(2 * time.Minute)
		w.Stop()
		w.Start() // The hold outlives the process.
		w.Sleep(2 * time.Minute)
		if n := len(w.Rx.Calls()); n != 1 || w.Status().Hold == nil {
			t.Fatalf("%d receiver calls while held, status %+v", n, w.Status())
		}
		if j := w.Owner().Job(brief.ID); j.State != "expired" {
			t.Errorf("brief job %+v", j)
		}

		for range 2 {
			if s := testkit.Want[testkit.StationStatus](w.Owner(), 200, "DELETE", stopPath, "", nil); s.Hold != nil {
				t.Error("still held after the release")
			}
		}
		w.Sleep(41 * time.Second)
		if j := w.Owner().Job(waiting.ID); j.State != "succeeded" {
			t.Errorf("waiting job %+v", j)
		}
		m := w.Events("duty.slots_missed")
		if len(m) != 1 || !contains(m[0].Data, `"emergency_stop"`) {
			t.Errorf("slots missed %+v", m)
		}
		if h, r := w.Events("station.held"), w.Events("station.released"); len(h) != 1 || len(r) != 1 {
			t.Errorf("%d held and %d released events, want one each", len(h), len(r))
		}
	})
}

func TestHold_StopsTheReceiverEvenIfTheDiskFails(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Rx.Took = 20 * time.Second
		w.Start()
		defer w.Stop()
		w.Sleep(time.Second)
		if err := w.SQL(`CREATE TRIGGER broken BEFORE INSERT ON events BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
		w.Owner().Refused(500, "internal", "POST", stopPath, "", nil)
		w.Sleep(3 * time.Minute)
		if n := len(w.Rx.Calls()); n != 1 || w.Status().Hold == nil || w.Status().Receiver.ActiveJobID != "" {
			t.Errorf("%d receiver calls, status %+v", n, w.Status())
		}
		if err := w.SQL(`DROP TRIGGER broken`); err != nil {
			t.Fatal(err)
		}
		if n := len(w.Observations()); n != 0 {
			t.Errorf("%d observations after the stop", n)
		}
	})
}

func TestAdmin_DutiesOverTheAPI(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("extra"))
		w.Start()
		defer func() { w.Stop() }()
		body := func(profile string, cadence float64) map[string]any {
			return map[string]any{"profile_id": profile, "cadence_seconds": cadence}
		}
		o := w.Owner()
		d := testkit.Want[testkit.Duty](o, 200, "PUT", "/v1/admin/duties/night", "", body("extra", 60))
		if d.Source != "api" || d.State != "active" {
			t.Errorf("duty %+v", d)
		}
		o.Refused(409, "invalid_state", "PUT", "/v1/admin/duties/fm", "", body("extra", 60))
		o.Refused(409, "invalid_state", "DELETE", "/v1/admin/duties/fm", "", nil)
		o.Refused(404, "not_found", "DELETE", "/v1/admin/duties/none", "", nil)
		o.Refused(400, "invalid_parameter", "PUT", "/v1/admin/duties/night", "", body("none", 60))
		o.Refused(400, "invalid_parameter", "PUT", "/v1/admin/duties/night", "", body("extra", 29)) // max_duration is 30 s.
		count := func() (n int) {
			for _, c := range w.Rx.Calls() {
				if c.ProfileID == "extra" {
					n++
				}
			}
			return n
		}
		w.Sleep(70 * time.Second)
		if n := count(); n != 2 {
			t.Errorf("the new duty ran %d times in 70 s, want 2", n)
		}
		w.Stop()
		w.Start()
		w.Sleep(time.Minute)
		if n := count(); n != 3 {
			t.Errorf("the duty ran %d times, want 3: it must survive a restart", n)
		}
		if code, _ := o.Call("DELETE", "/v1/admin/duties/night", "", nil); code != 204 {
			t.Errorf("delete answered %d", code)
		}
		w.Sleep(2 * time.Minute)
		if n := count(); n != 3 {
			t.Errorf("a retired duty ran")
		}

		testkit.Want[testkit.Duty](o, 200, "PUT", "/v1/admin/duties/night", "", body("extra", 60))
		w.Stop()
		w.Cfg.Profiles = w.Cfg.Profiles[:1] // The owner removes the recipe it needs.
		w.Start()
		for _, d := range w.Duties() {
			if d.ID == "night" && d.State != "retired" {
				t.Errorf("duty without a profile: %+v", d)
			}
		}
	})
}

func TestAdmin_RetentionLatestChangeWins(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		type policy struct {
			Spectra      int64 `json:"spectra_seconds"`
			Observations int64 `json:"observations_seconds"`
			Events       int64 `json:"events_seconds"`
		}
		get := func() policy { return testkit.Want[policy](w.Owner(), 200, "GET", "/v1/admin/retention", "", nil) }
		short := policy{60, 300, 3600}
		w.Sleep(20 * time.Minute)
		testkit.Want[policy](w.Owner(), 200, "PUT", "/v1/admin/retention", "", short)
		w.Owner().Refused(400, "invalid_parameter", "PUT", "/v1/admin/retention", "", policy{600, 300, 3600})
		w.Sleep(41 * time.Minute) // Cleanup runs on the hour.
		if n := len(w.Observations()); n > 8 {
			t.Errorf("%d observations kept, want about 5 minutes of them", n)
		}
		w.Stop()
		w.Start()
		if p := get(); p != short {
			t.Errorf("after a restart %+v", p)
		}
		w.Stop()
		w.Cfg.Retention.Events = 48 * time.Hour
		w.Start()
		if p := get(); p.Events != 48*3600 || p.Spectra != 30*24*3600 {
			t.Errorf("after the owner edited the config %+v", p)
		}
	})
}

func TestQueue_ConfigChangesWhileWaiting(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("extra"))
		w.Start()
		defer func() { w.Stop() }()
		j := w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "extra", StartWithin: 600})
		w.Stop()
		w.Cfg.Profiles = w.Cfg.Profiles[:1]
		w.Start()
		w.Sleep(time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "cancelled" || j.Reason != "profile_unavailable" {
			t.Errorf("job %+v", j)
		}
	})
}
