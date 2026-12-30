package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type situationItem struct {
	Topic, State, Title, Detail string

	ObservationID string `json:"observation_id"`
}

type situation struct {
	Summary   string
	Simulated bool
	Items     []situationItem
}

func situationNow(w *testkit.World) situation { return testkit.Get[situation](w, "/v1/situation", nil) }

func (s situation) of(t *testing.T, topic string) situationItem {
	t.Helper()
	for _, one := range s.Items {
		if one.Topic == topic {
			return one
		}
	}
	t.Fatalf("no %s in %+v", topic, s)
	return situationItem{}
}

func (s situation) is(t *testing.T, topic, state string, words ...string) situationItem {
	t.Helper()
	one := s.of(t, topic)
	if one.State != state || one.Title == "" || one.Detail == "" {
		t.Errorf("%s is not %s: %+v", topic, state, one)
	}
	for _, w := range words {
		if !strings.Contains(one.Title+" "+one.Detail, w) {
			t.Errorf("%s does not say %q: %+v", topic, w, one)
		}
	}
	return one
}

// BN. Where nobody looked, the board says so and never that all is well.
func TestBN_NobodyLookedIsNotGood(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		s := situationNow(w)
		if len(s.Items) != 5 || s.Simulated {
			t.Fatalf("%+v", s)
		}
		s.is(t, "warnings", "unknown", "Nobody")
		s.is(t, "usual_signals", "unknown")
		s.is(t, "movement", "unknown", "Nobody")
		s.is(t, "outages", "good")
		if !strings.Contains(s.Summary, "not known") || strings.Contains(s.Summary, "all is well") {
			t.Errorf("summary %q", s.Summary)
		}
		if len(w.Rx.Calls()) != 0 {
			t.Error("the receiver was used")
		}
	})
}

// BN. The board has what the records say: a warning, a test that is none, and who is near.
func TestBN_WarningsAndMovement(t *testing.T) {
	world(t, func(w *testkit.World) {
		radio(w)
		w.Rx.Reads, w.Rx.Warns = true, storm(w)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("listen-01", tune(weatherHz, 5)) // Long enough for the test, and not for the warning.
		w.Sleep(20 * time.Second)
		situationNow(w).is(t, "warnings", "good", "test")
		j := w.Owner().Submit("listen-02", tune(weatherHz, 12))
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(2 * time.Minute)
		s := situationNow(w)
		if one := s.is(t, "warnings", "attention", "Severe Thunderstorm Warning", "Los Angeles, California"); one.ObservationID != w.Owner().Job(j.ID).ObservationID {
			t.Errorf("it leads to %s", one.ObservationID)
		}
		s.is(t, "movement", "good", "2 aircraft")
		if !strings.HasPrefix(s.Summary, "Severe Thunderstorm Warning") {
			t.Errorf("what needs attention does not come first: %q", s.Summary)
		}
		if v := arrange(w.Owner(), panels(panel("situation_board"))).View; !strings.Contains(v.Summary, s.Summary) {
			t.Errorf("the view says %q, and the situation %q", v.Summary, s.Summary)
		}
		w.Sleep(25 * time.Hour)
		s = situationNow(w)
		s.is(t, "warnings", "unknown")
		s.is(t, "movement", "unknown")
	})
}

// BN. Signals that are always there are missed when they go, and the receiver and outages are named.
func TestBN_SignalsReceiverAndOutages(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		carriers(w, 90_150_000, 94_950_000)
		w.Sleep(80 * time.Minute)
		s := situationNow(w)
		s.is(t, "usual_signals", "good")
		s.is(t, "receiver", "good")
		s.is(t, "outages", "good")
		carriers(w, 94_950_000)
		w.Sleep(time.Minute)
		if one := situationNow(w).is(t, "usual_signals", "attention", "90.1"); one.ObservationID != w.Records()[0].ID {
			t.Errorf("it leads to %s", one.ObservationID)
		}
		w.Rx.Fail(evidence.HardwareFault, "device_not_found")
		w.Sleep(2 * time.Minute)
		situationNow(w).is(t, "receiver", "attention", "USB")

		w.PowerLoss()
		w.Sleep(10 * time.Minute)
		w.Start()
		situationNow(w).is(t, "outages", "attention", "without a shutdown", "10 minutes")
		w.Sleep(25 * time.Hour)
		w.Stop()
		w.Sleep(5 * time.Minute)
		w.Start()
		situationNow(w).is(t, "outages", "good", "shut down")
	})
}
