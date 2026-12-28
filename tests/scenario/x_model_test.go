package scenario

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type connection struct {
	Name, URL, Model string
	HasKey           bool   `json:"has_key"`
	Source           string `json:"model_source"`
	URLSource        string `json:"url_source"`
	About            *modelEntry
	Test             *struct {
		State, Summary string
		StartedAt      time.Time `json:"started_at"`
		FinishedAt     time.Time `json:"finished_at"`
		Available      []string  `json:"available_models"`
		Checks         []struct{ ID, State, Reason, Detail, Advice string }
	}
}

func (c connection) check(id string) (state, reason, advice string) {
	for _, one := range c.Test.Checks {
		if one.ID == id {
			return one.State, one.Reason, one.Advice
		}
	}
	return "", "", ""
}

const modelKey = "sk-very-secret"

func modelConnection() config.Connection {
	return config.Connection{
		Name: "local-model", Type: config.OpenAICompatible, URL: "http://model.lan:8000/v1", Model: "test-model",
		Level: "read", Timeout: time.Minute,
	}
}

// withModel runs a station with one connection.
func withModel(t *testing.T, m *testkit.Model, change func(*config.Connection), f func(w *testkit.World)) {
	t.Helper()
	world(t, func(w *testkit.World) {
		c := modelConnection()
		if change != nil {
			change(&c)
		}
		serve(w, m, c, f)
	})
}

// connected is the same with a station that was changed before.
func connected(w *testkit.World, m *testkit.Model, f func(w *testkit.World)) {
	w.T.Helper()
	serve(w, m, modelConnection(), f)
}

func serve(w *testkit.World, m *testkit.Model, c config.Connection, f func(w *testkit.World)) {
	w.T.Helper()
	w.Cfg.Connections = []config.Connection{c}
	w.Model = m
	m.Serve(w.T)
	w.Start()
	defer w.Stop()
	f(w)
}

func connections(c testkit.Caller) []connection {
	return testkit.Want[struct{ Connections []connection }](c, http.StatusOK, "GET", "/v1/admin/connections", "", nil).Connections
}

const testPath = "/v1/admin/connections/local-model/test"

// try runs a test to its end.
func try(w *testkit.World) connection {
	w.T.Helper()
	testkit.Want[connection](w.Owner(), http.StatusAccepted, "POST", testPath, "", nil)
	for range 60 {
		if c := connections(w.Owner())[0]; c.Test.State != "testing" {
			return c
		}
		w.Sleep(10 * time.Second)
	}
	w.T.Fatal("the test never ends")
	return connection{}
}

// X. No connection is a normal state.
func TestX_NoneIsNormal(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		if c := connections(w.Owner()); c == nil || len(c) != 0 {
			t.Errorf("%+v", c)
		}
		w.Owner().Refused(http.StatusNotFound, "not_found", "POST", testPath, "", nil)
		if s := testkit.Get[struct{ Journal struct{ State string } }](w, "/v1/station", nil); s.Journal.State != "ok" {
			t.Errorf("%+v", s)
		}
	})
}

// X. A model that works is recognized, and nothing about it leaks.
func TestX_AModelThatWorks(t *testing.T) {
	m := &testkit.Model{Key: modelKey}
	withModel(t, m, func(c *config.Connection) { c.KeyEnv, c.Key = "MY_KEY", modelKey }, func(w *testkit.World) {
		if c := connections(w.Owner())[0]; c.Test != nil || !c.HasKey || len(m.Dialed()) != 0 {
			t.Errorf("before anyone asked: %+v, %v", c, m.Dialed())
		}
		c := try(w)
		if c.Test.State != "ready" || c.Test.FinishedAt.Before(c.Test.StartedAt) || len(c.Test.Checks) != 5 {
			t.Fatalf("%+v", c.Test)
		}
		for _, one := range c.Test.Checks {
			if one.State != "passed" {
				t.Errorf("%+v", one)
			}
		}
		for _, call := range m.Calls() {
			if call.Key != modelKey || strings.Contains(call.Body, "test-station") || strings.Contains(call.Body, "MHz") {
				t.Errorf("%+v", call)
			}
		}
		_, raw := w.Owner().Call("GET", "/v1/admin/connections", "", nil)
		if strings.Contains(string(raw)+w.Logged(), modelKey) {
			t.Error("the key is in an answer or in the log")
		}
		if d := m.Dialed(); slices.ContainsFunc(d, func(a string) bool { return a != "192.168.1.20:8000" }) {
			t.Errorf("connected to %v", d)
		}
	})
}

// X. Each problem is named, with what to do.
func TestX_EachProblemIsNamed(t *testing.T) {
	for name, c := range map[string]struct {
		model  *testkit.Model
		change func(*config.Connection)
		state  string
		check  string
		reason string
	}{
		"not there":        {&testkit.Model{Down: true}, nil, "failed", "server", "refused"},
		"unknown name":     {&testkit.Model{}, func(c *config.Connection) { c.URL = "http://nowhere.lan/v1" }, "failed", "server", "no_such_host"},
		"hangs":            {&testkit.Model{Hangs: true}, nil, "failed", "server", "no_answer"},
		"another program":  {&testkit.Model{}, func(c *config.Connection) { c.URL = "http://model.lan:8000" }, "failed", "server", "not_an_api"},
		"sends elsewhere":  {&testkit.Model{Redirect: "http://203.0.113.9/v1/models"}, nil, "failed", "server", "not_an_api"},
		"broken":           {&testkit.Model{Status: 500, Key: modelKey}, func(c *config.Connection) { c.Key = modelKey }, "failed", "server", "server_error"},
		"key refused":      {&testkit.Model{Key: "another"}, func(c *config.Connection) { c.Key = modelKey }, "failed", "server", "key_refused"},
		"key not set":      {&testkit.Model{}, func(c *config.Connection) { c.KeyEnv = "MY_KEY" }, "failed", "server", "key_missing"},
		"on the internet":  {&testkit.Model{Address: "203.0.113.9"}, nil, "failed", "server", "public_address"},
		"cloud metadata":   {&testkit.Model{Address: "169.254.169.254"}, nil, "failed", "server", "public_address"},
		"open on internet": {&testkit.Model{Address: "203.0.113.9"}, func(c *config.Connection) { c.AllowPublic = true }, "failed", "server", "not_encrypted"},
		"another model":    {&testkit.Model{Names: []string{"llama", "qwen"}}, nil, "failed", "model", "model_missing"},
		"no tools":         {&testkit.Model{NoTools: true}, nil, "limited", "tools", "no_tool_call"},
		"tools turned off": {&testkit.Model{RefusesTools: true}, nil, "limited", "tools", "tools_refused"},
		"malformed":        {&testkit.Model{BadArguments: true}, nil, "limited", "tools", "bad_arguments"},
		"does not listen":  {&testkit.Model{Ignores: true}, nil, "limited", "tools", "ignored_result"},
		"forgets":          {&testkit.Model{Context: 4096}, nil, "limited", "context", "small_context"},
		"silent about it":  {&testkit.Model{HidesUsage: true}, nil, "ready", "context", "not_reported"},
	} {
		t.Run(name, func(t *testing.T) {
			m := c.model
			withModel(t, m, c.change, func(w *testkit.World) {
				got := try(w)
				state, reason, advice := got.check(c.check)
				if got.Test.State != c.state || reason != c.reason || advice == "" || state == "passed" || state == "waiting" {
					t.Errorf("%+v", got.Test)
				}
				if c.reason == "model_missing" && !slices.Equal(got.Test.Available, m.Names) {
					t.Errorf("it offers %v", got.Test.Available)
				}
				if (c.reason == "public_address" || c.reason == "not_encrypted") && len(m.Dialed()) != 0 {
					t.Errorf("connected to %v", m.Dialed())
				}
				if _, raw := w.Owner().Call("GET", "/v1/admin/connections", "", nil); strings.Contains(string(raw)+w.Logged(), modelKey) {
					t.Error("the key is in an answer or in the log")
				}
			})
		})
	}
}

// X. A model that hangs delays no duty, runs one test at a time, and does not keep the
// station from stopping.
func TestX_AHangingModelDelaysNothing(t *testing.T) {
	m := &testkit.Model{Hangs: true}
	withModel(t, m, nil, func(w *testkit.World) {
		first := testkit.Want[connection](w.Owner(), http.StatusAccepted, "POST", testPath, "", nil)
		second := testkit.Want[connection](w.Owner(), http.StatusAccepted, "POST", testPath, "", nil)
		if first.Test.State != "testing" || !second.Test.StartedAt.Equal(first.Test.StartedAt) || len(m.Calls()) > 1 {
			t.Errorf("%+v, then %+v", first.Test, second.Test)
		}
		w.Sleep(5 * time.Minute)
		records := w.Records()
		for i := 1; i < len(records); i++ {
			if d := records[i-1].StartedAt.Sub(records[i].StartedAt); d != time.Minute {
				t.Errorf("a duty ran %v after the one before", d)
			}
		}
		testkit.Want[connection](w.Owner(), http.StatusAccepted, "POST", testPath, "", nil)
	})
}

// X. Only owners and trusted clients see and test connections, and no agent.
func TestX_WhoMay(t *testing.T) {
	withModel(t, &testkit.Model{}, nil, func(w *testkit.World) {
		calls := len(w.Rx.Calls())
		enroll := func(name string, scopes ...string) testkit.Caller {
			return w.As(w.Enroll(name, "standalone", scopes, nil).Secret)
		}
		reader, auditor, manager := enroll("reader", "observe"), enroll("auditor", "observe", "audit"), enroll("manager", "manage")
		reader.Refused(http.StatusForbidden, "forbidden", "GET", "/v1/admin/connections", "", nil)
		reader.Refused(http.StatusForbidden, "forbidden", "POST", testPath, "", nil)
		if len(connections(auditor)) != 1 {
			t.Error("audit does not see the connection")
		}
		auditor.Refused(http.StatusForbidden, "forbidden", "POST", testPath, "", nil)
		testkit.Want[connection](manager, http.StatusAccepted, "POST", testPath, "", nil)
		if len(w.Rx.Calls()) != calls {
			t.Error("a test used the receiver")
		}
	})
}
