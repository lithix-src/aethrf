// Package branches runs taskfiles/branches.sh, which `task branch:…` uses, in copies of a made-up
// repository. It checks that only a branch whose every commit is in main can ever be deleted.
package branches

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type copies struct {
	t            *testing.T
	github, work string
}

func newCopies(t *testing.T) copies {
	dir := t.TempDir()
	c := copies{t, filepath.Join(dir, "github.git"), filepath.Join(dir, "work")}
	c.git(dir, "init", "-q", "--bare", "-b", "main", c.github)
	c.git(dir, "clone", "-q", c.github, c.work)
	c.git(c.work, "switch", "-q", "-C", "main")
	c.commit("first")
	c.git(c.work, "push", "-q", "-u", "origin", "main")
	return c
}

func (c copies) command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com")
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (c copies) git(dir string, args ...string) string {
	c.t.Helper()
	out, err := c.command(dir, "git", args...)
	if err != nil {
		c.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return out
}

func (c copies) commit(text string) {
	c.t.Helper()
	c.git(c.work, "commit", "-q", "--allow-empty", "-m", text)
}

// branch makes a branch with one commit and publishes it. The working copy is on main afterwards.
func (c copies) branch(name string, merged bool) {
	c.t.Helper()
	c.git(c.work, "switch", "-q", "-c", name)
	c.commit("work on " + name)
	c.git(c.work, "push", "-q", "-u", "origin", name)
	c.git(c.work, "switch", "-q", "main")
	if merged {
		c.git(c.work, "merge", "-q", "--no-ff", "-m", "merge "+name, name)
		c.git(c.work, "push", "-q", "origin", "main")
	}
}

func (c copies) run(dir, action string) (string, error) {
	script, err := filepath.Abs("../../taskfiles/branches.sh")
	if err != nil {
		c.t.Fatal(err)
	}
	return c.command(dir, "sh", script, action)
}

func (c copies) must(action string) string {
	c.t.Helper()
	out, err := c.run(c.work, action)
	if err != nil {
		c.t.Fatalf("%s: %v\n%s", action, err, out)
	}
	return out
}

func (c copies) names(dir string) string {
	c.t.Helper()
	return strings.Join(strings.Fields(c.git(dir, "for-each-ref", "refs/heads", "--format=%(refname:lstrip=2)")), " ")
}

func (c copies) stay(dir, want string) {
	c.t.Helper()
	if got := c.names(dir); got != want {
		c.t.Errorf("the branches are %q, not %q", got, want)
	}
}

func TestListSaysWhatIsInMainAndChangesNothing(t *testing.T) {
	c := newCopies(t)
	c.branch("done/one", true)
	c.branch("open", false)
	out := c.must("list")
	for _, line := range []string{"done/one: all of it is in main", "open: 1 commit that main does not have"} {
		if !strings.Contains(out, line) {
			t.Errorf("%q is missing in:\n%s", line, out)
		}
	}
	c.stay(c.github, "done/one main open")
	c.stay(c.work, "done/one main open")
}

func TestCleanDeletesOnlyWhatMainHas(t *testing.T) {
	c := newCopies(t)
	c.branch("done/one", true)
	c.branch("open", false)
	c.must("clean")
	c.stay(c.github, "main open")
	c.stay(c.work, "main open")
	c.must("clean") // Nothing is left to do, and that is no error.
}

// What was pushed to a branch after its merge is in no other place.
func TestABranchThatWentOnAfterItsMergeStays(t *testing.T) {
	c := newCopies(t)
	c.branch("again", true)
	c.git(c.work, "switch", "-q", "again")
	c.commit("more")
	c.git(c.work, "push", "-q", "origin", "again")
	c.git(c.work, "switch", "-q", "main")
	c.must("clean")
	c.stay(c.github, "again main")
	c.stay(c.work, "again main")
}

func TestWorkThatWasNeverPushedStays(t *testing.T) {
	c := newCopies(t)
	c.branch("half", true)
	c.git(c.work, "switch", "-q", "half")
	c.commit("only here")
	c.git(c.work, "switch", "-q", "main")
	c.must("clean")
	c.stay(c.github, "main")
	c.stay(c.work, "half main")
}

func TestTheBranchInUseStaysHere(t *testing.T) {
	c := newCopies(t)
	c.branch("current", true)
	c.branch("elsewhere", true)
	c.git(c.work, "worktree", "add", "-q", filepath.Join(t.TempDir(), "tree"), "elsewhere")
	c.git(c.work, "switch", "-q", "current")
	c.must("clean")
	c.stay(c.github, "main")
	c.stay(c.work, "current elsewhere main")
}

// A copy without the whole history cannot tell, so it must not decide.
func TestAShortenedCopyIsRefused(t *testing.T) {
	c := newCopies(t)
	c.branch("done", true)
	short := filepath.Join(t.TempDir(), "short")
	c.git(c.work, "clone", "-q", "--depth", "1", "--no-single-branch", "file://"+c.github, short)
	for _, action := range []string{"list", "clean"} {
		if out, err := c.run(short, action); err == nil || !strings.Contains(out, "git fetch --unshallow") {
			t.Errorf("%s was not refused: %v\n%s", action, err, out)
		}
	}
	c.stay(c.github, "done main")
}
