// Package voice runs taskfiles/voice.sh, which `task voice:…` uses, and checks what the
// container that hears and speaks is allowed.
package voice

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestSpeechIsTurnedOnAndOff(t *testing.T) {
	const before = "# A comment stays.\nCOMPOSE_FILE=compose.yaml:compose.network.yaml\nAETHERRF_MCP=true\n"
	dir := t.TempDir()
	env := filepath.Join(dir, ".env")
	run := func(arg string) error {
		cmd := exec.Command("sh", filepath.Join(testkit.Root(), "taskfiles", "voice.sh"), arg)
		cmd.Dir = dir
		return cmd.Run()
	}
	if run("on") == nil {
		t.Error("it needs no .env")
	}
	if err := os.WriteFile(env, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	want := func(text string) {
		t.Helper()
		if got, err := os.ReadFile(env); err != nil || string(got) != text {
			t.Errorf("%v\n%s", err, got)
		}
	}
	for range 2 {
		if err := run("on"); err != nil {
			t.Fatal(err)
		}
		want(strings.Replace(before, "network.yaml", "network.yaml:compose.voice.yaml", 1))
	}
	if err := run("off"); err != nil {
		t.Fatal(err)
	}
	want(before)
	if run("maybe") == nil {
		t.Error("it takes anything")
	}
}

// What is said must not be able to leave, whatever the program there does.
func TestTheContainerIsClosed(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(testkit.Root(), "compose.voice.yaml"))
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
	s, ok := f.Services["speech"]
	if !ok || s.NetworkMode != "none" || !s.ReadOnly || strings.Join(s.CapDrop, "") != "ALL" || len(s.Security) != 1 ||
		strings.Join(s.Volumes, "") != "speech:/run/aetherrf-speech" || len(s.Ports) > 0 || len(s.Devices) > 0 {
		t.Errorf("%+v", s)
	}
}
