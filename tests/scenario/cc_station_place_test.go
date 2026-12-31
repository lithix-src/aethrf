package scenario

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const stationPlacePath = "/v1/station/place"

type stationKnown struct {
	Known bool
	Place *struct {
		Latitude, Longitude float64
		AccuracyM           float64 `json:"accuracy_m"`
		Source              string
		SetAt               time.Time `json:"set_at"`
	}
}

func stationPlace(c testkit.Caller) stationKnown {
	return testkit.Want[stationKnown](c, 200, "GET", stationPlacePath, "", nil)
}

func setStation(c testkit.Caller, latitude, longitude, accuracy float64) stationKnown {
	return testkit.Want[stationKnown](c, 200, "PUT", stationPlacePath, "", map[string]any{"latitude": latitude, "longitude": longitude, "accuracy_m": accuracy, "source": "map"})
}

// CC. The station's place is another one than ours. It stays until someone changes or removes it.
func TestCC_TheStationsPlaceStays(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		if got := stationPlace(w.Owner()); got.Known || got.Place != nil {
			t.Fatalf("%+v before anyone said it", got)
		}
		// Brighton pier.
		if got := setStation(w.Owner(), 50.817, -0.137, 100); got.Place == nil || got.Place.Latitude != 50.817 || got.Place.AccuracyM != 100 || got.Place.SetAt.IsZero() {
			t.Fatalf("%+v", got)
		}
		if placeOf(w.Owner()).Known {
			t.Error("the station's place became ours")
		}
		share(w.Owner(), observatory(25))
		if code, _ := w.Owner().Call("DELETE", placePath, "", nil); code != 204 || !stationPlace(w.Owner()).Known {
			t.Errorf("forgetting ours took the station's: %d", code)
		}
		w.Stop()
		w.Sleep(48 * time.Hour)
		w.Start()
		defer w.Stop()
		if !stationPlace(w.Owner()).Known {
			t.Error("it was forgotten after two days")
		}
		file := filepath.Join(filepath.Dir(w.JournalPath()), "station-place.json")
		if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%v %v", info, err)
		}
		for range 2 {
			if code, _ := w.Owner().Call("DELETE", stationPlacePath, "", nil); code != 204 {
				t.Errorf("forgetting: %d", code)
			}
		}
		if _, err := os.Stat(file); stationPlace(w.Owner()).Known || !os.IsNotExist(err) {
			t.Errorf("still there: %v", err)
		}
		if set, gone := w.Events("place.station_set"), w.Events("place.station_forgotten"); len(set) != 1 || len(gone) != 1 || set[0].ClientID != "owner" {
			t.Errorf("%+v %+v", set, gone)
		}
		raw, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"50.81", "-0.137"} {
			if strings.Contains(raw, part) || strings.Contains(w.Logged(), part) {
				t.Errorf("%s is in the journal or in the log", part)
			}
		}
		w.Owner().Refused(400, "invalid_parameter", "PUT", stationPlacePath, "", map[string]any{"latitude": 91, "longitude": 0, "accuracy_m": 1, "source": "map"})
	})
}

// CC. After a move the old place is wrong, so it is not known until someone says the new one.
func TestCC_ForgottenAfterAMove(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		setStation(w.Owner(), 50.817, -0.137, 100)
		w.Sleep(time.Minute)
		if code, _ := w.Owner().Call("POST", "/v1/refresh", "", map[string]any{"moved": true}); code >= 300 {
			t.Fatalf("moved: %d", code)
		}
		if stationPlace(w.Owner()).Known {
			t.Error("the old place is still shown after a move")
		}
		if e := w.Events("place.station_forgotten"); len(e) != 1 {
			t.Errorf("%+v", e)
		}
		w.Sleep(time.Second)
		if setStation(w.Owner(), 51.478, 0, 100); !stationPlace(w.Owner()).Known {
			t.Error("the new place is not known")
		}
	})
}

// CC. Only who may know where people are learns it, and an agent gets how far and no coordinates.
func TestCC_WhoMayKnowTheStationsPlace(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		family := w.Enroll("family", "standalone", []string{"observe", "locate"}, nil).Secret
		reader.Refused(403, "forbidden", "GET", stationPlacePath, "", nil)
		setStation(w.As(family), 50.817, -0.137, 100)
		for _, e := range testkit.Want[testkit.EventPage](reader, 200, "GET", "/v1/events?limit=1000", "", nil).Events {
			if strings.HasPrefix(e.Type, "place.") {
				t.Errorf("a reader sees %s", e.Type)
			}
		}
		share(w.Owner(), observatory(25))
		got := around(w.Owner(), url.Values{"kind": {"station"}})
		if len(got.Around) != 1 || got.Around[0].Kind != "station" || got.Around[0].Direction != "south" || got.Around[0].DistanceM != 74_000 {
			t.Errorf("%+v", got)
		}
		told := testkit.Use[map[string]any](w.Agent(family), "aetherrf_read_surroundings", map[string]any{"kind": "station"})
		one := told["around"].([]any)[0].(map[string]any)
		if one["name"] != "The station" || one["latitude"] != nil || one["distance_km"] != 74.0 {
			t.Errorf("%+v", one)
		}
	})
}
