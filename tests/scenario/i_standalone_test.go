package scenario

import (
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestI_StandaloneClientIsIsolated(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Rx.Took = 20 * time.Second
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("mycelis")
		g := broker.Mint("mint-run-1", testkit.ForRun("run-1", "submit", "observe", "cancel"))
		agent := w.As(g.Token)
		weather := w.Enroll("weather", "standalone", []string{"observe", "submit", "cancel"}, []string{"fm_baseline"})
		solo := w.As(weather.Secret)

		mine, theirs := solo.Submit("scan-0001", fm), agent.Submit("scan-0001", fm)
		w.Sleep(25 * time.Second)
		if j := solo.Job(mine.ID); j.State != "succeeded" || j.Attribution != (testkit.Attribution{ClientID: weather.ID}) {
			t.Errorf("job %+v", j)
		}
		for _, c := range []struct {
			who testkit.Caller
			id  string
		}{{solo, theirs.ID}, {agent, mine.ID}, {broker, mine.ID}} {
			c.who.Refused(404, "not_found", "GET", "/v1/jobs/"+c.id, "", nil)
			c.who.Refused(404, "not_found", "POST", "/v1/jobs/"+c.id+"/cancel", "", nil)
			for _, j := range testkit.Want[struct{ Jobs []testkit.Job }](c.who, 200, "GET", "/v1/jobs", "", nil).Jobs {
				if j.ID == c.id {
					t.Errorf("job %s is listed for a stranger", c.id)
				}
			}
		}
		solo.Refused(403, "forbidden", "GET", "/v1/grants/"+g.ID, "", nil)

		// Evidence is shared. Whose it was is not.
		w.Sleep(20 * time.Second)
		recorded := 0
		for _, e := range testkit.Want[testkit.EventPage](solo, 200, "GET", "/v1/events?limit=1000", "", nil).Events {
			if e.RunID != "" || e.GrantID != "" || e.ClientID != "" && e.ClientID != weather.ID {
				t.Errorf("event names a stranger: %+v", e)
			}
			if strings.HasPrefix(e.Type, "job.") && e.JobID != mine.ID || strings.HasPrefix(e.Type, "grant.") {
				t.Errorf("event about a stranger's work: %+v", e)
			}
			if e.Type == "observation.recorded" {
				recorded++
			}
		}
		if recorded != 2 {
			t.Errorf("%d recorded events, want 2", recorded)
		}
	})
}

func TestI_RevokingOneLeavesTheOther(t *testing.T) {
	for _, revokeSolo := range []bool{true, false} {
		world(t, func(w *testkit.World) {
			w.Cfg.Duties = nil
			w.Rx.Took = 20 * time.Second
			w.Start()
			defer w.Stop()
			mycelis, broker := w.Broker("mycelis")
			agent := w.As(broker.Mint("mint-run-1", testkit.ForRun("run-1", "submit", "observe")).Token)
			weather := w.Enroll("weather", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"})
			solo := w.As(weather.Secret)
			gone, stays, id := agent, solo, mycelis.ID
			if revokeSolo {
				gone, stays, id = solo, agent, weather.ID
			}
			running := gone.Submit("scan-0001", fm)
			queued, kept := gone.Submit("scan-0002", fm), stays.Submit("scan-0001", fm)
			w.Sleep(time.Second)
			for range 2 {
				if c := testkit.Want[testkit.Client](w.Owner(), 200, "POST", "/v1/admin/clients/"+id+"/revoke", "", nil); c.State != "revoked" {
					t.Errorf("client %+v", c)
				}
			}
			gone.Refused(401, "unauthenticated", "GET", "/v1/station", "", nil)
			if !revokeSolo {
				broker.Refused(401, "unauthenticated", "GET", "/v1/station", "", nil)
			}
			w.Sleep(25 * time.Second)
			for _, j := range []testkit.Job{running, queued} {
				if j = w.Owner().Job(j.ID); j.State != "cancelled" || j.Reason != "client_revoked" {
					t.Errorf("job %+v", j)
				}
			}
			if j := stays.Job(kept.ID); j.State != "succeeded" {
				t.Errorf("the other client's job %+v", j)
			}
		})
	}
}

func TestI_EnrollmentRules(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer func() { w.Stop() }()
		enroll := func(name, kind string, scopes, profiles []string) map[string]any {
			return map[string]any{"name": name, "kind": kind, "scopes": scopes, "profiles": profiles}
		}
		none := []string{}
		admin := w.Enroll("laptop", "owner", none, none)
		remote := w.As(admin.Secret)
		testkit.Want[testkit.Client](remote, 201, "POST", "/v1/admin/clients", "", enroll("from-afar", "standalone", none, none))
		remote.Refused(403, "forbidden", "POST", "/v1/admin/clients", "", enroll("second-owner", "owner", none, none))
		w.Owner().Refused(409, "invalid_state", "POST", "/v1/admin/clients", "", enroll("laptop", "broker", none, none))
		w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/admin/clients", "", enroll("x", "owner", []string{"observe"}, none))
		w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/admin/clients", "", enroll("x", "broker", []string{"admin"}, none))
		w.Owner().Refused(400, "invalid_parameter", "POST", "/v1/admin/clients", "", enroll("x", "broker", none, []string{"no_such"}))

		w.Stop()
		w.Start()
		testkit.Want[any](remote, 200, "GET", "/v1/admin/clients", "", nil) // Logins survive a restart.
		testkit.Want[testkit.Client](w.Owner(), 200, "POST", "/v1/admin/clients/"+admin.ID+"/revoke", "", nil)
		remote.Refused(401, "unauthenticated", "GET", "/v1/admin/clients", "", nil)
		w.Enroll("laptop", "owner", none, none) // A revoked name is free again.

		raw, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(raw, admin.Secret) {
			t.Error("the journal holds a secret in the clear")
		}
	})
}
