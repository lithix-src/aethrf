package scenario

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	cabinAdmin = "/v1/admin/stations/cabin"
	cabinRead  = "/v1/stations/cabin/read?path="
	cabinFile  = "/v1/stations/cabin/file?path="
)

func adding(far *testkit.Elsewhere, login string) map[string]any {
	return map[string]any{"name": "In the cabin", "address": testkit.FarHost, "fingerprint": far.Fingerprint(), "login": login}
}

// twoStations runs a station with another one in its network, which has a login that may only read.
func twoStations(t *testing.T, f func(w, cabin *testkit.World, far *testkit.Elsewhere, login string), prepare ...func(w, cabin *testkit.World)) {
	t.Helper()
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w, cabin := testkit.NewWorld(t), testkit.NewWorld(t)
		cabin.Cfg.StationID, w.Cfg.Duties, cabin.Cfg.Duties = "cabin-station", nil, nil
		for _, change := range prepare {
			change(w, cabin)
		}
		cabin.Start()
		defer func() { cabin.Stop() }()
		w.Far = testkit.ServeElsewhere(t, cabin)
		w.Start()
		defer func() { w.Stop() }()
		f(w, cabin, w.Far, cabin.Enroll("home", "standalone", []string{"observe"}, nil).Secret)
	})
}

// withCabin is twoStations after the owner added the other one.
func withCabin(t *testing.T, f func(w, cabin *testkit.World, far *testkit.Elsewhere), prepare ...func(w, cabin *testkit.World)) {
	t.Helper()
	twoStations(t, func(w, cabin *testkit.World, far *testkit.Elsewhere, login string) {
		testkit.Want[testkit.OtherStation](w.Owner(), 200, "PUT", cabinAdmin, "", adding(far, login))
		f(w, cabin, far)
	}, prepare...)
}

func others(c testkit.Caller) []testkit.OtherStation {
	return testkit.Want[struct{ Stations []testkit.OtherStation }](c, 200, "GET", "/v1/stations", "", nil).Stations
}

func fromCabin[T any](c testkit.Caller, path string) testkit.FromElsewhere[T] {
	return testkit.Want[testkit.FromElsewhere[T]](c, 200, "GET", cabinRead+url.QueryEscape(path), "", nil)
}

func unreachable(t *testing.T, c testkit.Caller, reason string) {
	t.Helper()
	if p := c.Refused(502, "station_unreachable", "GET", cabinRead+"/v1/station", "", nil); p.Reason != reason || p.Detail == "" {
		t.Errorf("%+v, want %s", p, reason)
	}
}

// BI. What another station recorded is read there, under its name, and nothing of it is kept here.
func TestBI_ItIsReadUnderItsName(t *testing.T) {
	withCabin(t, func(w, cabin *testkit.World, _ *testkit.Elsewhere) {
		radio(cabin)
		job := cabin.Owner().Submit("cabin-0001", tune(98_500_000, 5))
		cabin.Sleep(30 * time.Second)
		id := cabin.Owner().Job(job.ID).ObservationID
		used := len(cabin.Rx.Calls())

		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		before := must(t, w.Dump)
		list := fromCabin[struct{ Observations []testkit.Record }](reader, "/v1/observations?limit=5")
		if len(list.Answer.Observations) != 1 || list.Answer.Observations[0].ID != id || list.Station.ID != "cabin" || list.Station.Name != "In the cabin" || list.Path != "/v1/observations?limit=5" || !list.AskedAt.Equal(w.Now()) {
			t.Errorf("%+v", list)
		}
		for _, path := range []string{"/v1/me", "/v1/station", "/v1/receivers", "/v1/positions", "/v1/signals", "/v1/observations/" + id, "/v1/observations/" + id + "/spectrum", "/v1/frequencies/98500000", "/v1/logs/problems"} {
			_, there := cabin.Do("GET", path, nil)
			got := fromCabin[json.RawMessage](reader, path)
			if path != "/v1/me" && path != "/v1/station" && path != "/v1/logs/problems" && path != "/v1/positions" && path != "/v1/signals" && !bytes.Equal(got.Answer, there) {
				t.Errorf("%s: got %.200s, and there it is %.200s", path, got.Answer, there)
			}
		}
		if s := fromCabin[testkit.StationStatus](reader, "/v1/station").Answer; s.StationID != "cabin-station" {
			t.Errorf("%+v", s)
		}

		record := fromCabin[struct{ Recordings []struct{ ID string } }](reader, "/v1/observations/"+id).Answer
		sound := "/v1/recordings/" + record.Recordings[0].ID + "/audio"
		_, there := cabin.Do("GET", sound, nil)
		if code, here := reader.Call("GET", cabinFile+sound, "", nil); code != 200 || !bytes.Equal(here, there) || len(here) < 1000 {
			t.Errorf("%d, %d bytes and not %d", code, len(here), len(there))
		}
		part := w.Owner().Part(cabinFile+sound, "bytes=100-199")
		if part.Code != http.StatusPartialContent || !bytes.Equal(part.Body.Bytes(), there[100:200]) || part.Header().Get("Content-Range") == "" {
			t.Errorf("%d, %d bytes, %v", part.Code, part.Body.Len(), part.Header())
		}

		if len(cabin.Rx.Calls()) != used || len(w.Rx.Calls()) != 0 || len(w.Observations()) != 0 {
			t.Error("reading used a radio, or left a record here")
		}
		if after := must(t, w.Dump); after != before {
			t.Error("reading changed the journal")
		}
		if o := others(reader); len(o) != 1 || o[0].State != "reached" || o[0].StationID != "cabin-station" || o[0].Version != "test" || o[0].AnsweredAt.IsZero() {
			t.Errorf("%+v", o)
		}
	}, func(_, cabin *testkit.World) { radio(cabin) })
}

// BI. Nothing can be started or changed there, and nothing else can be asked.
func TestBI_OnlyListedReadsArePassedOn(t *testing.T) {
	withCabin(t, func(w, cabin *testkit.World, far *testkit.Elsewhere) {
		asked, owner := len(far.Asked()), w.Owner()
		for _, path := range []string{
			"/v1/admin/clients", "/v1/admin/configuration", "/v1/grants/x", "/v1/discussions", "/v1/stations", "/v1/stations/home/read?path=/v1/me", "/v1/together?frequency_hz=1",
			"/v1/jobs/x/live", "/mcp", "/v1/nothing", "/v1/observations/../admin/clients", "/v1/observations/..", "/v1/observations/%2e%2e/spectrum", "/v1/observations//spectrum", "/v1/observations/a%2Fb",
			"//evil.lan/v1/station", "http://evil.lan/v1/station", "/v1/station#x", "/v1/station\r\nX: y", "/v1/recordings/x/audio", "/v1/videos/x/file",
		} {
			owner.Refused(404, "not_found", "GET", cabinRead+url.QueryEscape(path), "", nil)
		}
		for _, path := range []string{"/v1/station", "/v1/recordings/x", "/v1/recordings/../audio"} {
			owner.Refused(404, "not_found", "GET", cabinFile+url.QueryEscape(path), "", nil)
		}
		owner.Refused(400, "invalid_parameter", "GET", "/v1/stations/cabin/read", "", nil)
		owner.Refused(400, "invalid_parameter", "GET", cabinRead+"/v1/observations&limit=5", "", nil)
		if p := owner.Refused(404, "not_found", "GET", "/v1/stations/shed/read?path=/v1/station", "", nil); p.FromStation != "" {
			t.Errorf("%+v", p)
		}
		if n := len(far.Asked()); n != asked {
			t.Errorf("%d requests went there", n-asked)
		}
		for _, r := range far.Asked() {
			if r.Method != http.MethodGet {
				t.Errorf("%s %s", r.Method, r.URL)
			}
		}
		if code, _ := owner.Call("POST", cabinRead+"/v1/jobs", "key-00001", fm); code != 405 || len(cabin.Jobs()) != 0 {
			t.Errorf("%d", code)
		}
	})
}

// BI. What it refuses is passed on as its own answer.
func TestBI_ItsRefusalsAreItsOwn(t *testing.T) {
	withCabin(t, func(w, _ *testkit.World, _ *testkit.Elsewhere) {
		for _, c := range []struct {
			status     int
			code, path string
		}{
			{404, "not_found", "/v1/observations/obs_missing"},
			{400, "invalid_parameter", "/v1/observations?limit=0"},
			{410, "cursor_unknown_journal", "/v1/events?after=" + w.Events()[0].Cursor},
		} {
			if p := w.Owner().Refused(c.status, c.code, "GET", cabinRead+url.QueryEscape(c.path), "", nil); p.FromStation != "cabin" {
				t.Errorf("%+v", p)
			}
		}
		if o := others(w.Owner())[0]; o.State != "reached" {
			t.Errorf("a refusal is an answer: %+v", o)
		}
	})
}

// BI. Not reached is not “nothing received”, and our own part goes on.
func TestBI_NotReachedIsSaid(t *testing.T) {
	withCabin(t, func(w, _ *testkit.World, far *testkit.Elsewhere) {
		owner, last := w.Owner(), w.Now()
		w.Sleep(time.Hour)
		far.Unplug(true)
		unreachable(t, owner, "not_reached")
		if o := others(owner)[0]; o.State != "failed" || o.Reason != "not_reached" || !o.AnsweredAt.Equal(last) || !o.AskedAt.Equal(w.Now()) {
			t.Errorf("%+v", o)
		}
		job := owner.Submit("scan-0001", fm)
		w.Sleep(10 * time.Second)
		if j := owner.Job(job.ID); j.State != "succeeded" {
			t.Errorf("%+v", j)
		}
		far.Unplug(false)
		fromCabin[map[string]any](owner, "/v1/station")
		if o := others(owner)[0]; o.State != "reached" || o.Reason != "" || !o.AnsweredAt.Equal(w.Now()) {
			t.Errorf("%+v", o)
		}

		// It is there and says nothing, or something else.
		far.Answer = func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
		began := w.Now()
		unreachable(t, owner, "not_reached")
		if took := w.Now().Sub(began); took > 20*time.Second {
			t.Errorf("it took %v", took)
		}
		for _, answer := range []string{"", "<html>", `[1]`, `{"a":`} {
			far.Answer = func(out http.ResponseWriter, _ *http.Request) { _, _ = out.Write([]byte(answer)) }
			unreachable(t, owner, "not_understood")
		}
		far.Answer = func(out http.ResponseWriter, _ *http.Request) {
			http.Redirect(out, &http.Request{Method: "GET", URL: &url.URL{Path: "/"}}, "https://evil.lan/", http.StatusFound)
		}
		unreachable(t, owner, "not_understood")
		far.Answer = func(out http.ResponseWriter, _ *http.Request) { out.WriteHeader(500) }
		unreachable(t, owner, "not_understood")
		far.Lead("198.51.100.9")
		w.Sleep(5 * time.Minute) // An open connection would still lead to the old place.
		unreachable(t, owner, "not_private")
	})
}

// BI. The login goes only to whoever has the certificate that the owner compared.
func TestBI_AnotherCertificateGetsNothing(t *testing.T) {
	withCabin(t, func(w, _ *testkit.World, far *testkit.Elsewhere) {
		w.Sleep(5 * time.Minute)
		far.Renew()
		asked := len(far.Asked())
		unreachable(t, w.Owner(), "other_certificate")
		if len(far.Asked()) != asked {
			t.Error("a request with the login reached somebody else")
		}
		// Another fingerprint needs the login anew, so that nobody can point ours at their own server.
		body := adding(far, "")
		delete(body, "login")
		w.Owner().Refused(400, "invalid_parameter", "PUT", cabinAdmin, "", body)
	})
}

func must(t *testing.T, f func() (string, error)) string {
	t.Helper()
	out, err := f()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func simulation(w *testkit.World) {
	w.Cfg.Mode, w.Rx.AsMode = evidence.ModeSimulation, evidence.ModeSimulation
}

// BI. Made-up data never stands beside real data, and a station is not another one of itself.
func TestBI_OtherModeAndItself(t *testing.T) {
	twoStations(t, func(w, _ *testkit.World, far *testkit.Elsewhere, login string) {
		if p := w.Owner().Refused(502, "station_unreachable", "PUT", cabinAdmin, "", adding(far, login)); p.Reason != "other_mode" {
			t.Errorf("%+v", p)
		}
		far.Station = w
		own := w.Enroll("self", "standalone", []string{"observe"}, nil).Secret
		if p := w.Owner().Refused(502, "station_unreachable", "PUT", cabinAdmin, "", adding(far, own)); p.Reason != "itself" {
			t.Errorf("%+v", p)
		}
		if o := others(w.Owner()); len(o) != 0 {
			t.Errorf("%+v", o)
		}
	}, func(_, cabin *testkit.World) { simulation(cabin) })
}

func text(v any) string { raw, _ := json.Marshal(v); return string(raw) }

func hasAny(s string, parts ...string) bool {
	for _, p := range parts {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}
