// Package voice checks what the container that hears and speaks is allowed.
package voice

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// What is said must not be able to leave, whatever the program there does.
func TestTheContainerIsClosed(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(testkit.Root(), "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Services map[string]struct {
			NetworkMode string   `yaml:"network_mode"`
			CapDrop     []string `yaml:"cap_drop"`
			ReadOnly    bool     `yaml:"read_only"`
			Security    []string `yaml:"security_opt"`
			Volumes     []string `yaml:"volumes"`
			Ports       []string `yaml:"ports"`
			Devices     []string `yaml:"devices"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if station := f.Services["station"]; !slices.Contains(station.Volumes, "voices:/var/lib/aetherrf-speech") {
		t.Error("the station has nowhere to put the voices")
	}
	s, ok := f.Services["speech"]
	if !ok || s.NetworkMode != "none" || !s.ReadOnly || strings.Join(s.CapDrop, "") != "ALL" || len(s.Security) != 1 ||
		strings.Join(s.Volumes, " ") != "speech:/run/aetherrf-speech voices:/usr/share/aetherrf-speech:ro" || len(s.Ports) > 0 || len(s.Devices) > 0 {
		t.Errorf("%+v", s)
	}
}
