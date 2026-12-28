package scenario

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const weatherHz = 162_550_000

// header is a message for two counties that holds for 45 minutes, issued at the given time.
func header(event string, at time.Time) string {
	at = at.UTC()
	return fmt.Sprintf("ZCZC-WXR-%s-006037-706111+0045-%03d%s-KLOX/NWS-", event, at.YearDay(), at.Format("1504"))
}

// storm sends a test after two seconds, and a warning after five of which the third copy corrects
// the first, and which ends at the ninth.
func storm(w *testkit.World) func(int) ([]evidence.HeardAlert, bool) {
	return func(second int) ([]evidence.HeardAlert, bool) {
		at := w.Rx.Now()
		wrong := strings.Replace(header("SVR", at), "006037", "006039", 1)
		switch second {
		case 2:
			return []evidence.HeardAlert{{Number: 1, Header: header("RWT", at), Copies: 3, Confirmed: true, Ended: true}}, true
		case 5:
			return []evidence.HeardAlert{{Number: 2, Header: wrong, Copies: 1}}, true
		case 7:
			return []evidence.HeardAlert{{Number: 2, Header: header("SVR", at), Copies: 3, Confirmed: true}}, true
		case 9:
			return []evidence.HeardAlert{{Number: 2, Ended: true}}, true
		}
		return nil, true
	}
}

// AV. A warning that comes while someone listens is in the record as text.
func TestAV_ARecordKeepsTheWarning(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Warns = storm(w)
		w.Start()
		defer w.Stop()
		j := w.Owner().Submit("listen-01", tune(weatherHz, 12))
		w.Sleep(20 * time.Second)
		calls := len(w.Rx.Calls())
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+w.Owner().Job(j.ID).ObservationID, nil)
		if o.Alerts == nil || len(*o.Alerts) != 2 {
			t.Fatalf("alerts %+v", o.Alerts)
		}
		test, a := (*o.Alerts)[0], (*o.Alerts)[1]
		if test.Kind != "test" || test.Title != "Required Weekly Test" || test.Ended == nil {
			t.Errorf("the test %+v", test)
		}
		if a.Event != "SVR" || a.Title != "Severe Thunderstorm Warning" || a.Kind != "warning" || a.SentBy != "WXR" || a.Sender != "National Weather Service" || a.Station != "KLOX/NWS" || a.Copies != 3 || !a.Confirmed {
			t.Errorf("the warning %+v", a)
		}
		if len(a.Areas) != 2 || a.Areas[0].Title != "Los Angeles, California" || a.Areas[1].Title != "Southwest of Ventura, California" {
			t.Errorf("areas %+v", a.Areas)
		}
		if a.Until.Sub(a.Issued) != 45*time.Minute || a.Received.Before(o.StartedAt) || a.Ended == nil || a.Ended.Sub(a.Received) != 4*time.Second {
			t.Errorf("issued %v until %v, received %v, ended %v", a.Issued, a.Until, a.Received, a.Ended)
		}
		if !slices.Contains(o.Holds, "alerts") || !strings.Contains(o.Description, "Severe Thunderstorm Warning") {
			t.Errorf("holds %v: %s", o.Holds, o.Description)
		}
		h := highlights(w, o.ID)
		if x := h.find("alert"); x == nil || x.Weight != "look" || x.Basis != "sender_said" || !strings.Contains(x.Plain, "Los Angeles, California") {
			t.Errorf("highlight %+v", x)
		}
		if x := h.find("alert_test"); x == nil || x.Weight == "look" || !strings.Contains(x.Plain, "Nothing is happening") {
			t.Errorf("highlight of the test %+v", x)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading it made %d receiver calls", n-calls)
		}
	})
}

// None was sent, and nobody listened, are two answers.
func TestAV_NoWarningIsNotTheSameAsNobodyListened(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Warns = func(int) ([]evidence.HeardAlert, bool) { return nil, true }
		w.Start()
		defer w.Stop()
		w.Owner().Submit("listen-01", tune(weatherHz, 5))
		w.Sleep(10 * time.Second)
		w.Rx.Warns = nil // As on FM radio.
		w.Owner().Submit("listen-02", tune(90_300_000, 5))
		w.Sleep(10 * time.Second)
		w.Rx.Warns = storm(w)
		w.Owner().Submit("listen-03", tune(weatherHz, 5))
		w.Sleep(10 * time.Second)
		all := w.Records()
		some, never, none := all[0], all[1], all[2]
		if none.Alerts == nil || len(*none.Alerts) != 0 || slices.Contains(none.Holds, "alerts") || !strings.Contains(none.Description, "No warning") {
			t.Errorf("none was sent: %+v, %s", none.Alerts, none.Description)
		}
		if never.Alerts != nil || strings.Contains(never.Description, "warning") {
			t.Errorf("nobody listened: %+v, %s", never.Alerts, never.Description)
		}
		found := testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations?holds=alerts", nil).Observations
		if len(found) != 1 || found[0].ID != some.ID {
			t.Errorf("records with one: %+v", found)
		}
	})
}

func TestAV_ALiveWarningIsShownAtOnce(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Warns = storm(w)
		w.Start()
		defer w.Stop()
		live := tune(weatherHz, 0)
		live.Live = true
		for _, keep := range []bool{false, true} {
			j := w.Owner().Submit(fmt.Sprintf("listen-live-%v", keep), live)
			w.Sleep(100 * time.Millisecond)
			watch := w.Owner().Watch(j.ID)
			w.Sleep(6 * time.Second)
			all := watch.Messages("status")
			if a := all[len(all)-1].Alerts; a == nil || len(*a) != 2 || (*a)[1].Confirmed || (*a)[1].Copies != 1 {
				t.Errorf("after one copy %+v", a)
			}
			w.Sleep(6 * time.Second)
			all = watch.Messages("status")
			if a := all[len(all)-1].Alerts; a == nil || len(*a) != 2 || !(*a)[1].Confirmed || (*a)[1].Areas[0].Title != "Los Angeles, California" {
				t.Errorf("after three copies %+v", a)
			}
			end := map[bool]string{false: "/cancel", true: "/finish"}[keep]
			testkit.Want[any](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+end, "", nil)
			w.Sleep(3 * time.Second)
			watch.Leave()
		}
		if o := w.Records(); len(o) != 1 || o[0].Alerts == nil || len(*o[0].Alerts) != 2 || o[0].Playback.Available {
			t.Errorf("records %+v", o)
		}
	})
}

// Whoever sends without end cannot fill the journal.
func TestAV_WarningsAreBounded(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Warns = func(n int) ([]evidence.HeardAlert, bool) {
			return []evidence.HeardAlert{{Number: n, Header: header("RWT", w.Rx.Now()), Copies: 3, Confirmed: true}}, true
		}
		w.Start()
		defer w.Stop()
		live := tune(weatherHz, 0)
		live.Live = true
		j := w.Owner().Submit("listen-live", live)
		w.Sleep(100 * time.Millisecond)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(110 * time.Second)
		testkit.Want[any](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+"/finish", "", nil)
		w.Sleep(3 * time.Second)
		watch.Leave()
		o := w.Records()[0]
		if a := *o.Alerts; len(a) != 100 || a[0].Received.Sub(o.StartedAt) != 11*time.Second {
			t.Errorf("%d kept, the first of %v", len(a), a[0].Received)
		}
	})
}

func TestAV_AgentsReadIt(t *testing.T) {
	quietWith(t, func(w *testkit.World) { radio(w); w.Rx.Warns = storm(w) }, func(t *testing.T, w *testkit.World) {
		w.Owner().Submit("listen-01", tune(weatherHz, 12))
		w.Sleep(20 * time.Second)
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		list := testkit.Use[struct {
			Observations []struct {
				Alerts []struct {
					Title, Kind string
					Areas       []string
					Confirmed   bool
				}
			}
		}](agent, "aetherrf_read_observations", args{"holds": "alerts"})
		if len(list.Observations) != 1 || len(list.Observations[0].Alerts) != 2 {
			t.Fatalf("list %+v", list)
		}
		if a := list.Observations[0].Alerts[1]; a.Title != "Severe Thunderstorm Warning" || a.Kind != "warning" || a.Areas[0] != "Los Angeles, California" || !a.Confirmed {
			t.Errorf("%+v", a)
		}
	})
}
