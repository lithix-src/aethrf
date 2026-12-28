package scenario

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type strongest struct {
	From, To time.Time
	Summary  string
	Signals  []struct {
		Hz            int64   `json:"frequency_hz"`
		AboveDB       float64 `json:"above_noise_db"`
		Type, Basis   string
		At            time.Time `json:"measured_at"`
		ObservationID string    `json:"observation_id"`
	}
	Kinds []struct {
		Title   string
		Signals int
		Hz      int64 `json:"frequency_hz"`
	}
	Messages []struct {
		Kind, State, Summary string
		Senders              *int
		ObservationID        string `json:"observation_id"`
	}
	Total  int `json:"signals_total"`
	Looked []struct {
		From          int64 `json:"from_hz"`
		To            int64 `json:"to_hz"`
		Band          string
		Signals       int
		ObservationID string `json:"observation_id"`
	}
}

// onlyFM hears the given stations, and nothing anywhere else.
func onlyFM(w *testkit.World, stations *[]int64) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := w.Rx.Healthy(ctx, req)
		if s := req.Profile.Sweep; err == nil && s != nil {
			hears := *stations
			if s.StartHz > 108_000_000 {
				hears = nil
			}
			e.Spectrum = testkit.Band(s.StartHz, float64(s.BinWidthHz), int((s.StopHz-s.StartHz)/s.BinWidthHz), hears...)
		}
		return e, err
	})
}

// W. The strongest signals come from the newest look at each frequency. A newer scan of another
// band in which nothing stands out hides none of them, and is named with its range.
func TestW_TheStrongestSignalsOfAllBands(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		none := testkit.Get[strongest](w, "/v1/signals", nil)
		if none.Total != 0 || len(none.Looked) != 0 || !strings.Contains(none.Summary, "Nobody looked") {
			t.Errorf("before the first scan: %+v", none)
		}
		stations := []int64{90_150_000, 94_950_000}
		onlyFM(w, &stations)
		scan := func(key string, s testkit.Scan) string {
			s.StartWithin = 60
			j := w.Owner().Submit(key, s)
			w.Sleep(time.Minute)
			return w.Owner().Job(j.ID).ObservationID
		}
		scan("scan-fm-1", testkit.Scan{ProfileID: "fm_baseline"})
		stations = stations[1:]
		fm := scan("scan-fm-2", testkit.Scan{ProfileID: "fm_baseline"})
		empty := scan("empty-01", testkit.Scan{ProfileID: "find-weather-radio"})

		calls := len(w.Rx.Calls())
		got := testkit.Get[strongest](w, "/v1/signals", nil)
		if got.Total != 1 || len(got.Signals) != 1 {
			t.Fatalf("a station that is gone counts, or one is missing: %+v", got)
		}
		if s := got.Signals[0]; s.Hz < 94_900_000 || s.Hz > 95_000_000 || s.Type != "fm_broadcast" || s.ObservationID != fm || s.AboveDB < 6 || s.At.IsZero() {
			t.Errorf("%+v", s)
		}
		if len(got.Looked) != 2 || got.Looked[0].ObservationID != empty || got.Looked[0].Signals != 0 || got.Looked[1].Signals != 1 || got.Looked[1].From != 88_000_000 {
			t.Errorf("looked %+v", got.Looked)
		}
		if !strings.Contains(got.Summary, "94.9") {
			t.Errorf("%q", got.Summary)
		}
		later := url.Values{"from": {w.Now().Add(-90 * time.Second).UTC().Format(time.RFC3339)}}
		if only := testkit.Get[strongest](w, "/v1/signals", later); only.Total != 0 || len(only.Looked) != 1 || !strings.Contains(only.Summary, "other") {
			t.Errorf("a scan of one band says nothing about others: %+v", only)
		}
		for _, q := range []url.Values{{"limit": {"0"}}, {"limit": {"101"}}, {"from": {"soon"}}, {"from": {"2020-01-01T00:00:00Z"}}, {"tx": {"1"}}} {
			testkit.GetStatus[testkit.Problem](w, 400, "/v1/signals", q)
		}

		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		if a := testkit.Use[strongest](agent, "aetherrf_read_signals", args{}); a.Total != 1 || a.Signals[0].ObservationID != fm || len(a.Looked) != 2 {
			t.Errorf("an agent gets %+v", a)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Errorf("reading used the receiver %d times", n-calls)
		}
	})
}

// W. The lines that the receiver makes itself are no signals.
func TestW_TheReceiversOwnLinesAreLeftOut(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Line = 1_088_000_000
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		got := testkit.Get[strongest](w, "/v1/signals", nil)
		if got.Total != 1 || got.Signals[0].Type != "aircraft_position" || got.Signals[0].Basis != "decoded" || got.Looked[0].Signals != 1 {
			t.Errorf("%+v", got)
		}
	})
}

// W. Many signals of one kind take one line, and what a scan rarely meets has a line of its own.
func TestW_OneLineForEachKind(t *testing.T) {
	reading(t, func(w *testkit.World) {
		nobody := testkit.Get[strongest](w, "/v1/signals", nil)
		if len(nobody.Messages) != 3 || nobody.Messages[1].State != "not_listened" || nobody.Messages[1].Senders != nil {
			t.Errorf("before anyone listened: %+v", nobody.Messages)
		}
		w.Owner().Submit("fm-000001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(2 * time.Minute)
		got := testkit.Get[strongest](w, "/v1/signals", url.Values{"limit": {"1"}})
		n, seen := 0, map[string]bool{}
		for _, k := range got.Kinds {
			if seen[k.Title] {
				t.Errorf("%s twice", k.Title)
			}
			n, seen[k.Title] = n+k.Signals, true
		}
		if n != got.Total || len(got.Signals) != 1 || len(got.Kinds) == 0 || got.Kinds[0].Hz != got.Signals[0].Hz {
			t.Errorf("%+v", got)
		}
		if a := got.Messages[0]; a.Kind != "aircraft" || a.State != "heard" || a.Senders == nil || *a.Senders == 0 || a.ObservationID == "" {
			t.Errorf("aircraft %+v", a)
		}
		if got.Messages[1].State != "not_listened" {
			t.Errorf("ships %+v", got.Messages[1])
		}
	})
}
