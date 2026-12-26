package config

import (
	"strings"
	"testing"
)

const bare = "station_id: s\nmode: hackrf\ndata_dir: /tmp/x\n"

func TestNetworkIsClosedByDefault(t *testing.T) {
	c, err := Parse([]byte(bare), func(string) string { return "" })
	if err != nil || c.Network.Listen != "" || c.Policy.AllowManualOverrides {
		t.Errorf("got %+v, %v", c, err)
	}
}

func TestNetworkNeedsProtection(t *testing.T) {
	for in, want := range map[string]string{
		"listen: 127.0.0.1:8437":                          "",
		"listen: '[::1]:8437'":                            "",
		"listen: localhost:8437":                          "",
		"listen: 0.0.0.0:8437":                            "tls_cert",
		"listen: ':8437'":                                 "tls_cert",
		"listen: station.lan:8437":                        "tls_cert",
		"listen: 0.0.0.0:8437, allow_plaintext: true":     "",
		"listen: 0.0.0.0:8437, tls_cert: /c, tls_key: /k": "",
		"listen: 0.0.0.0:8437, tls_cert: /c":              "tls_key",
		"listen: 0.0.0.0:8437, tls_cert: c, tls_key: /k":  "absolute",
		"listen: 127.0.0.1":                               "listen",
		"listen: 127.0.0.1:0":                             "listen",
		"tls_cert: /c, tls_key: /k":                       "listen",
		"listen: 127.0.0.1:8437, allow_plain: true":       "allow_plain",
	} {
		_, err := Parse([]byte(bare+"network: { "+in+" }\n"), func(string) string { return "" })
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", in, err, want)
		}
	}
}

func TestNetworkFromTheEnvironment(t *testing.T) {
	env := map[string]string{"AETHERRF_LISTEN": "0.0.0.0:8437", "AETHERRF_ALLOW_PLAINTEXT": "true"}
	c, err := Parse([]byte(bare), func(k string) string { return env[k] })
	if err != nil || c.Network.Listen != "0.0.0.0:8437" || !c.Network.AllowPlaintext {
		t.Errorf("got %+v, %v", c.Network, err)
	}
	env["AETHERRF_ALLOW_PLAINTEXT"] = "maybe"
	if _, err := Parse([]byte(bare), func(k string) string { return env[k] }); err == nil {
		t.Error("accepted AETHERRF_ALLOW_PLAINTEXT=maybe")
	}
}

func TestAgentsAreOffUnlessTurnedOn(t *testing.T) {
	for _, c := range []struct {
		name, yaml, env string
		want            bool
	}{
		{"default", "", "", false},
		{"file", "mcp: { enabled: true }\n", "", true},
		{"environment", "", "true", true},
		{"environment wins", "mcp: { enabled: true }\n", "false", false},
	} {
		got, err := Parse([]byte(minimal+c.yaml), func(k string) string {
			if k == "AETHERRF_MCP" {
				return c.env
			}
			return ""
		})
		if err != nil || got.MCP.Enabled != c.want {
			t.Errorf("%s: %v, %v", c.name, got.MCP.Enabled, err)
		}
	}
	if _, err := Parse([]byte(minimal), func(k string) string {
		if k == "AETHERRF_MCP" {
			return "maybe"
		}
		return ""
	}); err == nil {
		t.Error("a switch that is neither on nor off was accepted")
	}
}
