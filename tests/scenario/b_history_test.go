package scenario

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func contains(raw json.RawMessage, sub string) bool {
	var b bytes.Buffer
	_ = json.Compact(&b, raw)
	return strings.Contains(b.String(), sub)
}

func TestB_HistoricalQueryNeverActuates(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		w.Sleep(90 * time.Second) // Observed at 0:00 and 1:00.
		w.Rx.Fail(evidence.HardwareFault, evidence.ReasonUSBDisconnected)
		w.Sleep(60 * time.Second) // Fails at 2:00.
		w.Rx.Script(nil)
		w.Sleep(60 * time.Second) // Recovers at 3:00.
		w.Stop()                  // 3:30.
		w.Sleep(5 * time.Minute)
		w.Start() // 8:30, observes at once.
		defer w.Stop()
		w.Sleep(10 * time.Second)

		calls := len(w.Rx.Calls())
		disk := journalBytes(t, w)

		c := w.Window(boot.Add(90*time.Second), boot.Add(9*time.Minute))
		wantSegments(t, c,
			seg{"idle", "", 30 * time.Second},
			seg{"hardware_fault", "usb_disconnected", time.Minute},
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 25 * time.Second},
			seg{"station_offline", "planned_shutdown", 5 * time.Minute},
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 5 * time.Second},
			seg{"no_record", "future", 20 * time.Second})

		q := url.Values{"from": {testkit.Stamp(boot.Add(30 * time.Second))}, "to": {testkit.Stamp(boot.Add(4 * time.Minute))}}
		past := testkit.Get[struct{ Observations []testkit.Observation }](w, "/v1/observations", q).Observations
		if len(past) != 2 {
			t.Fatalf("got %d past observations, want 2", len(past))
		}
		if past[0].ID != c.Segments[2].ObservationID {
			t.Errorf("coverage names %s, list has %s", c.Segments[2].ObservationID, past[0].ID)
		}
		spec := testkit.Get[struct {
			BinCount int `json:"bin_count"`
			Data     string
		}](w, "/v1/observations/"+past[0].ID+"/spectrum", nil)
		data, err := base64.StdEncoding.DecodeString(spec.Data)
		if err != nil || len(data) != 200 || spec.BinCount != 200 || data[100] != 120 || data[0] != 20 {
			t.Errorf("spectrum did not survive: %d bins, %v", len(data), err)
		}
		one := testkit.Get[testkit.Observation](w, "/v1/observations/"+past[0].ID, nil)
		if one != past[0] {
			t.Errorf("single read differs: %+v", one)
		}
		w.Events()
		w.Jobs()
		w.Duties()
		w.Status()

		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading history used the receiver %d times", n-calls)
		}
		if !bytes.Equal(disk, journalBytes(t, w)) {
			t.Error("reading history wrote to the journal")
		}
	})
}

func journalBytes(t testing.TB, w *testkit.World) []byte {
	t.Helper()
	var all []byte
	for _, suffix := range []string{"", "-wal"} {
		b, err := os.ReadFile(w.JournalPath() + suffix)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, b...)
	}
	return all
}

func TestB_TimeBeforeTheStationExistedIsNotIdle(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Second)
		wantSegments(t, w.Window(boot.Add(-time.Hour), boot.Add(10*time.Second)),
			seg{"no_record", "before_first_start", time.Hour},
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 5 * time.Second})
	})
}

func TestB_DutyFilterCountsOnlyThatDuty(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = append(w.Cfg.Duties, w.Cfg.Duties[0])
		w.Cfg.Duties[1].ID = "second"
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(20 * time.Second)
		q := url.Values{"from": {testkit.Stamp(boot)}, "to": {testkit.Stamp(boot.Add(20 * time.Second))}, "duty_id": {"second"}}
		wantSegments(t, testkit.Get[testkit.Coverage](w, "/v1/coverage", q),
			seg{"idle", "", 5 * time.Second}, seg{"observed", "", 5 * time.Second}, seg{"idle", "", 10 * time.Second})
	})
}

func TestB_PagesAreCompleteAndDoNotRepeat(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(6*time.Minute + 10*time.Second)
		seen := map[string]bool{}
		var last time.Time
		q := url.Values{"limit": {"3"}}
		for pages := 1; ; pages++ {
			p := testkit.Get[struct {
				Observations  []testkit.Observation
				NextPageToken string `json:"next_page_token"`
			}](w, "/v1/observations", q)
			for _, o := range p.Observations {
				if seen[o.ID] || !last.IsZero() && o.StartedAt.After(last) {
					t.Errorf("observation %s repeated or out of order", o.ID)
				}
				seen[o.ID], last = true, o.StartedAt
			}
			if p.NextPageToken == "" {
				if pages != 3 || len(seen) != 7 {
					t.Errorf("%d pages with %d observations, want 3 with 7", pages, len(seen))
				}
				return
			}
			q.Set("page_token", p.NextPageToken)
		}
	})
}

func TestB_RetentionNeverTurnsIntoIdle(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Heartbeat = 5 * time.Minute
		w.Cfg.Duties[0].Cadence = 10 * time.Minute
		w.Cfg.Retention.Spectra = 2 * time.Hour
		w.Cfg.Retention.Observations = 4 * time.Hour
		w.Cfg.Retention.Events = 3 * time.Hour
		boot := w.Now()
		w.Start()
		defer w.Stop()
		w.Sleep(6*time.Hour + time.Minute)

		var available, expired int
		for _, o := range w.Observations() {
			switch o.SpectrumState {
			case "available":
				available++
			case "expired":
				expired++
				code, _ := w.Do("GET", "/v1/observations/"+o.ID+"/spectrum", nil)
				if code != 410 {
					t.Fatalf("expired spectrum answers %d, want 410", code)
				}
			}
		}
		if available != 13 || expired != 12 {
			t.Errorf("%d spectra available and %d expired, want 13 and 12", available, expired)
		}
		wantSegments(t, w.Window(boot, boot.Add(2*time.Hour+5*time.Second)),
			seg{"no_record", "retention_expired", 2 * time.Hour}, seg{"observed", "", 5 * time.Second})
		if n := len(w.Events("retention.pruned")); n == 0 {
			t.Error("retention removed records without an event")
		}
	})
}

// The same questions from an analyst who logs in over the network and may only look.
func TestB_AnalystWithAnObserveOnlyLogin(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Start()
		defer w.Stop()
		analyst := w.As(w.Enroll("analyst", "standalone", []string{"observe"}, nil).Secret)
		w.Sleep(30 * time.Second)
		calls, before := len(w.Rx.Calls()), len(w.Events())
		window := "/v1/coverage?from=" + testkit.Stamp(boot) + "&to=" + testkit.Stamp(w.Now())
		wantSegments(t, testkit.Want[testkit.Coverage](analyst, 200, "GET", window, "", nil),
			seg{"observed", "", 5 * time.Second}, seg{"idle", "", 25 * time.Second})
		o := testkit.Want[struct{ Observations []testkit.Observation }](analyst, 200, "GET", "/v1/observations", "", nil).Observations
		if len(o) != 1 {
			t.Fatalf("%d observations, want 1", len(o))
		}
		testkit.Want[any](analyst, 200, "GET", "/v1/observations/"+o[0].ID+"/spectrum", "", nil)
		testkit.Want[any](analyst, 200, "GET", "/v1/events", "", nil)
		analyst.Refused(403, "forbidden", "POST", "/v1/jobs", "scan-0001", fm)
		if len(w.Rx.Calls()) != calls || len(w.Events()) != before {
			t.Error("reading used the receiver or wrote an event")
		}
	})
}
