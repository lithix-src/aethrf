package scenario

import (
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestManage_TrustedClientRunsTheStation(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		soma := w.Enroll("soma", "broker", []string{"observe", "submit", "audit", "manage"}, nil)
		manager := w.As(soma.Secret)
		duty := map[string]any{"profile_id": "fm_baseline", "cadence_seconds": 60}
		testkit.Want[testkit.Duty](manager, 200, "PUT", "/v1/admin/duties/night", "", duty)
		testkit.Want[any](manager, 200, "PUT", "/v1/admin/retention", "",
			map[string]int{"spectra_seconds": 86400, "observations_seconds": 86400, "events_seconds": 86400})
		if code, _ := manager.Call("DELETE", "/v1/admin/duties/night", "", nil); code != 204 {
			t.Errorf("delete answered %d", code)
		}
		// Everyone can see that it happened. An owner or auditor can see who did it.
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		for who, c := range map[string]testkit.Caller{soma.ID: w.Owner(), "": reader} {
			seen := 0
			for _, e := range testkit.Want[testkit.EventPage](c, 200, "GET", "/v1/events?limit=1000", "", nil).Events {
				if e.DutyID == "night" && e.JobID == "" || e.Type == "retention.changed" {
					seen++
					if e.ClientID != who {
						t.Errorf("%s names %q, want %q", e.Type, e.ClientID, who)
					}
				}
			}
			if seen != 3 {
				t.Errorf("%d management events, want 3", seen)
			}
		}
		if e := w.Events("duty.registered"); e[0].DutyID != "fm" || e[0].ClientID != "" {
			t.Errorf("the config's own duty is attributed to a client: %+v", e[0])
		}
		testkit.Want[any](w.Owner(), 200, "POST", stopPath, "", nil)
		if e := w.Events("station.held"); len(e) != 1 || e[0].ClientID != "owner" {
			t.Errorf("held events %+v", e)
		}
	})
}

func TestManage_NoClientCanRaisePermissions(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		soma := w.Enroll("soma", "broker", append([]string{"audit", "manage"}, testkit.AllScopes...), []string{"fm_baseline"})
		manager := w.As(soma.Secret)
		manager.Refused(403, "forbidden", "POST", "/v1/admin/clients", "",
			map[string]any{"name": "friend", "kind": "standalone", "scopes": []string{"manage"}, "profiles": []string{}})
		manager.Refused(403, "forbidden", "POST", "/v1/admin/clients/"+soma.ID+"/revoke", "", nil)
		manager.Refused(403, "forbidden", "POST", stopPath, "", nil)
		manager.Refused(403, "forbidden", "DELETE", stopPath, "", nil)
		manager.Refused(400, "invalid_parameter", "POST", "/v1/grants", "mint-manager", testkit.ForRun("run-1", "manage"))
		w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/grants", "mint-manager", testkit.ForRun("run-1", "audit"))
		agent := w.As(manager.Mint("mint-agent", testkit.ForRun("run-1", "observe", "submit")).Token)
		agent.Refused(403, "forbidden", "GET", "/v1/admin/retention", "", nil)

		testkit.Want[testkit.Client](w.Owner(), 200, "POST", "/v1/admin/clients/"+soma.ID+"/revoke", "", nil)
		manager.Refused(401, "unauthenticated", "GET", "/v1/admin/retention", "", nil)
	})
}

func TestManage_AuditSeesEverythingAndTouchesNothing(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		other, broker := w.Broker("other")
		g := broker.Mint("mint-run-1", testkit.ForRun("run-1", "submit"))
		j := w.As(g.Token).Submit("scan-0001", fm)
		// It holds cancel and is a broker, but neither the job nor the grant is its own.
		soma := w.Enroll("soma", "broker", []string{"observe", "cancel", "audit"}, nil)
		auditor := w.As(soma.Secret)
		if a := auditor.Job(j.ID); a.ClientID != other.ID || a.RunID != "run-1" {
			t.Errorf("job %+v", a)
		}
		testkit.Want[testkit.Grant](auditor, 200, "GET", "/v1/grants/"+g.ID, "", nil)
		auditor.Refused(403, "forbidden", "POST", "/v1/jobs/"+j.ID+"/cancel", "", nil)
		auditor.Refused(403, "forbidden", "POST", "/v1/grants/"+g.ID+"/revoke", "", nil)
		w.Sleep(20 * time.Second)
		if got := w.Owner().Job(j.ID); got.State != "succeeded" {
			t.Errorf("job %+v", got)
		}
		page := testkit.Want[testkit.EventPage](auditor, 200, "GET", "/v1/events?limit=1000", "", nil)
		if len(page.Events) != len(w.Events()) {
			t.Errorf("the auditor sees %d events, the owner %d", len(page.Events), len(w.Events()))
		}
		type settings struct{ Policy, Network map[string]any }
		if c := testkit.Want[settings](auditor, 200, "GET", "/v1/admin/configuration", "", nil); c.Network["open"] != false || c.Policy["allow_manual_overrides"] != false {
			t.Errorf("configuration %+v", c)
		}
		clients := testkit.Want[struct{ Clients []testkit.Client }](auditor, 200, "GET", "/v1/admin/clients", "", nil).Clients
		if len(clients) != 2 || clients[0].Secret != "" {
			t.Errorf("clients %+v", clients)
		}
	})
}

func TestManage_LevelsAreNamedSetsOfScopes(t *testing.T) {
	want := map[string][]string{
		"read":    {"observe"},
		"operate": {"cancel", "observe", "submit"},
		"manage":  {"audit", "cancel", "manage", "observe", "submit"},
		"full":    {"audit", "cancel", "manage", "observe", "override_rf_params", "submit"},
	}
	world(t, func(w *testkit.World) {
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("extra"))
		w.Start()
		defer w.Stop()
		for level, scopes := range want {
			c := testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "",
				map[string]any{"name": level, "kind": "standalone", "level": level})
			if c.Level != level || !slices.Equal(c.Scopes, scopes) || !slices.Equal(c.Profiles, []string{"extra", "fm_baseline"}) {
				t.Errorf("%s: %+v", level, c)
			}
		}
		narrow := testkit.Want[testkit.Client](w.Owner(), 201, "POST", "/v1/admin/clients", "",
			map[string]any{"name": "narrow", "kind": "broker", "level": "full", "profiles": []string{"extra"}})
		if !slices.Equal(narrow.Profiles, []string{"extra"}) {
			t.Errorf("narrow %+v", narrow)
		}
		if c := w.Enroll("custom", "standalone", []string{"observe", "submit"}, nil); c.Level != "" {
			t.Errorf("custom %+v", c)
		}
		type level struct {
			Level  string
			Scopes []string
		}
		caps := testkit.Get[struct {
			Levels []level `json:"permission_levels"`
		}](w, "/v1/capabilities", nil)
		if len(caps.Levels) != 4 || caps.Levels[0].Level != "read" || caps.Levels[3].Level != "full" {
			t.Errorf("levels %+v", caps.Levels)
		}
		for _, l := range caps.Levels {
			if !slices.Equal(l.Scopes, want[l.Level]) {
				t.Errorf("%+v, want %v", l, want[l.Level])
			}
		}
	})
}
