package config

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func problem(t *testing.T, yaml string, env map[string]string) string {
	t.Helper()
	_, err := Parse([]byte(yaml), func(k string) string { return env[k] })
	if err == nil {
		t.Fatalf("this was accepted:\n%s", yaml)
	}
	return err.Error()
}

// The first line of minimal is empty, so station_id is on line 2 and an added line is number 11.
func TestMistakesSayWhereAndWhatIsRight(t *testing.T) {
	edit := func(old, repl string) string { return strings.Replace(minimal, old, repl, 1) }
	for name, c := range map[string]struct {
		yaml string
		want []string
	}{
		"misspelled section":  {minimal + "retentoin: {}\n", []string{"line 11: ", `"retentoin"`, `"retention"`}},
		"misspelled setting":  {minimal + "retention:\n  spektra: 7d\n", []string{"line 12: ", `"retention.spektra"`, `"spectra"`}},
		"in a list":           {edit("bin_width_hz", "bin_width"), []string{"line 8: ", `"bin_width_hz"`}},
		"in the wrong place":  {minimal + "spectra: 7d\n", []string{"line 11: ", `"retention.spectra"`}},
		"nothing like it":     {minimal + "zebra: 1\n", []string{"line 11: ", `"zebra"`}},
		"no duration":         {minimal + "retention:\n  events: 5 minutes\n", []string{"line 12: ", "5 minutes", "90d"}},
		"no number":           {edit("88000000", "88 MHz"), []string{"line 8: ", "88 MHz", "whole number"}},
		"neither yes nor no":  {minimal + "mcp: { enabled: maybe }\n", []string{"line 11: ", "maybe", "true or false"}},
		"a value, no section": {minimal + "network: 8437\n", []string{"line 11: ", "8437"}},
		"wrong value":         {edit("hackrf", "live"), []string{"line 3: ", "mode"}},
		"wrong range":         {minimal + "retention:\n  events: 0s\n", []string{"line 12: ", "retention.events"}},
		"in a profile":        {edit("88000000", "118000000"), []string{"line 8: ", "start_hz"}},
		"in a duty":           {edit("5m", "10s"), []string{"line 10: ", "cadence"}},
		"in a connection":     {minimal + "agent_connections:\n  - { name: desk, type: soma, url: \"http://10.0.0.2/v1\" }\n", []string{"line 12: ", "soma"}},
		"a tab":               {minimal + "retention:\n\tevents: 5m\n", []string{"line 12", "tab"}},
		"twice":               {minimal + "mode: simulation\n", []string{"line 11: ", `"mode"`, "line 3"}},
	} {
		got := problem(t, c.yaml, nil)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: %q is missing in: %s", name, w, got)
			}
		}
		if strings.Contains(got, "struct") || strings.Contains(got, "!!") || strings.Contains(got, "config.") {
			t.Errorf("%s: words of the program in: %s", name, got)
		}
	}
}

func TestAllMistakesAreNamedAtOnce(t *testing.T) {
	got := problem(t, minimal+"zebra: 1\nretention:\n  spektra: 7d\n  events: soon\n", nil)
	for _, w := range []string{"line 11: ", "line 13: ", "line 14: "} {
		if !strings.Contains(got, w) {
			t.Errorf("%q is missing in: %s", w, got)
		}
	}
	got = problem(t, strings.Replace(minimal, "hackrf", "live", 1)+"heartbeat: 1h\n", nil)
	if !strings.Contains(got, "line 3: ") || !strings.Contains(got, "line 11: ") {
		t.Errorf("one is missing in: %s", got)
	}
}

func TestAMistakeInTheEnvironmentNamesItsVariable(t *testing.T) {
	got := problem(t, minimal, map[string]string{"AETHERRF_MODE": "live"})
	if !strings.Contains(got, "AETHERRF_MODE: ") || strings.Contains(got, "line 3") {
		t.Errorf("got: %s", got)
	}
}

func TestOnlyTheNameAndTheModeAreNeeded(t *testing.T) {
	c, err := Parse([]byte("station_id: roof\nmode: hackrf\n"), none)
	if err != nil {
		t.Fatal(err)
	}
	if c.DataDir != "/var/lib/aetherrf" || c.Socket != "/run/aetherrf/aetherrf.sock" {
		t.Errorf("paths %q, %q", c.DataDir, c.Socket)
	}
	// Another data directory keeps the socket with it, as before.
	env := func(k string) string { return map[string]string{"AETHERRF_DATA_DIR": "/data"}[k] }
	if c, err = Parse([]byte("station_id: roof\nmode: hackrf\n"), env); err != nil || c.Socket != "/data/aetherrf.sock" {
		t.Errorf("%q, %v", c.Socket, err)
	}
}

func TestTheFormatHasANumber(t *testing.T) {
	if _, err := Parse([]byte("version: 1\n"+minimal), none); err != nil {
		t.Error(err)
	}
	// A newer file has settings that this program does not know. Only the version matters then.
	got := problem(t, "version: 2\nzebra: 1\n"+minimal, nil)
	if !strings.Contains(got, "newer") || strings.Contains(got, "zebra") {
		t.Errorf("got: %s", got)
	}
	if got = problem(t, "version: 0\n"+minimal, nil); !strings.Contains(got, "line 1: ") {
		t.Errorf("got: %s", got)
	}
}

func TestItSaysWhatTheEnvironmentReplaces(t *testing.T) {
	c, err := Parse([]byte(minimal), func(k string) string {
		return map[string]string{"AETHERRF_STATION_ID": "shed", "AETHERRF_MODEL_KEY": "secret"}[k]
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(c.FromEnvironment, " "); got != "AETHERRF_STATION_ID" {
		t.Errorf("got %q", got)
	}
}

func TestTheFileInTheDocumentWorks(t *testing.T) {
	raw, err := os.ReadFile("../../docs/CONFIGURATION.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(raw), "```yaml\nversion: 1\n")
	sample, _, found := strings.Cut(rest, "```")
	if !found {
		t.Fatal("there is no complete file in it")
	}
	if c, err := Parse([]byte("version: 1\n"+sample), none); err != nil || len(c.Duties) == 0 {
		t.Errorf("%+v, %v", c, err)
	}
}

// The starting file has the optional sections as comments. Each has to work once its # is gone.
func TestTheOptionalSettingsOfTheStartingFileWork(t *testing.T) {
	raw, err := os.ReadFile("../../deploy/aetherrf.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	// A comment for people starts with a capital letter, a setting never does.
	setting := regexp.MustCompile(`(?m)^( *)# ( *(?:- )?[a-z{])`)
	if n := len(setting.FindAll(raw, -1)); n < 15 {
		t.Errorf("found only %d optional settings", n)
	}
	c, err := Parse(setting.ReplaceAll(raw, []byte("$1$2")), none)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Connections) == 0 || len(c.Research.Services) == 0 || !c.MCP.Enabled || c.Limits.Size == "" {
		t.Errorf("%+v", c)
	}
}
