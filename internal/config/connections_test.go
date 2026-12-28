package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

const station = "station_id: s\nmode: simulation\ndata_dir: /d\n"

func TestConnections(t *testing.T) {
	env := map[string]string{"MY_KEY": "secret-1", "AETHERRF_MODEL_URL": "http://127.0.0.1:1234/v1/", "AETHERRF_MODEL_NAME": "m2", "AETHERRF_MODEL_KEY": "secret-2"}
	c, err := Parse([]byte(station+`agent_connections:
  - { name: gpu, type: openai_compatible, url: "http://gpu.lan:8000/v1", model: m1, key_env: MY_KEY, timeout: 5m }
`), func(k string) string { return env[k] })
	if err != nil || len(c.Connections) != 2 {
		t.Fatalf("%+v, %v", c.Connections, err)
	}
	a, b := c.Connections[0], c.Connections[1]
	if a.Key != "secret-1" || a.Level != "read" || a.Timeout != 5*time.Minute || a.AllowPublic {
		t.Error("the file's connection is wrong")
	}
	if b.Name != "model" || b.URL != "http://127.0.0.1:1234/v1" || b.Model != "m2" || b.Key != "secret-2" {
		t.Error("the environment's connection is wrong")
	}
	raw, _ := json.Marshal(c)
	if all := fmt.Sprintf("%v %+v %#v %s", c, c, c, raw); strings.Contains(all, "secret-") {
		t.Errorf("a key is printed: %s", all)
	}
}

func TestBadConnections(t *testing.T) {
	good := map[string]string{"name": "m", "type": "openai_compatible", "url": "http://h/v1", "model": "x"}
	for _, bad := range [][2]string{
		{"name", "Big Name"}, {"type", "mycelis"}, {"url", "h:80"}, {"url", "ftp://h/"}, {"url", "http://me:hunter2@h/v1"},
		{"url", "http://h/v1?key=hunter2"}, {"model", ""}, {"level", "operate"}, {"timeout", "1s"}, {"key", "hunter2"},
	} {
		text := station + "agent_connections:\n  - {"
		for k, v := range good {
			if k != bad[0] {
				text += fmt.Sprintf(" %s: %q,", k, v)
			}
		}
		_, err := Parse([]byte(text+fmt.Sprintf(" %s: %q }\n", bad[0], bad[1])), func(string) string { return "" })
		if err == nil || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%v: %v", bad, err)
		}
	}
}

// The model can be chosen on the page, so it may be left out.
func TestAConnectionWithoutAModel(t *testing.T) {
	c, err := Parse([]byte(station+"agent_connections:\n  - { name: desk, type: openai_compatible, url: \"http://desk.lan/v1\" }\n"),
		func(k string) string { return map[string]string{"AETHERRF_MODEL_URL": "http://127.0.0.1:11434/v1"}[k] })
	if err != nil || len(c.Connections) != 2 || c.Connections[0].Model != "" || c.Connections[1].Model != "" {
		t.Errorf("%+v, %v", c.Connections, err)
	}
}

func TestAddress(t *testing.T) {
	for typed, want := range map[string]string{
		"desk.lan": "http://desk.lan:11434/v1", "desk.lan:80": "http://desk.lan:80/v1", "https://desk.lan": "https://desk.lan/v1",
		"http://desk.lan/api/v1/": "http://desk.lan:11434/api/v1", "[fd00::1]": "http://[fd00::1]:11434/v1",
		"": "", "http://": "", "ftp://desk.lan": "", "http://me:secret@desk.lan": "", "desk.lan/v1?key=1": "",
	} {
		got, err := Address(typed, "11434")
		if got != want || (err == nil) != (want != "") || err != nil && strings.Contains(err.Error(), "secret") {
			t.Errorf("%q: %q, %v", typed, got, err)
		}
	}
}
