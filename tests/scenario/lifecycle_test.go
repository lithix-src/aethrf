package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestLifecycle_OneStationPerDataDirectory(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		if st, err := w.Open(); err == nil {
			_ = st.Close()
			t.Fatal("a second station opened the same data directory")
		}
	})
}

func TestLifecycle_ClockStepForwardIsAGap(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(31 * time.Second)
		w.StepClock(time.Hour) // The host was suspended, or NTP set the clock.
		w.Sleep(20 * time.Second)
		wantSegments(t, w.Window(boot.Add(5*time.Second), w.Now()),
			seg{"idle", "", 25 * time.Second},
			seg{"station_offline", "time_discontinuity", time.Hour + 10*time.Second},
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 6 * time.Second})
		if m := w.Events("duty.slots_missed"); len(m) != 1 || !contains(m[0].Data, `"reason":"station_offline"`) {
			t.Errorf("slots missed: %+v", m)
		}
	})
}

func TestLifecycle_ClockStepBackDoesNotStopDuties(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(3*time.Minute + 30*time.Second)
		calls := len(w.Rx.Calls())
		w.StepClock(-24 * time.Hour)
		w.Sleep(2*time.Minute + 30*time.Second)
		if n := len(w.Rx.Calls()) - calls; n < 2 {
			t.Errorf("only %d observations in 150 s after the clock went back", n)
		}
		if n := len(w.Events("clock.regressed")); n != 1 {
			t.Errorf("%d clock.regressed events, want 1", n)
		}
		checkTiling(t, w.Window(w.Now().Add(-time.Hour), w.Now()))
	})
}

func TestLifecycle_BootWithAClockInThePast(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(10 * time.Minute)
		w.Stop()
		w.StepClock(-time.Hour)
		w.Start()
		defer w.Stop()
		w.Sleep(90 * time.Second)
		if n := len(w.Events("clock.regressed")); n != 1 {
			t.Errorf("%d clock.regressed events, want 1", n)
		}
		if n := len(w.Events("coverage.gap")); n != 0 {
			t.Errorf("%d coverage.gap events: the length of the outage is unknown", n)
		}
		if o := w.Observations(); len(o) < 12 {
			t.Errorf("%d observations, want at least 12: the duty stalled", len(o))
		}
	})
}

func TestLifecycle_ConfigChangesKeepHistory(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(10 * time.Second)
		w.Stop()

		w.Cfg.Duties[0].Cadence = 5 * time.Minute
		w.Start()
		w.Sleep(time.Second)
		if n := len(w.Events("duty.updated")); n != 1 {
			t.Errorf("%d duty.updated events, want 1", n)
		}
		w.Stop()

		w.Cfg.Duties[0].ID = "renamed"
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second)
		states := map[string]string{}
		for _, d := range w.Duties() {
			states[d.ID] = d.State
		}
		if states["fm"] != "retired" || states["renamed"] != "active" || len(states) != 2 {
			t.Errorf("duties %v", states)
		}
		if n := len(w.Events("duty.retired")); n != 1 {
			t.Errorf("%d duty.retired events, want 1", n)
		}
		obs := w.Observations()
		if len(obs) != 2 || obs[1].DutyID != "fm" || obs[0].DutyID != "renamed" {
			t.Errorf("observations %+v", obs)
		}
	})
}

func TestLifecycle_NoDutiesIsAValidStation(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(time.Minute)
		wantSegments(t, w.Window(boot, boot.Add(time.Minute)), seg{"idle", "", time.Minute})
		if r := w.Status().Receiver; r.State != "unknown" {
			t.Errorf("receiver is %s before anyone asked it, want unknown", r.State)
		}
	})
}

func TestLifecycle_FailedWriteIsNotASuccess(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second)
		if err := w.SQL(`CREATE TRIGGER broken BEFORE INSERT ON observations BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
			t.Fatal(err)
		}
		w.Sleep(56 * time.Second)
		if j := w.Status().Journal; j.State != "degraded" || j.Detail == "" {
			t.Errorf("journal %+v", j)
		}
		if n := len(w.Observations()); n != 1 {
			t.Errorf("%d observations, want 1", n)
		}
		wantSegments(t, w.Window(boot, boot.Add(66*time.Second)),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 61 * time.Second})
		if err := w.SQL(`DROP TRIGGER broken`); err != nil {
			t.Fatal(err)
		}
		w.Sleep(time.Minute)
		if j := w.Status().Journal; j.State != "ok" {
			t.Errorf("journal %+v", j)
		}
		if n := len(w.Observations()); n != 2 {
			t.Errorf("%d observations, want 2", n)
		}
	})
}
