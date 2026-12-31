package gh

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The stand-in answers like GitHub, and keeps what it was asked to change in the file "asked".
const settings = `#!/bin/sh
[ "$1" = --version ] && { echo "gh version 2.89.0 (2026-03-26)"; exit 0; }
case "$*" in
  *--method*) echo "$*" >>"$HOME/asked"; [ -z "$GH_TEST_REFUSED" ] || { echo "HTTP 403" >&2; exit 1; }
    case "$*" in *--input*) cat >>"$HOME/asked" ;; esac ;;
  *rulesets*) echo "$GH_TEST_RULESET" ;;
esac
`

func protect(t *testing.T, env ...string) (asked, out string, err error) {
	t.Helper()
	c := newComputer(t)
	c.write("bin/gh", settings, 0o700)
	c.write("home/.config/gh-profiles/aethrf/hosts.yml", "github.com:\n    oauth_token: made-up\n", 0o600)
	script, err := filepath.Abs("../../taskfiles/protect.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", script)
	cmd.Dir = c.dir
	cmd.Env = append([]string{"PATH=" + filepath.Join(c.dir, "bin") + ":/usr/bin:/bin", "HOME=" + filepath.Join(c.dir, "home")}, env...)
	raw, err := cmd.CombinedOutput()
	file, _ := os.ReadFile(filepath.Join(c.dir, "home/asked"))
	return string(file), string(raw), err
}

func TestVersionTagsAreLocked(t *testing.T) {
	asked, out, err := protect(t)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	has(t, asked, "--method POST repos/{owner}/{repo}/rulesets --input -", `"target": "tag"`, `"enforcement": "active"`,
		`"refs/tags/v*"`, `{"type": "update"}`, `{"type": "deletion"}`, `"bypass_actors": []`,
		"--method PUT repos/{owner}/{repo}/immutable-releases")
	if strings.Contains(asked, "creation") {
		t.Errorf("no version could be published any more:\n%s", asked)
	}
}

func TestLockingAgainChangesTheSameRule(t *testing.T) {
	asked, out, err := protect(t, "GH_TEST_RULESET=42")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	has(t, asked, "--method PUT repos/{owner}/{repo}/rulesets/42 --input -")
	if strings.Contains(asked, "POST") {
		t.Errorf("it made a second rule:\n%s", asked)
	}
}

func TestARefusalIsNoSuccess(t *testing.T) {
	_, out, err := protect(t, "GH_TEST_REFUSED=yes")
	if err == nil || strings.Contains(out, "locked") {
		t.Errorf("GitHub refused, and it said otherwise: %v\n%s", err, out)
	}
}
