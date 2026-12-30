// Package race tests the script behind `task code:race` with real Go, on a small repository in a
// temporary folder.
package race

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const scenarios = `package scenario

import (
	"fmt"
	"os"
	"syscall"
	"testing"
)

func TestA(t *testing.T) { t.Run("part", func(*testing.T) { fmt.Print("no line end") }) }
func TestB(t *testing.T) {}
func TestC(t *testing.T) {
	if os.Getenv("BREAK") == "fail" {
		t.Error("C is broken")
	}
}
func TestD(t *testing.T) {}
func TestE(t *testing.T) {
	if os.Getenv("BREAK") == "leave" {
		syscall.Exit(0) // Ends the whole program as if all were well.
	}
}
func BenchmarkF(b *testing.B) {}
`

const other = `package other

import (
	"os"
	"testing"
)

func TestOther(t *testing.T) {
	if os.Getenv("BREAK") == "other" {
		t.Error("other is broken")
	}
}
`

const radio = `package hackrf

import (
	"os"
	"testing"
)

func TestG(t *testing.T) {}
func TestH(t *testing.T) {
	if os.Getenv("BREAK") == "radio" {
		t.Error("H is broken")
	}
}
func TestI(t *testing.T) {}
`

func TestEveryScenarioRunsOnceOrTheScriptFails(t *testing.T) {
	script, err := os.ReadFile(filepath.Join(testkit.Root(), "tools", "race", "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod": "module example.org/small\n\ngo 1.27\n", "tools/race/run.sh": string(script),
		"tests/scenario/a_test.go": scenarios, "other/other_test.go": other,
		"internal/receiver/hackrf/a_test.go": radio,
		"internal/atsc/a_test.go":            "package atsc\n\nimport \"testing\"\n\nfunc TestJ(*testing.T) {}\n",
		"internal/sstv/a_test.go":            "package sstv\n\nimport \"testing\"\n\nfunc TestK(*testing.T) {}\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		broken string
		fails  bool
		says   string
	}{
		{"", false, "all 5 tests ended"},
		{"", false, "all 3 tests ended"},
		{"fail", true, "C is broken"},
		{"radio", true, "H is broken"},
		{"leave", true, "< TestE"},
		{"other", true, "all but the scenarios"},
	} {
		t.Run("broken "+c.broken, func(t *testing.T) {
			cmd := exec.Command("sh", filepath.Join(dir, "tools", "race", "run.sh"))
			cmd.Env = append(os.Environ(), "BREAK="+c.broken)
			out, err := cmd.CombinedOutput()
			if (err != nil) != c.fails || !strings.Contains(string(out), c.says) {
				t.Errorf("ended with %v, and should say %q:\n%s", err, c.says, out)
			}
		})
	}
}
