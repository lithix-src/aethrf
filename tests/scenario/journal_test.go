package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestJournal_UsesWALAndFullSync(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		head := make([]byte, 20)
		f, err := os.Open(w.JournalPath())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		if _, err := f.Read(head); err != nil {
			t.Fatal(err)
		}
		// Bytes 18 and 19 of a SQLite header are 2 in WAL mode.
		if head[18] != 2 || head[19] != 2 {
			t.Errorf("journal is not in WAL mode: %v", head[18:20])
		}
	})
}

// The database itself refuses these, whatever the Go code does.
func TestJournal_DatabaseEnforcesTheInvariants(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second)
		for name, c := range map[string]struct{ stmt, want string }{
			"simulated observation in a live journal": {
				`CREATE TEMP TABLE c AS SELECT * FROM observations;
				 UPDATE c SET id = 'obs_x', mode = 'simulation';
				 INSERT INTO observations SELECT * FROM c`, "mode"},
			"simulated coverage in a live journal": {
				`INSERT INTO coverage_intervals (state, started_at, ended_at) VALUES ('simulation', 1, 2)`, "mode"},
			"edited evidence":   {`UPDATE observations SET peak_db = 0`, "immutable"},
			"edited spectrum":   {`UPDATE observation_spectra SET data = x'00'`, "immutable"},
			"edited event":      {`UPDATE events SET type = 'x.y'`, "immutable"},
			"restamped journal": {`UPDATE station_meta SET value = 'simulation' WHERE key = 'mode'`, "immutable"},
		} {
			if err := w.SQL(c.stmt); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: got %v, want an error about %q", name, err, c.want)
			}
		}
	})
}

func TestJournal_RefusesAJournalOfTheOtherMode(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Stop()
		live := filepath.Dir(w.JournalPath())
		w.Cfg.Mode, w.Rx.AsMode = evidence.ModeSimulation, evidence.ModeSimulation
		if err := os.Rename(live, filepath.Dir(w.JournalPath())); err != nil {
			t.Fatal(err)
		}
		if st, err := w.Open(); err == nil {
			_ = st.Close()
			t.Fatal("a live journal opened in simulation mode")
		}
	})
}

func TestJournal_RefusesANewerSchema(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Stop()
		if err := w.SQL(`PRAGMA user_version = 999`); err != nil {
			t.Fatal(err)
		}
		if st, err := w.Open(); err == nil {
			_ = st.Close()
			t.Fatal("opened a journal from a newer version")
		}
	})
}
