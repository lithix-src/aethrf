package scenario

import (
	"net/url"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func after(cursor string) url.Values { return url.Values{"after": {cursor}} }

func TestH_ReplayAcrossRestartsIsExact(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(90 * time.Second)
		cursor := testkit.Get[testkit.EventPage](w, "/v1/events", nil).NextCursor
		w.Sleep(time.Minute)
		w.PowerLoss()
		w.Sleep(time.Minute)
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second)

		all := w.Events()
		var tail []testkit.Event
		for i, e := range all {
			if e.Cursor == cursor {
				tail = all[i+1:]
			}
		}
		if len(tail) < 4 {
			t.Fatalf("only %d events after the cursor", len(tail))
		}
		q := after(cursor)
		q.Set("limit", "2")
		var got []testkit.Event
		for {
			p := testkit.Get[testkit.EventPage](w, "/v1/events", q)
			got = append(got, p.Events...)
			q.Set("after", p.NextCursor)
			if !p.HasMore {
				break
			}
		}
		if len(got) != len(tail) {
			t.Fatalf("replay gave %d events, want %d", len(got), len(tail))
		}
		for i := range got {
			if got[i].Cursor != tail[i].Cursor || got[i].Type != tail[i].Type {
				t.Errorf("event %d is %s, want %s", i, got[i].Type, tail[i].Type)
			}
		}
		end := testkit.Get[testkit.EventPage](w, "/v1/events", q)
		if len(end.Events) != 0 || end.NextCursor != q.Get("after") {
			t.Errorf("an idle poll moved the cursor: %+v", end)
		}
	})
}

func TestH_ExpiredCursorIsAnExplicitGap(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Heartbeat = 5 * time.Minute
		w.Cfg.Duties[0].Cadence = 10 * time.Minute
		w.Cfg.Retention.Events = 2 * time.Hour
		w.Start()
		defer w.Stop()
		w.Sleep(time.Minute)
		first := testkit.Get[testkit.EventPage](w, "/v1/events", nil)
		w.Sleep(5 * time.Hour)

		p := testkit.GetStatus[testkit.Problem](w, 410, "/v1/events", after(first.NextCursor))
		if p.Code != "cursor_expired" || p.MissedEvents < 1 {
			t.Fatalf("problem %+v", p)
		}
		resumed := testkit.Get[testkit.EventPage](w, "/v1/events", after(p.OldestCursor))
		oldest := testkit.Get[testkit.EventPage](w, "/v1/events", nil)
		if len(resumed.Events) == 0 || resumed.Events[0].Cursor != oldest.Events[0].Cursor {
			t.Error("oldest_cursor does not resume at the oldest retained event")
		}
		// The last event that was removed is still a valid position: nothing after it is lost.
		if len(resumed.Events) != len(oldest.Events) {
			t.Errorf("resumed with %d events, want %d", len(resumed.Events), len(oldest.Events))
		}
	})
}

func TestH_CursorFromAnotherJournal(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(10 * time.Second)
		cursor := testkit.Get[testkit.EventPage](w, "/v1/events", nil).NextCursor
		w.Stop()
		w.Cfg.DataDir = t.TempDir() // The disk was replaced.
		w.Start()
		defer w.Stop()
		p := testkit.GetStatus[testkit.Problem](w, 410, "/v1/events", after(cursor))
		if p.Code != "cursor_unknown_journal" || p.OldestCursor == "" || p.MissedEvents != 0 {
			t.Errorf("problem %+v", p)
		}
		testkit.Get[testkit.EventPage](w, "/v1/events", after(p.OldestCursor))
	})
}

func TestIsolation_SimulationNeverMixesWithLive(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		w.Sleep(10 * time.Second)
		w.Stop()
		live := w.JournalPath()

		w.Cfg.Mode, w.Rx.AsMode = evidence.ModeSimulation, evidence.ModeSimulation
		w.Start()
		w.Sleep(10 * time.Second)
		if w.JournalPath() == live {
			t.Fatal("both modes share a journal")
		}
		if obs := w.Observations(); len(obs) != 1 || obs[0].Mode != "simulation" {
			t.Errorf("simulation journal: %+v", obs)
		}
		wantSegments(t, w.Window(boot, boot.Add(20*time.Second)),
			seg{"no_record", "before_first_start", 10 * time.Second},
			seg{"simulation", "", 5 * time.Second}, seg{"idle", "", 5 * time.Second})
		w.Stop()

		w.Cfg.Mode, w.Rx.AsMode = evidence.ModeHackRF, evidence.ModeHackRF
		w.Start()
		defer w.Stop()
		if obs := w.Observations(); len(obs) != 1 || obs[0].Mode != "hackrf" {
			t.Errorf("live journal: %+v", obs)
		}
	})
}

func TestIsolation_StationRefusesAReceiverOfTheOtherMode(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Rx.AsMode = evidence.ModeSimulation
		if st, err := w.Open(); err == nil {
			_ = st.Close()
			t.Fatal("a live station accepted a simulated receiver")
		}
	})
}
