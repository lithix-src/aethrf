package scenario

import (
	"net/http"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	connectionPath = "/v1/admin/connections/model"
	windows        = "http://host.docker.internal:11434/v1"
)

type tried struct {
	URL    string
	Answer modelList
}

func lookFor(c testkit.Caller, body map[string]any) []tried {
	return testkit.Want[struct{ Tried []tried }](c, http.StatusOK, "POST", "/v1/admin/connections/search", "", body).Tried
}

func setAddress(c testkit.Caller, body map[string]any) connection {
	return testkit.Want[connection](c, http.StatusOK, "PUT", connectionPath, "", body)
}

// onWindows is Ollama as a container finds it: under one of its computer's names only.
func onWindows() *testkit.Model {
	return &testkit.Model{Kind: "ollama", Hosts: map[string]string{"host.docker.internal": "192.168.127.254"}, Listens: "192.168.127.254:11434"}
}

// withoutConnection runs a station that nobody told about a model.
func withoutConnection(t *testing.T, m *testkit.Model, f func(w *testkit.World)) {
	t.Helper()
	world(t, func(w *testkit.World) {
		w.Model = m
		m.Serve(w.T)
		w.Start()
		defer w.Stop()
		f(w)
	})
}

// X. An owner sets it all up without a file: find, choose, use. It works at once, and after a restart.
func TestX_SetUpWithoutAFile(t *testing.T) {
	m := onWindows()
	withoutConnection(t, m, func(w *testkit.World) {
		calls := len(w.Rx.Calls())
		if len(m.Dialed()) != 0 {
			t.Error("it looked without being asked")
		}
		all := lookFor(w.Owner(), map[string]any{"program": "ollama"})
		if all[0].URL != windows || all[0].Answer.State != "listed" || all[0].Answer.Server != "ollama" || len(all[0].Answer.Models) != 4 {
			t.Fatalf("%+v", all)
		}
		for _, other := range all[1:] {
			if other.Answer.State != "failed" || other.Answer.Problem == nil || other.Answer.Problem.Reason == "" || !strings.Contains(other.URL, ":11434/v1") {
				t.Errorf("%+v", other)
			}
		}
		if len(all) < 3 || len(connections(w.Owner())) != 0 || m.Loaded() {
			t.Errorf("a search changes something, or tries too little: %+v", all)
		}
		c := setAddress(w.Owner(), map[string]any{"url": all[0].URL, "model": testkit.GoodModel})
		if c.URL != windows || c.URLSource != "chosen" || c.Model != testkit.GoodModel || c.Source != "chosen" || c.HasKey || m.Loaded() {
			t.Errorf("%+v", c)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("setting up a model used the receiver")
		}
		w.Stop()
		w.Start()
		if c := connections(w.Owner()); len(c) != 1 || c[0].URL != windows || c[0].Model != testkit.GoodModel || c[0].URLSource != "chosen" {
			t.Errorf("after a restart: %+v", c)
		}
		testkit.Want[connection](w.Owner(), http.StatusAccepted, "POST", connectionPath+"/test", "", nil)
		if e := w.Events("connection.changed"); len(e) != 1 || e[0].ClientID != "owner" || strings.Contains(string(e[0].Data), "docker") {
			t.Errorf("%+v", e)
		}
		testkit.Want[struct{}](w.Owner(), http.StatusNoContent, "DELETE", connectionPath, "", nil)
		if c := connections(w.Owner()); len(c) != 0 {
			t.Errorf("after it was forgotten: %+v", c)
		}
		w.Owner().Refused(http.StatusNotFound, "not_found", "DELETE", connectionPath, "", nil)
	})
}

// X. An address can be typed in a short form, and one that nobody may use is refused or fails.
func TestX_TypedAddresses(t *testing.T) {
	m := onWindows()
	withoutConnection(t, m, func(w *testkit.World) {
		for typed, want := range map[string]string{
			"192.168.127.254": "http://192.168.127.254:11434/v1", "192.168.127.254:11434": "http://192.168.127.254:11434/v1",
			"http://192.168.127.254:11434/": "http://192.168.127.254:11434/v1", "http://192.168.127.254:11434/v1/": "http://192.168.127.254:11434/v1",
		} {
			if all := lookFor(w.Owner(), map[string]any{"program": "ollama", "url": " " + typed + " "}); len(all) != 1 || all[0].URL != want || all[0].Answer.State != "listed" {
				t.Errorf("%q: %+v", typed, all)
			}
		}
		dialed := len(m.Dialed())
		for _, outside := range []string{"http://203.0.113.9/v1", "https://203.0.113.9/v1", "http://169.254.169.254/v1"} {
			if all := lookFor(w.Owner(), map[string]any{"program": "other", "url": outside}); len(all) != 1 || all[0].Answer.Problem == nil || all[0].Answer.Problem.Reason != "public_address" {
				t.Errorf("%q: %+v", outside, all)
			}
		}
		if len(m.Dialed()) != dialed {
			t.Errorf("connected to %v", m.Dialed()[dialed:])
		}
		for _, bad := range []string{"", "file:///etc/passwd", "http://name:word@192.168.1.2/v1", "http://192.168.1.2/v1?key=x", "http://", "two words"} {
			w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "PUT", connectionPath, "", map[string]any{"url": bad})
			w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "POST", "/v1/admin/connections/search", "", map[string]any{"program": "ollama", "url": bad})
		}
		w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "POST", "/v1/admin/connections/search", "", map[string]any{"program": "other"})
	})
}

// X. A login that is not an owner cannot decide where evidence goes, whatever its level.
func TestX_OnlyOwnersSetAnAddress(t *testing.T) {
	m := onWindows()
	withoutConnection(t, m, func(w *testkit.World) {
		setAddress(w.Owner(), map[string]any{"url": windows})
		manager := w.As(w.Enroll("manager", "standalone", []string{"observe", "audit", "manage"}, nil).Secret)
		manager.Refused(http.StatusForbidden, "forbidden", "PUT", connectionPath, "", map[string]any{"url": "http://192.168.1.66/v1"})
		manager.Refused(http.StatusForbidden, "forbidden", "DELETE", connectionPath, "", nil)
		manager.Refused(http.StatusForbidden, "forbidden", "POST", "/v1/admin/connections/search", "", map[string]any{"program": "ollama"})
		if c := connections(manager); len(c) != 1 || c[0].URL != windows || len(m.Dialed()) != 0 {
			t.Errorf("%+v", c)
		}
	})
}

// X. The page takes the place of AETHERRF_MODEL_URL, and never of the file. A key stays with its own address.
func TestX_ThePageAndTheConfiguration(t *testing.T) {
	m := &testkit.Model{Kind: "ollama"}
	preset := func(c *config.Connection) { c.Name, c.Preset, c.KeyEnv, c.Key = "model", true, "MY_KEY", modelKey }
	withModel(t, m, preset, func(w *testkit.World) {
		configured := connections(w.Owner())[0]
		if configured.URLSource != "config" || !configured.HasKey {
			t.Errorf("%+v", configured)
		}
		w.Owner().Refused(http.StatusConflict, "invalid_state", "DELETE", connectionPath, "", nil)
		if c := setAddress(w.Owner(), map[string]any{"url": "http://other.lan:11434/v1"}); c.HasKey || c.Model != "" || c.URLSource != "chosen" {
			t.Errorf("%+v", c)
		}
		testkit.Want[modelList](w.Owner(), http.StatusOK, "POST", connectionPath+"/models", "", nil)
		for _, c := range m.Calls() {
			if c.Key != "" {
				t.Error("the key went to another address")
			}
		}
		w.Stop()
		w.Cfg.Connections[0].URL = "http://new.lan:11434/v1"
		w.Start()
		if c := connections(w.Owner())[0]; c.URL != "http://new.lan:11434/v1" || c.URLSource != "config" || c.Model != "test-model" {
			t.Errorf("after an edit: %+v", c)
		}
		setAddress(w.Owner(), map[string]any{"url": windows})
		testkit.Want[struct{}](w.Owner(), http.StatusNoContent, "DELETE", connectionPath, "", nil)
		if c := connections(w.Owner())[0]; c.URL != "http://new.lan:11434/v1" || !c.HasKey {
			t.Errorf("after it was forgotten: %+v", c)
		}
	})
	withModel(t, m, nil, func(w *testkit.World) {
		path := "/v1/admin/connections/local-model"
		w.Owner().Refused(http.StatusConflict, "invalid_state", "PUT", path, "", map[string]any{"url": windows})
		w.Owner().Refused(http.StatusConflict, "invalid_state", "DELETE", path, "", nil)
		if c := connections(w.Owner()); len(c) != 1 || c[0].URL != "http://model.lan:8000/v1" {
			t.Errorf("%+v", c)
		}
	})
}

// X. Nobody has to set a context in Ollama: the station asks for enough, and never for less than there is.
func TestX_TheStationAsksOllamaForEnoughContext(t *testing.T) {
	for given, want := range map[int]string{4096: `"num_ctx":16384`, 32768: `"num_ctx":32768`} {
		m := &testkit.Model{Kind: "ollama", Context: given}
		withModel(t, m, noModel, func(w *testkit.World) {
			choose(w.Owner(), testkit.GoodModel)
			if c := try(w); c.Test.State != "ready" {
				t.Errorf("%d: %+v", given, c.Test)
			}
			asked := 0
			for _, c := range m.Calls() {
				if strings.HasSuffix(c.Path, "/chat/completions") {
					t.Errorf("%d: it used the API that cannot say how much", given)
				}
				if c.Path == "/api/chat" {
					asked++
					if !strings.Contains(c.Body, want) {
						t.Errorf("%d: %.300s", given, c.Body)
					}
				}
			}
			if asked == 0 {
				t.Errorf("%d: nobody asked it", given)
			}
		})
	}
}
