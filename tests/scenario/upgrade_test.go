package scenario

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// A journal written by work package 1 opens, keeps its history and accepts jobs.
func TestJournal_UpgradesFromTheFirstSchema(t *testing.T) {
	schema, err := os.ReadFile(filepath.Join(testkit.Root(), "internal/journal/migrations/0001_core.sql"))
	if err != nil {
		t.Fatal(err)
	}
	world(t, func(w *testkit.World) {
		if err := os.MkdirAll(filepath.Dir(w.JournalPath()), 0o750); err != nil {
			t.Fatal(err)
		}
		at := w.Now().Add(-time.Hour).UnixMilli()
		if err := w.SQL(string(schema)); err != nil {
			t.Fatal(err)
		}
		err := w.SQL(`PRAGMA user_version = 1;
			INSERT INTO station_meta VALUES ('mode', 'hackrf'), ('journal_id', 'old');
			INSERT INTO station_sessions (started_at, last_seen_at, version) VALUES (?1, ?1, 'wp1');
			INSERT INTO jobs (id, kind, state, duty_id, profile_id, requested_at, started_at) VALUES ('job_old', 'standing_duty', 'running', 'fm', 'fm_baseline', ?1, ?1);
			INSERT INTO events (type, occurred_at, data) VALUES ('station.started', ?1, '{}')`, at)
		if err != nil {
			t.Fatal(err)
		}
		w.Start()
		defer w.Stop()
		if j := w.Owner().Job("job_old"); j.State != "interrupted" {
			t.Errorf("old job %+v", j)
		}
		if e := w.Events(); e[0].Cursor != "evt_old_1" {
			t.Errorf("first event %+v", e[0])
		}
		j := w.Owner().Submit("scan-0001", fm)
		w.Sleep(20 * time.Second)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Errorf("new job %+v", j)
		}
	})
}
