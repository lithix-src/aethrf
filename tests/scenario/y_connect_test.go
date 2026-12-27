package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// Scenario Y: an owner connects an agent from the page.

const agentAccess = "/v1/admin/agent-access"

func mcpShown(w *testkit.World) bool {
	return testkit.Get[struct {
		Network struct{ MCP bool }
	}](w, "/v1/admin/configuration", nil).Network.MCP
}

func TestY_AgentAccessIsSwitchedWithoutARestart(t *testing.T) {
	addr := freeAddress(t)
	owner := bootWith(t, func(c *config.Config) { c.Network.Listen = addr })
	base := "http://" + addr
	eventually(t, "the port answers", func() bool { return status(&http.Client{}, base+"/v1/health", "") == 200 })
	for _, step := range []struct {
		body string
		want int
	}{{"", http.StatusNotFound}, {`{"mcp":true}`, http.StatusUnauthorized}, {`{"mcp":false}`, http.StatusNotFound}} {
		if step.body != "" {
			req, err := http.NewRequest(http.MethodPut, "http://localhost"+agentAccess, strings.NewReader(step.body))
			if err != nil {
				t.Fatal(err)
			}
			resp, err := owner.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("%s: %d", step.body, resp.StatusCode)
			}
		}
		if resp, body := fetch(t, "POST", base+"/mcp"); resp.StatusCode != step.want {
			t.Errorf("after %q: %d %s, want %d", step.body, resp.StatusCode, body, step.want)
		}
	}
}

func TestY_AgentAccessIsKeptAndOnlyOwnersChangeIt(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Network.Listen = "127.0.0.1:0"
		w.Start()
		on, off := map[string]bool{"mcp": true}, map[string]bool{"mcp": false}
		if mcpShown(w) {
			t.Error("on by default")
		}
		manager := w.As(w.Enroll("manager", "broker", testkit.AllScopes, nil).Secret)
		manager.Refused(403, "forbidden", "PUT", agentAccess, "", on)
		w.Owner().Refused(400, "invalid_parameter", "PUT", agentAccess, "", map[string]bool{})
		testkit.Want[any](w.Owner(), 200, "PUT", agentAccess, "", on)
		w.Stop()
		w.Start()
		if !mcpShown(w) {
			t.Error("forgotten after a restart")
		}
		w.Stop()
		// An edit to the config is newer than the page's change.
		w.Cfg.MCP.Enabled = true
		w.Start()
		testkit.Want[any](w.Owner(), 200, "PUT", agentAccess, "", off)
		if mcpShown(w) {
			t.Error("still on after it was turned off")
		}
		w.Stop()
		w.Cfg.MCP.Enabled = false
		w.Start()
		defer w.Stop()
		if mcpShown(w) {
			t.Error("on again")
		}
		if n := len(w.Events("agent_access.changed")); n != 2 {
			t.Errorf("%d events, want 2", n)
		}
	})
}

func TestY_ALoginSaysWhenItWasLastUsed(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		type login struct {
			ID   string
			Last *time.Time `json:"last_used_at"`
		}
		last := func(id string) *time.Time {
			for _, c := range testkit.Get[struct{ Clients []login }](w, "/v1/admin/clients", nil).Clients {
				if c.ID == id {
					return c.Last
				}
			}
			t.Fatalf("no login %s", id)
			return nil
		}
		agent := w.Enroll("my-agent", "standalone", []string{"observe"}, nil)
		if at := last(agent.ID); at != nil {
			t.Errorf("used at %v before it was used", at)
		}
		w.Sleep(time.Minute)
		testkit.Use[args](w.Agent(agent.Secret), "aetherrf_get_status", args{})
		first := last(agent.ID)
		if first == nil || time.Since(*first) > time.Second {
			t.Fatalf("used at %v, now %v", first, time.Now())
		}
		w.Sleep(time.Minute)
		if at := last(agent.ID); at == nil || !at.Equal(*first) {
			t.Errorf("used at %v, want %v: nobody used it since", at, first)
		}

		// What an agent does with a grant is not a use of the login that minted it.
		system, broker := w.Broker("system")
		token := broker.Mint("mint-0001", testkit.ForRun("run", "observe")).Token
		minted := last(system.ID)
		w.Sleep(time.Minute)
		testkit.Use[args](w.Agent(token), "aetherrf_get_status", args{})
		if at := last(system.ID); minted == nil || at == nil || !at.Equal(*minted) {
			t.Errorf("the broker's login was used at %v, want %v", at, minted)
		}
	})
}
