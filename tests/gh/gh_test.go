// Package gh runs taskfiles/gh.sh, which `task gh:…` uses, against a stand-in for the GitHub
// CLI. It checks that a call can only ever use the login of the named profile.
package gh

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The stand-in says which login it would use, and prints each argument on a line of its own.
const standIn = `#!/bin/sh
[ "$1" = --version ] && { echo "gh version ${GH_TEST_VERSION:-2.89.0} (2026-03-26)"; exit 0; }
[ "$3" = --help ] && { echo "$GH_TEST_HELP"; exit 0; }
echo "dir=$GH_CONFIG_DIR token=$GH_TOKEN$GITHUB_TOKEN$GH_ENTERPRISE_TOKEN$GITHUB_ENTERPRISE_TOKEN"
for a; do echo "<$a>"; done
case "$1 $2" in
  "auth login") echo "github.com: {user: someone}" >"$GH_CONFIG_DIR/hosts.yml" ;;
  "auth status") [ -s "$GH_CONFIG_DIR/hosts.yml" ] ;;
esac
`

type computer struct {
	t   *testing.T
	dir string
	env []string
}

func newComputer(t *testing.T, env ...string) computer {
	c := computer{t, t.TempDir(), env}
	c.write("bin/gh", standIn, 0o700)
	c.write("home/.config/gh/hosts.yml", "github.com: {user: another}\n", 0o600)
	if out, err := exec.Command("git", "init", "-q", "-b", "work", c.dir).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return c
}

func (c computer) write(name, text string, mode os.FileMode) {
	c.t.Helper()
	path := filepath.Join(c.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		c.t.Fatal(err)
	}
}

func (c computer) profiles() string { return filepath.Join(c.dir, "home/.config/gh-profiles") }

func (c computer) run(args ...string) (string, error) {
	script, err := filepath.Abs("../../taskfiles/gh.sh")
	if err != nil {
		c.t.Fatal(err)
	}
	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Dir = c.dir
	cmd.Env = append([]string{"PATH=" + filepath.Join(c.dir, "bin") + ":/usr/bin:/bin", "HOME=" + filepath.Join(c.dir, "home")}, c.env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (c computer) must(args ...string) string {
	c.t.Helper()
	out, err := c.run(args...)
	if err != nil {
		c.t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return out
}

// refused runs something that must stop before gh is asked to do anything.
func (c computer) refused(why string, args ...string) {
	c.t.Helper()
	out, err := c.run(args...)
	if err == nil || strings.Contains(out, "dir=") {
		c.t.Errorf("%v %v was not refused:\n%s", c.env, args, out)
	}
	has(c.t, out, why)
}

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in:\n%s", part, text)
		}
	}
}

func TestALoginStaysInItsProfile(t *testing.T) {
	c := newComputer(t)
	out := c.must("login", "--web")
	dir := filepath.Join(c.profiles(), "aethrf")
	has(t, out, "dir="+dir+" token=\n<auth>\n<login>\n<--hostname>\n<github.com>\n<--git-protocol>\n<ssh>\n<--web>\n")
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Errorf("others can open the profile: %v", info.Mode())
	}
	global := filepath.Join(c.dir, "home/.config/gh")
	raw, err := os.ReadFile(filepath.Join(global, "hosts.yml"))
	files, _ := os.ReadDir(global)
	if err != nil || string(raw) != "github.com: {user: another}\n" || len(files) != 1 {
		t.Errorf("the shared configuration changed: %q, %v, %v", raw, files, err)
	}
}

// gh would offer to upload an SSH key, and fail if another account or repository has it.
func TestALoginLeavesKeysAlone(t *testing.T) {
	c := newComputer(t, "GH_TEST_HELP=      --skip-ssh-key   Skip generate/upload SSH key prompt")
	has(t, c.must("login", "--web"), "<ssh>\n<--skip-ssh-key>\n<--web>\n")
	c = newComputer(t, "GH_TEST_HELP=      --web") // Before 2.48 it has no such option.
	if out := c.must("login"); strings.Contains(out, "skip-ssh-key") {
		t.Errorf("an unknown option was used:\n%s", out)
	}
}

func TestATokenInTheEnvironmentIsNotUsed(t *testing.T) {
	c := newComputer(t, "GH_TOKEN=a", "GITHUB_TOKEN=b", "GH_ENTERPRISE_TOKEN=c", "GITHUB_ENTERPRISE_TOKEN=d")
	c.must("login")
	has(t, c.must("run", "api", "user"), " token=\n")
}

func TestArgumentsArriveAsTheyWere(t *testing.T) {
	c := newComputer(t)
	c.must("login")
	has(t, c.must("run", "pr", "list", "--search", `a "b" $(id)`, ""), "<pr>\n<list>\n<--search>\n<a \"b\" $(id)>\n<>\n")
	c.refused("task gh:run -- pr list", "run")
}

func TestProfilesAndTheirFolderCanBeChosen(t *testing.T) {
	other := t.TempDir()
	c := newComputer(t, "GH_PROFILE=mycelis", "GH_PROFILES_DIR="+other)
	c.must("login")
	has(t, c.must("run", "api", "user"), "dir="+filepath.Join(other, "mycelis")+" ")
	c.env[1] = "GH_PROFILES_DIR=profiles"
	c.refused("absolute", "login") // It would end up in the repository.
}

func TestANameCannotLeaveTheFolder(t *testing.T) {
	for _, name := range []string{"..", ".hidden", "../gh", "a/b", "-x", "a b", "a\nb", "ä", "$(id)", strings.Repeat("a", 65)} {
		c := newComputer(t, "GH_PROFILE="+name)
		for _, task := range []string{"login", "status", "list", "run", "pr-create"} {
			c.refused("GH_PROFILE", task, "x")
		}
		if _, err := os.Stat(c.profiles()); err == nil {
			t.Errorf("%q made a folder", name)
		}
	}
	for _, name := range []string{"a", "A.b_c-9", strings.Repeat("a", 64)} {
		newComputer(t, "GH_PROFILE="+name).must("login")
	}
}

func TestStatusSaysWhoAndWhatToDo(t *testing.T) {
	c := newComputer(t)
	dir := filepath.Join(c.profiles(), "aethrf")
	out, err := c.run("status")
	if err == nil {
		t.Error("nobody is signed in, and it did not fail")
	}
	has(t, out, "Profile: aethrf", "GH_CONFIG_DIR: "+dir, "<auth>\n<status>\n", "task gh:login")
	if _, err := os.Stat(dir); err == nil {
		t.Error("asking made the profile")
	}
	c.must("login")
	if out := c.must("status"); strings.Contains(out, "task gh:login") {
		t.Errorf("signed in, and still told to sign in:\n%s", out)
	}
	c.env = []string{"GH_PROFILE=mycelis"}
	out, _ = c.run("status")
	has(t, out, "task gh:login GH_PROFILE=mycelis")
}

// The stand-in for a file as gh writes it, with the made-up tokens of its accounts.
func hosts(users ...string) string {
	text := "github.com:\n    git_protocol: ssh\n    users:\n"
	for _, u := range users {
		text += "        " + u + ":\n            oauth_token: made-up\n"
	}
	return text + "    user: " + users[0] + "\n    oauth_token: made-up\n"
}

func TestStatusPointsOutASecondAccount(t *testing.T) {
	c := newComputer(t)
	file := "home/.config/gh-profiles/aethrf/hosts.yml"
	c.write(file, hosts("one"), 0o600)
	if out := c.must("status"); strings.Contains(out, "accounts") {
		t.Errorf("one account is as it should be:\n%s", out)
	}
	c.write(file, hosts("one", "two"), 0o600)
	has(t, c.must("status"), "2 accounts", "task gh:run -- auth logout --hostname github.com --user NAME")
	c.env = []string{"GH_PROFILE=other"}
	c.write("home/.config/gh-profiles/other/hosts.yml", hosts("one", "two"), 0o600)
	has(t, c.must("status"), "task gh:run GH_PROFILE=other -- auth logout")
}

func TestListShowsProfilesAndTheDefault(t *testing.T) {
	c := newComputer(t)
	has(t, c.must("list"), c.profiles(), "aethrf (default, in use): not signed in")
	c.must("login")
	c.env = []string{"GH_PROFILE=mycelis"}
	c.must("login")
	c.write("home/.config/gh-profiles/empty/x", "", 0o600)
	c.write("home/.config/gh-profiles/a-file", "", 0o600)
	out := c.must("list")
	has(t, out, "aethrf (default): has a login\n", "mycelis (in use): has a login\n", "empty: not signed in\n")
	if strings.Contains(out, "a-file") || strings.Contains(out, "dir=") {
		t.Errorf("it lists what is no profile, or asked gh:\n%s", out)
	}
}

// gh would otherwise take whatever token the keyring holds without a name.
func TestWithoutALoginNothingRuns(t *testing.T) {
	c := newComputer(t)
	c.refused("task gh:login", "run", "pr", "list")
	c.refused("task gh:login", "pr-create", "--title", "x")
}

// Before 2.75, gh kept one token in the keyring for all profiles: the last login won.
func TestAnOldVersionWithTheKeyringIsRefused(t *testing.T) {
	c := newComputer(t)
	c.must("login")
	for _, v := range []string{"2.45.0", "2.74.2", "1.99.0"} {
		c.env = []string{"GH_TEST_VERSION=" + v}
		c.refused("2.75", "run", "pr", "list")
		c.refused("2.75", "status")
	}
	for _, v := range []string{"2.75.0", "2.100.1", "3.0.0"} {
		c.env = []string{"GH_TEST_VERSION=" + v}
		c.must("run", "pr", "list")
	}
	// A token in the profile itself is always its own.
	c.env = []string{"GH_TEST_VERSION=2.45.0"}
	c.write("home/.config/gh-profiles/aethrf/hosts.yml", "github.com:\n    oauth_token: made-up\n", 0o600)
	c.must("run", "pr", "list")
}

func TestPullRequestsComeFromABranch(t *testing.T) {
	c := newComputer(t)
	c.must("login")
	c.refused("task gh:pr-create -- --base main", "pr-create")
	has(t, c.must("pr-create", "--base", "main", "--title", "a b"), "<pr>\n<create>\n<--base>\n<main>\n<--title>\n<a b>\n")
	if out, err := exec.Command("git", "-C", c.dir, "symbolic-ref", "HEAD", "refs/heads/main").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	c.refused("--head", "pr-create", "--title", "x")
	for _, head := range [][]string{{"--head", "work"}, {"--head=work"}, {"-H", "work"}, {"-Hwork"}} {
		c.must(append([]string{"pr-create", "--title", "x"}, head...)...)
	}
}

func TestWithoutGhItSaysWhereToGetIt(t *testing.T) {
	c := newComputer(t)
	if err := os.Remove(filepath.Join(c.dir, "bin/gh")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("/usr/bin/gh"); err == nil {
		t.Log("gh is in /usr/bin, so its absence cannot be shown here")
		return
	}
	c.refused("https://cli.github.com", "login")
	c.must("list")
}
