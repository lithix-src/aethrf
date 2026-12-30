package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// BJ. Only an owner makes the station connect somewhere, and only in a private network.
func TestBJ_OnlyAnOwnerAddsOne(t *testing.T) {
	twoStations(t, func(w, _ *testkit.World, far *testkit.Elsewhere, login string) {
		manager := w.As(w.Enroll("soma", "standalone", []string{"observe", "audit", "manage"}, nil).Secret)
		manager.Refused(403, "forbidden", "PUT", cabinAdmin, "", adding(far, login))
		manager.Refused(403, "forbidden", "DELETE", cabinAdmin, "", nil)
		owner := w.Owner()
		wrong := func(name string, value any) {
			body := adding(far, login)
			if body[name] = value; value == nil {
				delete(body, name)
			}
			owner.Refused(400, "invalid_parameter", "PUT", cabinAdmin, "", body)
		}
		for _, address := range []any{nil, "", "cabin.lan", "https://cabin.lan:8443", "8.8.8.8:443", "cabin.lan:8443/x", "me@cabin.lan:8443"} {
			wrong("address", address)
		}
		for _, mark := range []any{nil, "", "1234", strings.Repeat("g", 64), strings.Repeat("a", 65)} {
			wrong("fingerprint", mark)
		}
		for _, secret := range []any{nil, "", "short", "with a space", "with\nanother: header"} {
			wrong("login", secret)
		}
		wrong("name", "")
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/stations/Cabin", "", adding(far, login))
		if len(far.Asked()) != 0 || len(others(owner)) != 0 {
			t.Error("something was asked or saved")
		}
		// As a browser shows it.
		body := adding(far, login)
		body["fingerprint"] = strings.ToUpper(far.Fingerprint()[:2]) + ": " + far.Fingerprint()[2:]
		if o := testkit.Want[testkit.OtherStation](owner, 200, "PUT", cabinAdmin, "", body); o.Fingerprint != far.Fingerprint() || o.State != "reached" || o.Name != "In the cabin" {
			t.Errorf("%+v", o)
		}
	})
}

// BJ. A login that may do more than read is not used, so that a stolen one cannot do harm.
func TestBJ_TheLoginMayOnlyRead(t *testing.T) {
	twoStations(t, func(w, cabin *testkit.World, far *testkit.Elsewhere, login string) {
		owner := w.Owner()
		add := func(secret, reason string) {
			t.Helper()
			if p := owner.Refused(502, "station_unreachable", "PUT", cabinAdmin, "", adding(far, secret)); p.Reason != reason {
				t.Errorf("%+v, want %s", p, reason)
			}
		}
		add(cabin.Enroll("all", "owner", nil, nil).Secret, "login_may_do_more")
		add(cabin.Enroll("scans", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret, "login_may_do_more")
		add(cabin.Enroll("audits", "standalone", []string{"observe", "audit"}, nil).Secret, "login_may_do_more")
		add(cabin.Enroll("mints", "broker", []string{"observe"}, nil).Secret, "login_may_do_more")
		add(cabin.Enroll("nothing", "standalone", nil, nil).Secret, "login_refused")
		add("not-a-login-of-it", "login_refused")
		if len(others(owner)) != 0 {
			t.Error("one was saved")
		}
		testkit.Want[testkit.OtherStation](owner, 200, "PUT", cabinAdmin, "", adding(far, login))
		w.Sleep(5 * time.Minute)
		var id string
		for _, c := range testkit.Want[struct{ Clients []testkit.Client }](cabin.Owner(), 200, "GET", "/v1/admin/clients", "", nil).Clients {
			if c.Name == "home" {
				id = c.ID
			}
		}
		testkit.Want[testkit.Client](cabin.Owner(), 200, "POST", "/v1/admin/clients/"+id+"/revoke", "", nil)
		unreachable(t, owner, "login_refused")
	})
}

// BJ. The login is in no answer, event or log, and the address only where an auditor looks.
func TestBJ_WhatStaysPrivate(t *testing.T) {
	twoStations(t, func(w, _ *testkit.World, far *testkit.Elsewhere, login string) {
		owner := w.Owner()
		testkit.Want[testkit.OtherStation](owner, 200, "PUT", cabinAdmin, "", adding(far, login))
		w.Sleep(5 * time.Minute)
		far.Unplug(true)
		unreachable(t, owner, "not_reached")
		far.Unplug(false)
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		auditor := w.As(w.Enroll("auditor", "standalone", []string{"observe", "audit"}, nil).Secret)
		if o := others(reader)[0]; o.Address != "" || o.Fingerprint != "" || o.Reason != "not_reached" {
			t.Errorf("%+v", o)
		}
		if o := others(auditor)[0]; o.Address != testkit.FarHost || o.Fingerprint != far.Fingerprint() {
			t.Errorf("%+v", o)
		}
		for _, path := range []string{"/v1/stations", "/v1/events?limit=500", "/v1/logs", "/v1/logs/problems", "/v1/station", "/v1/admin/configuration"} {
			_, body := auditor.Call("GET", path, "", nil)
			if hasAny(string(body), login) || path != "/v1/stations" && hasAny(string(body), "cabin.lan", far.Fingerprint()) {
				t.Errorf("%s: %s", path, body)
			}
		}
		if _, body := reader.Call("GET", cabinRead+"/v1/station", "", nil); hasAny(string(body), login, "cabin.lan") {
			t.Errorf("%s", body)
		}
		if hasAny(w.Logged(), login, "cabin.lan", far.Fingerprint()) {
			t.Error("it is in the log")
		}
		for _, r := range far.Asked() {
			if r.URL.RawQuery != "" && hasAny(r.URL.RawQuery, login) || r.Header.Get("Authorization") != "Bearer "+login {
				t.Errorf("%s %v", r.URL, r.Header)
			}
		}
	})
}

// BJ. It is kept over a restart, renamed without asking, and gone when the owner removes it.
func TestBJ_ItIsKeptAndRemoved(t *testing.T) {
	withCabin(t, func(w, _ *testkit.World, far *testkit.Elsewhere) {
		w.Stop()
		w.Start()
		owner := w.Owner()
		if o := others(owner)[0]; o.State != "not_asked" || o.Name != "In the cabin" || !o.AskedAt.IsZero() {
			t.Errorf("%+v", o)
		}
		fromCabin[map[string]any](owner, "/v1/station")

		far.Unplug(true)
		w.Sleep(5 * time.Minute)
		asked := len(far.Asked())
		body := adding(far, "")
		delete(body, "login")
		body["name"] = "By the lake"
		if o := testkit.Want[testkit.OtherStation](owner, 200, "PUT", cabinAdmin, "", body); o.Name != "By the lake" {
			t.Errorf("%+v", o)
		}
		far.Unplug(false)
		if len(far.Asked()) != asked {
			t.Error("a new name asked the station")
		}
		if a := fromCabin[map[string]any](owner, "/v1/station"); a.Station.Name != "By the lake" {
			t.Errorf("%+v", a)
		}
		// Another address with the same certificate is the same station.
		body["address"] = "192.168.7.7:8443"
		testkit.Want[testkit.OtherStation](owner, 200, "PUT", cabinAdmin, "", body)

		owner.Call("DELETE", cabinAdmin, "", nil)
		owner.Refused(404, "not_found", "DELETE", cabinAdmin, "", nil)
		owner.Refused(404, "not_found", "GET", cabinRead+"/v1/station", "", nil)
		if len(others(owner)) != 0 {
			t.Error("it is still there")
		}
		added, changed, removed := w.Events("other_station.added"), w.Events("other_station.changed"), w.Events("other_station.removed")
		if len(added) != 1 || len(changed) != 2 || len(removed) != 1 || eventData(t, added[0])["other_id"] != "cabin" || eventData(t, added[0])["name"] != "In the cabin" {
			t.Errorf("%s %s %s", text(added), text(changed), text(removed))
		}
	})
}

// BJ. An agent reads it with one tool, which says whose evidence it is.
func TestBJ_AnAgentReadsIt(t *testing.T) {
	withCabin(t, func(w, cabin *testkit.World, far *testkit.Elsewhere) {
		job := cabin.Owner().Submit("cabin-0001", fm)
		cabin.Sleep(10 * time.Second)
		agent := w.Agent(w.Enroll("agent", "standalone", []string{"observe"}, nil).Secret)
		type answer struct {
			Stations []struct {
				OtherID string `json:"other_id"`
				State   string
			}
			Station struct{ Name string }
			What    string
			Answer  map[string]any
			Next    []testkit.NextAction `json:"next_actions"`
		}
		const tool = "aetherrf_read_other_station"
		if a := testkit.Use[answer](agent, tool, map[string]any{}); len(a.Stations) != 1 || a.Stations[0].OtherID != "cabin" || !suggests(a.Next, tool) {
			t.Errorf("%+v", a)
		}
		if a := testkit.Use[answer](agent, tool, map[string]any{"other_id": "cabin"}); a.What != "status" || a.Station.Name != "In the cabin" || a.Answer["station_id"] != "cabin-station" {
			t.Errorf("%+v", a)
		}
		id := cabin.Owner().Job(job.ID).ObservationID
		for _, args := range []map[string]any{
			{"what": "radios"}, {"what": "observations"}, {"what": "observation", "observation_id": id}, {"what": "highlights", "observation_id": id}, {"what": "snapshot", "observation_id": id},
			{"what": "signals", "limit": 3}, {"what": "frequency", "frequency_hz": 98_500_000}, {"what": "coverage", "hours": 2}, {"what": "positions", "hours": 24},
		} {
			args["other_id"] = "cabin"
			if a := testkit.Use[answer](agent, tool, args); a.What != args["what"] || len(a.Answer) == 0 {
				t.Errorf("%v: %+v", args, a)
			}
		}
		agent.UseRefused("invalid_parameter", tool, map[string]any{"other_id": "cabin", "what": "observation"})
		agent.UseRefused("invalid_parameter", tool, map[string]any{"what": "signals"})
		agent.UseRefused("not_found", tool, map[string]any{"other_id": "shed"})
		far.Unplug(true)
		w.Sleep(5 * time.Minute)
		if e := agent.UseRefused("station_unreachable", tool, map[string]any{"other_id": "cabin"}); e.Error.Reason != "not_reached" || e.Error.Retry != "later" {
			t.Errorf("%+v", e.Error)
		}
	})
}
