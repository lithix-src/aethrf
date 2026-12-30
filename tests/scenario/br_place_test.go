package scenario

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const placePath, aroundPath = "/v1/place", "/v1/place/around"

type known struct {
	Known bool
	Place *struct {
		Latitude, Longitude float64
		AccuracyM           float64 `json:"accuracy_m"`
		Source              string
		SharedAt            time.Time `json:"shared_at"`
		ForgottenAt         time.Time `json:"forgotten_at"`
	}
}

type near struct {
	Kind, Name, Direction string
	DistanceM             int       `json:"distance_m"`
	BearingDeg            *int      `json:"bearing_deg"`
	SeenAt                time.Time `json:"seen_at"`
	ObservationID         string    `json:"observation_id"`
}

type surroundings struct {
	Known     bool
	AccuracyM float64 `json:"accuracy_m"`
	Around    []near
	Looked    map[string]int
}

// The observatory in Greenwich. No test has a place of anyone who uses a station.
func observatory(accuracy float64) map[string]any {
	return map[string]any{"latitude": 51.4779, "longitude": -0.0015, "accuracy_m": accuracy, "source": "device"}
}

func share(c testkit.Caller, body any) known {
	return testkit.Want[known](c, 200, "PUT", placePath, "", body)
}

func placeOf(c testkit.Caller) known {
	return testkit.Want[known](c, 200, "GET", placePath, "", nil)
}

func around(c testkit.Caller, query url.Values) surroundings {
	return testkit.Want[surroundings](c, 200, "GET", aroundPath+"?"+query.Encode(), "", nil)
}

func (s surroundings) of(kind string) (out []near) {
	for _, n := range s.Around {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

func placeFile(w *testkit.World) string {
	return filepath.Join(filepath.Dir(w.JournalPath()), "place.json")
}

// BR. Nothing is known until a person shares it, and forgetting it leaves nothing.
func TestBR_SharedAndTakenBack(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		calls := len(w.Rx.Calls())
		if got := placeOf(w.Owner()); got.Known || got.Place != nil {
			t.Fatalf("%+v before anyone shared it", got)
		}
		if got := around(w.Owner(), nil); got.Known || len(got.Around) != 0 || got.Looked != nil {
			t.Errorf("%+v", got)
		}
		got := share(w.Owner(), observatory(25))
		if p := got.Place; !got.Known || p == nil || p.Latitude != 51.4779 || p.Longitude != -0.0015 || p.AccuracyM != 25 || p.Source != "device" || p.ForgottenAt.Sub(p.SharedAt) != 24*time.Hour {
			t.Fatalf("%+v", got)
		}
		if info, err := os.Stat(placeFile(w)); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%v %v", info, err)
		}
		// It survives a restart, and following somebody is one event and not many.
		w.Stop()
		w.Start()
		defer w.Stop()
		for range 5 {
			w.Sleep(15 * time.Second)
			share(w.Owner(), observatory(20))
		}
		if e := w.Events("place.shared"); len(e) != 1 || e[0].ClientID != "owner" {
			t.Errorf("%+v", e)
		}
		if code, _ := w.Owner().Call("DELETE", placePath, "", nil); code != 204 {
			t.Errorf("forgetting: %d", code)
		}
		if code, _ := w.Owner().Call("DELETE", placePath, "", nil); code != 204 {
			t.Errorf("forgetting again: %d", code)
		}
		if _, err := os.Stat(placeFile(w)); !os.IsNotExist(err) {
			t.Errorf("the file is still there: %v", err)
		}
		if placeOf(w.Owner()).Known || len(w.Events("place.forgotten")) != 1 {
			t.Errorf("%+v", w.Events("place.forgotten"))
		}
		// Neither the journal nor the log ever had it.
		raw, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"51.47", "-0.0015"} {
			if strings.Contains(raw, part) || strings.Contains(w.Logged(), part) {
				t.Errorf("%s is in the journal or in the log", part)
			}
		}
		// Only the duty used the receiver.
		if n := len(w.Rx.Calls()) - calls; n > 4 {
			t.Errorf("%d observations", n)
		}
	})
}

// BR. An old place is forgotten by itself, on the disk too, also if the station was off.
func TestBR_ForgottenAfterADay(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		share(w.Owner(), observatory(25))
		w.Sleep(24*time.Hour - time.Minute)
		if !placeOf(w.Owner()).Known {
			t.Error("forgotten too early")
		}
		w.Sleep(2 * time.Minute)
		if placeOf(w.Owner()).Known || around(w.Owner(), nil).Known {
			t.Error("still known after a day")
		}
		w.Sleep(time.Hour)
		if _, err := os.Stat(placeFile(w)); !os.IsNotExist(err) {
			t.Errorf("the file is still there: %v", err)
		}
		if e := w.Events("place.forgotten"); len(e) != 1 || e[0].ClientID != "" {
			t.Errorf("%+v", e)
		}
		share(w.Owner(), observatory(25))
		w.Stop()
		w.Sleep(25 * time.Hour)
		w.Start()
		defer w.Stop()
		if _, err := os.Stat(placeFile(w)); placeOf(w.Owner()).Known || !os.IsNotExist(err) {
			t.Errorf("known after two days off: %v", err)
		}
	})
}

// BR. What is around comes from the map in the station and from the records.
func TestBR_WhatIsAround(t *testing.T) {
	reading(t, func(w *testkit.World) {
		share(w.Owner(), observatory(25))
		if got := around(w.Owner(), nil); got.Looked["aircraft"] != 0 || len(got.of("aircraft")) != 0 {
			t.Errorf("nobody looked, and it says %+v", got)
		}
		record := readPlanes(w, "planes-01")
		got := around(w.Owner(), nil)
		towns, airports := got.of("towns"), got.of("airports")
		if len(towns) != 3 || len(airports) != 3 || !got.Known || got.AccuracyM != 25 {
			t.Fatalf("%+v", got)
		}
		if london := towns[0]; london.Name != "London" || london.DistanceM < 5000 || london.DistanceM > 12000 || !slices.Contains([]string{"west", "northwest"}, london.Direction) {
			t.Errorf("%+v", london)
		}
		// 52.257 N, 3.919 E, over the sea near Amsterdam.
		planes := got.of("aircraft")
		if len(planes) != 1 || got.Looked["aircraft"] != 1 || got.Looked["ships"] != 0 {
			t.Fatalf("%+v", got)
		}
		if p := planes[0]; p.Name != "KLM1023" || p.ObservationID != record || p.SeenAt.IsZero() || p.Direction != "east" || p.DistanceM < 270_000 || p.DistanceM > 290_000 || p.BearingDeg == nil || *p.BearingDeg < 68 || *p.BearingDeg > 74 {
			t.Errorf("%+v", p)
		}
		far := around(w.Owner(), url.Values{"name": {"edinb"}, "kind": {"towns"}})
		if len(far.Around) == 0 || far.Around[0].Name != "Edinburgh" || far.Around[0].Direction != "northwest" && far.Around[0].Direction != "north" || far.Around[0].DistanceM/10_000 != 53 {
			t.Errorf("%+v", far)
		}
		if none := around(w.Owner(), url.Values{"name": {"no such town"}}); !none.Known || len(none.Around) != 0 {
			t.Errorf("%+v", none)
		}
		// Closer than anyone can know, there is no direction.
		share(w.Owner(), observatory(50_000))
		if london := around(w.Owner(), url.Values{"kind": {"towns"}}).Around[0]; london.Direction != "" || london.BearingDeg != nil {
			t.Errorf("%+v", london)
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", aroundPath+"?kind=people", "", nil)
	})
}

// BR. Who may not know it does not learn that there is something to know.
func TestBR_OnlyWhoMayKnow(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		phone := w.As(w.Enroll("phone", "standalone", []string{"observe", "locate"}, nil).Secret)
		share(phone, observatory(25))
		types := func(c testkit.Caller) (out []string) {
			for _, e := range testkit.Want[testkit.EventPage](c, 200, "GET", "/v1/events?limit=1000", "", nil).Events {
				if strings.HasPrefix(e.Type, "place.") {
					out = append(out, e.Type)
				}
			}
			return out
		}
		if got := types(reader); got != nil {
			t.Errorf("a reader sees %v", got)
		}
		if got := types(phone); len(got) != 1 {
			t.Errorf("the phone sees %v", got)
		}
		reader.Refused(403, "forbidden", "GET", placePath, "", nil)
		// Another person takes over, and that is worth an event.
		share(w.Owner(), observatory(25))
		if e := w.Events("place.shared"); len(e) != 2 {
			t.Errorf("%+v", e)
		}
		for _, level := range []string{"read", "operate", "manage", "full"} {
			c := testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "", map[string]any{"name": level, "kind": "standalone", "level": level})
			if slices.Contains(c.Scopes, "locate") {
				t.Errorf("the level %s knows where we are", level)
			}
		}
	})
}

// BR. An agent gets names, distances and directions, and no coordinates.
func TestBR_AnAgentGetsNoCoordinates(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		agent := w.Agent(w.Enroll("guide", "standalone", []string{"observe", "locate"}, nil).Secret)
		read := func(arguments map[string]any) string {
			raw, err := json.Marshal(testkit.Use[map[string]any](agent, "aetherrf_read_surroundings", arguments))
			if err != nil {
				t.Fatal(err)
			}
			return string(raw)
		}
		if got := read(map[string]any{}); !strings.Contains(got, `"known":false`) {
			t.Errorf("%s", got)
		}
		share(w.Owner(), observatory(25))
		got := read(map[string]any{"name": "Edinburgh"})
		if !strings.Contains(got, "Edinburgh") || !strings.Contains(got, `"distance_miles"`) || strings.Contains(got, "latitude") || strings.Contains(got, "51.4") {
			t.Errorf("%s", got)
		}
	})
}
