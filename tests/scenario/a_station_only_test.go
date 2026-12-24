// Package scenario proves the acceptance scenarios in docs/specs/SCENARIOS.md. The
// time in these tests is synthetic, except in crash_test.go.
package scenario

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func world(t *testing.T, f func(w *testkit.World)) {
	t.Helper()
	testkit.Validator(t) // Build outside the bubble: it is shared between tests.
	synctest.Test(t, func(t *testing.T) { f(testkit.NewWorld(t)) })
}

type seg struct {
	state, reason string
	dur           time.Duration
}

func wantSegments(t testing.TB, c testkit.Coverage, want ...seg) {
	t.Helper()
	checkTiling(t, c)
	ok := len(c.Segments) == len(want)
	for i := 0; ok && i < len(want); i++ {
		s := c.Segments[i]
		ok = s.State == want[i].state && s.Reason == want[i].reason && s.To.Sub(s.From) == want[i].dur
	}
	if !ok {
		for _, s := range c.Segments {
			t.Logf("got  %-20s %-24s %v", s.State, s.Reason, s.To.Sub(s.From))
		}
		for _, s := range want {
			t.Logf("want %-20s %-24s %v", s.state, s.reason, s.dur)
		}
		t.Fatal("coverage differs")
	}
}

func checkTiling(t testing.TB, c testkit.Coverage) {
	t.Helper()
	at := c.From
	totals := map[string]int64{}
	for _, s := range c.Segments {
		if !s.From.Equal(at) || !s.To.After(s.From) {
			t.Fatalf("segment %v..%v does not continue from %v", s.From, s.To, at)
		}
		at = s.To
		totals[s.State] += s.To.Sub(s.From).Milliseconds()
	}
	if !at.Equal(c.To) {
		t.Fatalf("segments end at %v, window ends at %v", at, c.To)
	}
	for state, ms := range totals {
		if c.TotalsMS[state] != ms {
			t.Fatalf("total for %s is %d, segments add up to %d", state, c.TotalsMS[state], ms)
		}
	}
}

func TestA_ColdStartObservesOnItsOwn(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(2*time.Minute + 30*time.Second)

		obs := w.Observations()
		if len(obs) != 3 {
			t.Fatalf("got %d observations, want 3", len(obs))
		}
		o := obs[2]
		if o.StationID != "test-station" || o.HardwareSerial != testkit.Serial || o.Mode != "hackrf" ||
			o.Profile.ID != "fm_baseline" || o.DutyID != "fm" || o.ConfigSource != "profile_default" ||
			o.SpectrumState != "available" || !o.StartedAt.Equal(boot) || !o.EndedAt.Equal(boot.Add(5*time.Second)) {
			t.Errorf("incomplete provenance: %+v", o)
		}
		if g := o.AppliedGains; g.LNA != 16 || g.VGA != 20 || g.Amp || g.BiasTee {
			t.Errorf("applied gains %+v", g)
		}
		wantSegments(t, w.Window(boot, boot.Add(2*time.Minute)),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 55 * time.Second},
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 55 * time.Second})
		if d := w.Duties()[0]; d.Freshness != "fresh" || !d.NextDueAt.Equal(boot.Add(3*time.Minute)) {
			t.Errorf("duty %+v", d)
		}
	})
}

func TestA_PowerLossMidObservation(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		w.Sleep(2*time.Minute + 2*time.Second) // The third observation is in flight.
		if id := w.Status().Receiver.ActiveJobID; id == "" {
			t.Fatal("no active job; the test is not cutting power mid-observation")
		}
		before := w.Observations()
		w.PowerLoss()
		w.Sleep(10 * time.Minute)
		resumed := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(6 * time.Second)

		jobs := w.Jobs()
		if len(jobs) != 4 {
			t.Fatalf("got %d jobs, want 4", len(jobs))
		}
		cut := jobs[1]
		if cut.State != "interrupted" || cut.Reason != "unclean_shutdown" || cut.ObservationID != "" {
			t.Errorf("interrupted job: %+v", cut)
		}
		lastProof := boot.Add(2 * time.Minute)
		if !cut.EndedAt.Equal(lastProof) {
			t.Errorf("job ended at %v, want the last proof of life %v", cut.EndedAt, lastProof)
		}
		if jobs[0].State != "succeeded" || !jobs[0].StartedAt.Equal(resumed) {
			t.Errorf("duty did not resume at once: %+v", jobs[0])
		}
		after := w.Observations()
		if len(after) != len(before)+1 || after[1] != before[0] || after[2] != before[1] {
			t.Errorf("earlier evidence changed:\n%+v\n%+v", before, after)
		}
		wantSegments(t, w.Window(boot.Add(time.Minute), resumed.Add(5*time.Second)),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 55 * time.Second},
			seg{"station_offline", "unclean_shutdown", resumed.Sub(lastProof)},
			seg{"observed", "", 5 * time.Second})

		if n := len(w.Events("station.started")); n != 2 {
			t.Errorf("%d station.started events, want 2", n)
		}
		if n := len(w.Events("job.interrupted")); n != 1 {
			t.Errorf("%d job.interrupted events, want 1", n)
		}
		if n := len(w.Events("coverage.gap")); n != 1 {
			t.Errorf("%d coverage.gap events, want 1", n)
		}
		missed := w.Events("duty.slots_missed")
		if len(missed) != 1 || !contains(missed[0].Data, `"count":9`) || !contains(missed[0].Data, `"reason":"station_offline"`) {
			t.Errorf("slots missed: %+v", missed)
		}
	})
}

func TestA_CleanRestartKeepsTheSchedule(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		w.Sleep(20 * time.Second)
		w.Stop()
		w.Sleep(10 * time.Second)
		w.Start()
		defer w.Stop()
		w.Sleep(35 * time.Second)

		if n := len(w.Rx.Calls()); n != 2 {
			t.Errorf("receiver ran %d times, want 2: a restart must not add a run", n)
		}
		if n := len(w.Events("duty.slots_missed")); n != 0 {
			t.Errorf("%d duty.slots_missed events, want 0", n)
		}
		wantSegments(t, w.Window(boot, boot.Add(time.Minute)),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 15 * time.Second},
			seg{"station_offline", "planned_shutdown", 10 * time.Second}, seg{"idle", "", 30 * time.Second})
	})
}

func TestA_ShutdownMidObservationKeepsNoPartialEvidence(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(2 * time.Second)
		w.Stop()
		w.Sleep(time.Second)
		w.Start()
		defer w.Stop()

		jobs := w.Jobs()
		if len(jobs) != 1 || jobs[0].State != "interrupted" || jobs[0].Reason != "planned_shutdown" {
			t.Errorf("jobs %+v", jobs)
		}
		if n := len(w.Observations()); n != 0 {
			t.Errorf("%d observations, want 0", n)
		}
	})
}
