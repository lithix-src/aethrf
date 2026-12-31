package scenario

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const meshPath, sourcePath = "/v1/mesh", "/v1/mesh/sources/"

type meshFinding struct {
	Kind, State, Basis, Via, Technology string
	DelayMS                             *int     `json:"delay_ms"`
	Count                               *int     `json:"count"`
	LevelDBM                            *float64 `json:"level_dbm"`
	Hz                                  int64    `json:"frequency_hz"`
}

type meshSource struct {
	ID, Name, Kind, State string
	Simulated             bool
	Findings              int
	ClientID              string     `json:"client_id"`
	LastReportAt          *time.Time `json:"last_report_at"`
}

type meshView struct {
	Simulated bool
	Radios    []struct {
		ReceiverID    string `json:"receiver_id"`
		ObservationID string `json:"observation_id"`
	}
	Sources []meshSource
	Kinds   []struct {
		Kind, Title, Summary    string
		Sources, Found, Nothing int
		NotLooked               int `json:"not_looked"`
	}
	Signals []struct {
		Hz         int64 `json:"frequency_hz"`
		Comparison string
		Station    struct {
			State         string
			ObservationID string `json:"observation_id"`
		}
		Sources []struct {
			SourceID string `json:"source_id"`
			State    string
			Basis    string
		}
	}
	Places []struct {
		Latitude, Longitude float64
		SizeDeg             float64 `json:"size_deg"`
		Findings            []struct {
			SourceID string    `json:"source_id"`
			FoundAt  time.Time `json:"found_at"`
			Finding  meshFinding
		}
	}
}

func join(c testkit.Caller, id, name string) meshSource {
	return testkit.Want[meshSource](c, 200, "PUT", sourcePath+id, "", map[string]any{"name": name, "kind": "phone"})
}

// spot is a place in or near Greenwich. No test has a place of anyone who uses a station.
func spot(lat, lon float64) map[string]any {
	return map[string]any{"latitude": lat, "longitude": lon, "accuracy_m": 30}
}

func report(w *testkit.World, place map[string]any, findings ...map[string]any) map[string]any {
	out := map[string]any{"found_at": w.Now().UTC().Format(time.RFC3339Nano), "findings": findings}
	if place != nil {
		out["place"] = place
	}
	return out
}

func sends(c testkit.Caller, id string, body map[string]any) meshSource {
	return testkit.Want[meshSource](c, 200, "POST", sourcePath+id+"/reports", "", body)
}

func meshOf(c testkit.Caller) meshView {
	return testkit.Want[meshView](c, 200, "GET", meshPath, "", nil)
}

func signalAt(hz int64, state string) map[string]any {
	return map[string]any{"kind": "signal", "state": state, "basis": "person", "frequency_hz": hz}
}

var (
	reached = map[string]any{"kind": "connection", "state": "found", "basis": "measured", "via": "cellular", "delay_ms": 80}
	noWay   = map[string]any{"kind": "connection", "state": "nothing", "basis": "device"}
	towers  = map[string]any{"kind": "cellular", "state": "found", "basis": "measured", "technology": "4g", "count": 3, "level_dbm": -91}
)

func phoneOf(w *testkit.World, name string) testkit.Caller {
	return w.As(w.Enroll(name, "standalone", []string{"observe", "locate", "report"}, nil).Secret)
}

// BV. A phone takes part, moves, loses its network, and leaves nothing behind when it stops.
func TestBV_APhoneTakesPart(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		if got := meshOf(phone); len(got.Sources) != 0 || len(got.Kinds) != 5 || got.Kinds[0].Sources != 0 || !strings.Contains(got.Kinds[0].Summary, "Nobody") {
			t.Fatalf("%+v before anyone takes part", got)
		}
		phone.Refused(404, "not_found", "POST", sourcePath+"pocket/reports", "", report(w, nil, reached))
		if s := join(phone, "pocket", "The phone"); s.State != "waiting" || s.Findings != 0 {
			t.Errorf("%+v", s)
		}
		calls := len(w.Rx.Calls())
		if s := sends(phone, "pocket", report(w, spot(51.4779, -0.0015), reached, towers)); s.State != "reporting" || s.Findings != 2 {
			t.Errorf("%+v", s)
		}
		// The same square, another one without a network, and a finding without a place.
		sends(phone, "pocket", report(w, spot(51.4771, 0.0012), reached))
		sends(phone, "pocket", report(w, spot(51.5, 0.02), noWay))
		if s := sends(phone, "pocket", report(w, nil, map[string]any{"kind": "wifi", "state": "not_looked", "basis": "device"})); s.Findings != 4 {
			t.Errorf("%+v, and only the newest of each kind in a place should be kept", s)
		}
		got := meshOf(phone)
		if len(got.Places) != 2 || got.Places[0].SizeDeg != 0.01 {
			t.Fatalf("%+v", got.Places)
		}
		for _, p := range got.Places {
			if p.Latitude != 51.48 && p.Latitude != 51.5 || p.Longitude != 0 && p.Longitude != 0.02 {
				t.Errorf("a place that is more exact than it may be: %+v", p)
			}
			for _, f := range p.Findings {
				if f.SourceID != "pocket" || f.FoundAt.IsZero() || f.Finding.Basis == "" {
					t.Errorf("%+v", f)
				}
			}
		}
		if k := got.Kinds[0]; k.Kind != "connection" || k.Sources != 1 || k.Found != 1 || k.Nothing != 1 {
			t.Errorf("%+v", k)
		}
		if k := got.Kinds[2]; k.Kind != "wifi" || k.Sources != 1 || k.Found+k.Nothing != 0 || k.NotLooked != 1 {
			t.Errorf("%+v", k)
		}
		w.Sleep(11 * time.Minute)
		if s := meshOf(phone).Sources[0]; s.State != "quiet" {
			t.Errorf("%+v", s)
		}
		// It survives a restart, in a file that only the station reads.
		w.Stop()
		w.Start()
		file := filepath.Join(filepath.Dir(w.JournalPath()), "mesh", "pocket.json")
		if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("%v %v", info, err)
		}
		if s := meshOf(phone).Sources; len(s) != 1 || s[0].Findings != 4 {
			t.Errorf("%+v", s)
		}
		if code, _ := phone.Call("DELETE", sourcePath+"pocket", "", nil); code != 204 {
			t.Errorf("leaving: %d", code)
		}
		if _, err := os.Stat(file); !os.IsNotExist(err) || len(meshOf(phone).Sources) != 0 {
			t.Errorf("something is left: %v", err)
		}
		raw, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"51.47", "51.48", "The phone", "cellular\""} {
			if strings.Contains(raw, part) || strings.Contains(w.Logged(), part) {
				t.Errorf("%s is in the journal or in the log", part)
			}
		}
		if len(w.Events("source.joined")) != 1 || len(w.Events("source.left")) != 1 {
			t.Errorf("%+v %+v", w.Events("source.joined"), w.Events("source.left"))
		}
		// Only the duty of every minute used the receiver.
		if n := len(w.Rx.Calls()) - calls; n > 14 {
			t.Errorf("%d observations", n)
		}
	})
}

// BV. What a source found goes after a week, on the disk too.
func TestBV_ForgottenAfterAWeek(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		join(phone, "pocket", "The phone")
		sends(phone, "pocket", report(w, spot(51.48, 0), reached))
		w.Sleep(6 * 24 * time.Hour)
		sends(phone, "pocket", report(w, spot(51.5, 0), reached))
		w.Sleep(26 * time.Hour)
		if s := meshOf(phone).Sources; len(s) != 1 || s[0].Findings != 1 {
			t.Fatalf("%+v", s)
		}
		w.Sleep(6 * 24 * time.Hour)
		if s := meshOf(phone).Sources; len(s) != 0 {
			t.Errorf("%+v", s)
		}
		w.Sleep(time.Hour)
		if left, _ := filepath.Glob(filepath.Join(filepath.Dir(w.JournalPath()), "mesh", "*")); len(left) != 0 {
			t.Errorf("%v", left)
		}
	})
}

// BV. A frequency is compared with the station's own look, and a difference has no reason.
func TestBV_SourcesAgreeOrDiffer(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		a := &air{lines: []int64{90_300_000}}
		a.over(w)
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		join(phone, "pocket", "The phone")
		sends(phone, "pocket", report(w, spot(51.48, 0), signalAt(90_300_000, "found"), signalAt(101_100_000, "found"), signalAt(433_920_000, "found")))
		compared := func() map[int64]string {
			out := map[int64]string{}
			for _, s := range meshOf(phone).Signals {
				if len(s.Sources) != 1 || s.Sources[0].Basis != "person" || s.Station.State != "not_looked" && s.Station.ObservationID == "" {
					t.Errorf("%+v", s)
				}
				out[s.Hz] = s.Comparison
			}
			return out
		}
		if got := compared(); len(got) != 3 || got[90_300_000] != "station_did_not_look" {
			t.Errorf("%v", got)
		}
		scanOnce(w, 1, "find-fm-radio")
		if got := compared(); got[90_300_000] != "agree" || got[101_100_000] != "differ" || got[433_920_000] != "station_did_not_look" {
			t.Errorf("%v", got)
		}
		sends(phone, "pocket", report(w, spot(51.48, 0), signalAt(101_100_000, "nothing"), signalAt(90_300_000, "not_looked")))
		if got := compared(); got[101_100_000] != "agree" || got[90_300_000] != "only_station" {
			t.Errorf("%v", got)
		}
		// The record knows nothing of it.
		raw, _ := json.Marshal(testkit.Get[any](w, "/v1/observations/"+w.Observations()[0].ID, nil))
		if strings.Contains(string(raw), "pocket") {
			t.Errorf("%s", raw)
		}
	})
}

// BV. Who may not know where people are gets the rest of the meshView, and an agent no coordinates.
func TestBV_PlacesOnlyForWhoMayKnow(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		join(phone, "pocket", "The phone")
		sends(phone, "pocket", report(w, spot(51.48, 0), reached))
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		if got := meshOf(reader); got.Places != nil || got.Kinds[0].Found != 1 || got.Sources[0].ClientID != "" {
			t.Errorf("%+v", got)
		}
		if got := meshOf(phone); len(got.Places) != 1 || got.Sources[0].ClientID == "" {
			t.Errorf("%+v", got)
		}
		agent := w.Agent(w.Enroll("knows", "standalone", []string{"observe", "locate"}, nil).Secret)
		raw, _ := json.Marshal(testkit.Use[map[string]any](agent, "aetherrf_read_mesh", map[string]any{"hours": 2}))
		if s := string(raw); !strings.Contains(s, "The phone") || strings.Contains(s, "latitude") || strings.Contains(s, "51.4") {
			t.Errorf("%s", s)
		}
		// Sources of others stay as they are, and an owner can end each.
		other := phoneOf(w, "other")
		other.Refused(403, "forbidden", "POST", sourcePath+"pocket/reports", "", report(w, nil, reached))
		other.Refused(403, "forbidden", "PUT", sourcePath+"pocket", "", map[string]any{"name": "Mine", "kind": "phone"})
		other.Refused(403, "forbidden", "DELETE", sourcePath+"pocket", "", nil)
		if code, _ := w.Owner().Call("DELETE", sourcePath+"pocket", "", nil); code != 204 {
			t.Errorf("%d", code)
		}
		for _, level := range []string{"read", "operate", "manage", "full"} {
			c := testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "", map[string]any{"name": level, "kind": "standalone", "level": level})
			if strings.Contains(strings.Join(c.Scopes, " "), "report") {
				t.Errorf("the level %s reports", level)
			}
		}
	})
}

// BV. What makes no sense is refused, and there is no place for a name of somebody's device.
func TestBV_WhatIsRefused(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		join(phone, "pocket", "The phone")
		with := func(change map[string]any, base map[string]any) map[string]any {
			out := map[string]any{}
			for k, v := range base {
				out[k] = v
			}
			for k, v := range change {
				out[k] = v
			}
			return out
		}
		vague, old, early := report(w, nil, reached), report(w, nil, reached), report(w, nil, reached)
		vague["place"] = map[string]any{"latitude": 51.48, "longitude": 0, "accuracy_m": 9000}
		old["found_at"] = w.Now().Add(-25 * time.Hour).UTC().Format(time.RFC3339)
		early["found_at"] = w.Now().Add(time.Hour).UTC().Format(time.RFC3339)
		for name, body := range map[string]map[string]any{
			"a network's name":          report(w, nil, with(map[string]any{"ssid": "home"}, towers)),
			"a text":                    report(w, nil, with(map[string]any{"note": "a neighbor"}, reached)),
			"no findings":               report(w, nil),
			"an unknown kind":           report(w, nil, with(map[string]any{"kind": "person"}, reached)),
			"a signal nowhere":          report(w, nil, map[string]any{"kind": "signal", "state": "found", "basis": "person"}),
			"a level of nothing":        report(w, nil, with(map[string]any{"state": "nothing"}, towers)),
			"towers with a way":         report(w, nil, with(map[string]any{"via": "wifi"}, towers)),
			"a place that is too vague": vague,
			"too old":                   old,
			"not yet":                   early,
		} {
			if code, raw := phone.Call("POST", sourcePath+"pocket/reports", "", body); code != 400 {
				t.Errorf("%s: %d %s", name, code, raw)
			}
		}
		phone.Refused(400, "invalid_parameter", "PUT", sourcePath+"Not-A-Slug", "", map[string]any{"name": "x", "kind": "phone"})
		phone.Refused(400, "invalid_parameter", "PUT", sourcePath+"fake", "", map[string]any{"name": "Fake", "kind": "phone", "simulated": true})
		for _, id := range strings.Fields("a b c d e f g h i j k l m n o") {
			join(phone, id, "Source "+id)
		}
		phone.Refused(409, "invalid_state", "PUT", sourcePath+"one-too-many", "", map[string]any{"name": "x", "kind": "other"})
		if s := meshOf(phone).Sources; len(s) != 16 {
			t.Errorf("%d sources", len(s))
		}
	})
}

// BV. In a simulation everything says that it is made up.
func TestBV_ASimulationSaysSo(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode = evidence.ModeSimulation
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		phone := phoneOf(w, "phone")
		if s := join(phone, "pocket", "The phone"); !s.Simulated {
			t.Errorf("%+v", s)
		}
		if got := meshOf(phone); !got.Simulated {
			t.Errorf("%+v", got)
		}
	})
}
