// Package update tests `task update`: getting the newest main, and copying the records before the new
// version starts. Git is real, on repositories in a temporary folder. Docker is a stand-in.
package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func script(name string) string { return filepath.Join(testkit.Root(), "tools", "update", name) }

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o700); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.org",
		"-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commit(t *testing.T, dir, file, text string) {
	t.Helper()
	write(t, filepath.Join(dir, file), text)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "change "+file)
}

// clone makes a copy of a repository that then gets a newer main.
func clone(t *testing.T) (origin, copied string) {
	t.Helper()
	dir := t.TempDir()
	origin, copied = filepath.Join(dir, "origin"), filepath.Join(dir, "copy")
	write(t, filepath.Join(origin, "code"), "one\n")
	git(t, origin, "init", "-q", "-b", "main")
	commit(t, origin, "other", "one\n")
	git(t, dir, "clone", "-q", origin, copied)
	commit(t, origin, "code", "two\n")
	return origin, copied
}

func getMain(t *testing.T, dir string) (string, bool) {
	t.Helper()
	cmd := exec.Command("sh", script("get-main.sh"))
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

func TestItGetsTheNewestMain(t *testing.T) {
	origin, dir := clone(t)
	commit(t, origin, "changes/new.md", "# New\n\n## Added\n\n- A thing.\n\n## Upgrading\n\n- Do this first.\n\n## Handoff\n\nRan.\n")
	write(t, filepath.Join(dir, "config/station.yaml"), "own\n") // Not known to git, so no reason to stop.
	out, ok := getMain(t, dir)
	if !ok || git(t, dir, "rev-parse", "HEAD") != git(t, origin, "rev-parse", "main") {
		t.Fatalf("not updated: %s", out)
	}
	if !strings.Contains(out, "Do this first.") || strings.Contains(out, "A thing.") || strings.Contains(out, "Ran.") {
		t.Errorf("should show only what to know when upgrading: %s", out)
	}
	if read(t, filepath.Join(dir, "config/station.yaml")) != "own\n" {
		t.Error("changed the settings")
	}
	if out, ok = getMain(t, dir); !ok || !strings.Contains(out, "already") {
		t.Errorf("a second time: %s", out)
	}
}

func TestItLeavesAnotherBranchOrVersionForMain(t *testing.T) {
	for name, leave := range map[string][]string{
		"branch": {"switch", "-qc", "mine"}, "version": {"switch", "-q", "--detach", "HEAD"},
	} {
		origin, dir := clone(t)
		git(t, dir, leave...)
		if name == "branch" {
			commit(t, dir, "mine", "work\n")
		}
		out, ok := getMain(t, dir)
		if !ok || git(t, dir, "branch", "--show-current") != "main" ||
			git(t, dir, "rev-parse", "HEAD") != git(t, origin, "rev-parse", "main") {
			t.Errorf("%s: not on the newest main: %s", name, out)
		}
		if name == "branch" && git(t, dir, "show", "mine:mine") != "work" {
			t.Error("the branch lost its work")
		}
	}
}

// Whatever could lose something stops it, says why, and leaves the folder as it was.
func TestItStopsBeforeAnythingIsLost(t *testing.T) {
	for name, c := range map[string]struct {
		prepare func(t *testing.T, origin, dir string)
		says    string
	}{
		"changed file": {func(t *testing.T, _, dir string) { write(t, filepath.Join(dir, "other"), "mine\n") }, "other"},
		"staged file": {func(t *testing.T, _, dir string) {
			write(t, filepath.Join(dir, "added"), "mine\n")
			git(t, dir, "add", "added")
		}, "added"},
		"own commit on main": {func(t *testing.T, _, dir string) { commit(t, dir, "mine", "work\n") }, "of its own"},
		"own commit on main, from a branch": {func(t *testing.T, _, dir string) {
			commit(t, dir, "mine", "work\n")
			git(t, dir, "switch", "-qc", "branch")
		}, "of its own"},
		"commit on no branch": {func(t *testing.T, _, dir string) {
			git(t, dir, "switch", "-q", "--detach")
			commit(t, dir, "mine", "work\n")
		}, "no branch"},
		"file in the way": {func(t *testing.T, origin, dir string) {
			commit(t, origin, "new", "theirs\n")
			write(t, filepath.Join(dir, "new"), "mine\n")
		}, "new"},
		"file in the way, from a branch": {func(t *testing.T, origin, dir string) {
			git(t, dir, "switch", "-qc", "branch")
			commit(t, origin, "new", "theirs\n")
			write(t, filepath.Join(dir, "new"), "mine\n")
		}, "new"},
		"main is open in another folder": {func(t *testing.T, _, dir string) {
			git(t, dir, "switch", "-qc", "branch")
			git(t, dir, "worktree", "add", "-q", dir+"-main", "main")
		}, "git refused"},
		"no connection": {func(t *testing.T, origin, _ string) {
			if err := os.Rename(origin, origin+"-gone"); err != nil {
				t.Fatal(err)
			}
		}, "could not be reached"},
	} {
		t.Run(name, func(t *testing.T) {
			origin, dir := clone(t)
			c.prepare(t, origin, dir)
			state := func() string {
				return git(t, dir, "rev-parse", "HEAD") + git(t, dir, "branch", "--show-current") +
					git(t, dir, "status", "--porcelain") + git(t, dir, "diff", "HEAD")
			}
			before := state()
			out, ok := getMain(t, dir)
			if ok || !strings.Contains(out, c.says) {
				t.Errorf("ended with %v and said: %s", ok, out)
			}
			if after := state(); after != before {
				t.Errorf("was\n%s\nis\n%s", before, after)
			}
		})
	}
}

// The files of the new version may do it differently, so they take over once they are here.
func TestTheNewVersionStartsItself(t *testing.T) {
	text := read(t, filepath.Join(testkit.Root(), "taskfiles", "station.yml"))
	_, text, _ = strings.Cut(text, "\n  update:\n")
	text, _, _ = strings.Cut(text, "\n\n")
	get, renew := strings.Index(text, "tools/update/get-main.sh"), strings.Index(text, ".TASK_EXE}}\" station:renew")
	if get < 0 || renew < get {
		t.Errorf("update is\n%s", text)
	}
}
