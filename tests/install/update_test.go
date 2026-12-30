package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const ownSettings = "station_id: attic\n"

func (c *computer) backups() []string {
	found, _ := filepath.Glob(filepath.Join(c.folder, "backups", "*", "live", "journal.db"))
	return found
}

// station makes a computer that has one already, with settings and records of its own.
func station(t *testing.T) *computer {
	c := newComputer(t)
	c.mustInstall("y\nn\n")
	c.set("journal/live/journal.db", "records")
	write(t, filepath.Join(c.folder, "config/station.yaml"), ownSettings)
	return c
}

func (c *computer) keepsSettings() {
	c.t.Helper()
	if got := c.read(filepath.Join(c.folder, "config/station.yaml")); got != ownSettings {
		c.t.Errorf("the settings are now %q", got)
	}
}

// wantsCopies is what an owner does who wants the records copied before each update.
func (c *computer) wantsCopies() {
	c.t.Helper()
	file := filepath.Join(c.folder, ".env")
	write(c.t, file, c.read(file)+"AETHERRF_COPY_RECORDS=true\n")
}

func TestRunningItAgainCopiesNothingUnlessAsked(t *testing.T) {
	for _, args := range [][]string{nil, {"--yes"}} {
		c := station(t)
		c.set("running", "v0.0.1")
		out := c.mustInstall("y\nn\n", args...)
		c.wants(out, "AETHERRF_COPY_RECORDS")
		c.never(c.log(), "compose stop", "--entrypoint tar")
		if got := c.backups(); len(got) != 0 {
			t.Errorf("%v: backups: %v", args, got)
		}
	}
}

func TestRunningItAgainCopiesTheRecordsAndKeepsTheSettings(t *testing.T) {
	c := station(t)
	c.wantsCopies()
	c.set("running", "v0.0.1")
	out := c.mustInstall("y\nn\n") // Go on, no other link.
	c.keepsSettings()
	if got := c.backups(); len(got) != 1 || c.read(got[0]) != "records" {
		t.Errorf("backups: %v", got)
	}
	c.never(out, "sign-in=secret")
	log := c.log()
	order := []string{"compose build", "compose stop", "--entrypoint tar", "compose up", "image prune"}
	for i := 1; i < len(order); i++ {
		if strings.Index(log, order[i-1]) > strings.Index(log, order[i]) || !strings.Contains(log, order[i]) {
			t.Errorf("%s does not come after %s in:\n%s", order[i], order[i-1], log)
		}
	}
	c.never(log, "down", "volume rm", "volume prune", "system prune")
}

func TestTheSameVersionNeedsNoCopy(t *testing.T) {
	c := station(t)
	c.wantsCopies()
	c.set("running", "v1.0.0\n")
	write(t, filepath.Join(c.folder, ".git"), "")
	c.program("git", `case "$*" in *describe*) echo v1.0.0 ;; *is-inside*) echo true ;; *branch*) echo ;; esac`)
	c.mustInstall("y\nn\n")
	if got := c.backups(); len(got) != 0 {
		t.Errorf("backups: %v", got)
	}
}

func TestAFailedBuildLeavesTheStationRunning(t *testing.T) {
	c := station(t)
	c.set("build-fails", "")
	if _, ok := c.install("y\ny\ny\n"); ok {
		t.Error("it reported success")
	}
	c.never(c.log(), "compose stop", "compose up")
	c.keepsSettings()
}

func TestAFailedCopyStartsTheOldStationAgain(t *testing.T) {
	c := station(t)
	c.set("running", "v0.0.1")
	c.set("copy-fails", "")
	c.wantsCopies()
	out, ok := c.install("y\ny\ny\n")
	if ok {
		t.Error("it reported success")
	}
	c.wants(out, "could not be copied")
	c.wants(c.log(), "docker start c1")
	c.never(c.log(), "compose up")
	if entries, _ := os.ReadDir(filepath.Join(c.folder, "backups")); len(entries) != 0 {
		t.Errorf("half a copy was left: %v", entries)
	}
}

func TestAnotherFolderTakesOverTheSettings(t *testing.T) {
	c := station(t)
	c.set("yaml", ownSettings) // What is in the container.
	write(t, filepath.Join(c.folder, ".env"), "AETHERRF_CONFIG_FILE=config/station.yaml\nAETHERRF_LOG_LEVEL=warn\n")
	c.folder = filepath.Join(filepath.Dir(c.folder), "newer")
	c.unpack(c.folder)
	c.mustInstall("y\ny\nn\n")
	c.keepsSettings()
	c.wants(c.read(filepath.Join(c.folder, ".env")), "AETHERRF_LOG_LEVEL=warn")
}

func TestTwoFoldersWithSettingsAreNotMixed(t *testing.T) {
	c := station(t)
	other := filepath.Join(filepath.Dir(c.folder), "other")
	c.unpack(other)
	write(t, filepath.Join(other, ".env"), "AETHERRF_CONFIG_FILE=config/station.yaml\n")
	write(t, filepath.Join(other, "config/station.yaml"), "station_id: cellar\n")
	was := c.folder
	c.folder = other
	for _, args := range [][]string{nil, {"--yes"}} {
		out, ok := c.install("n\n", args...)
		if ok {
			t.Errorf("%v: it replaced the settings of the running station", args)
		}
		c.wants(out, was)
		c.never(c.log(), "compose build", "compose up")
	}
}

func TestRecordsWithoutTheirSettingsStopIt(t *testing.T) {
	c := station(t)
	c.unset("container") // As after "task down", in a new folder.
	c.folder = filepath.Join(filepath.Dir(c.folder), "newer")
	c.unpack(c.folder)
	for _, args := range [][]string{nil, {"--yes"}} {
		out, ok := c.install("y\ny\ny\n", args...)
		if ok {
			t.Errorf("%v: it went on with the example settings", args)
		}
		c.wants(out, "config/station.yaml", "deploy/aetherrf.example.yaml")
		c.never(c.log(), "compose build", "compose up")
	}
}

func TestAClosedPortStaysClosedUnlessAgreed(t *testing.T) {
	for answers, open := range map[string]bool{"n\ny\ny\nn\n": false, "y\ny\ny\nn\n": true} {
		c := station(t)
		c.set("network", "none\n")
		c.set("yaml", ownSettings)
		c.set("running", "v0.0.1")
		for _, f := range []string{".env", "config/station.yaml"} { // It was started without them.
			_ = os.Remove(filepath.Join(c.folder, f))
		}
		c.mustInstall(answers)
		c.keepsSettings()
		env := "\n" + c.read(filepath.Join(c.folder, ".env"))
		if strings.Contains(env, "\nCOMPOSE_FILE=") != open {
			t.Errorf("answers %q: .env is %s", answers, env)
		}
	}
}

func TestYesInstallsButOpensNothingAndMakesNoSecondLink(t *testing.T) {
	c := newComputer(t)
	c.wants(c.mustInstall("", "--yes"), "sign-in=secret")
	c.never(c.mustInstall("", "--yes"), "sign-in=secret")
	c.set("denied", "")
	c.mustInstall("", "--yes")
	c.never(c.log(), "usermod")
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.org", "-c", "commit.gpgsign=false"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

func TestItOffersANewerVersion(t *testing.T) {
	c := newComputer(t)
	origin := filepath.Join(filepath.Dir(c.folder), "origin")
	c.unpack(origin)
	write(t, filepath.Join(origin, ".gitignore"), "/config/\n.env\nbackups/\n")
	git(t, origin, "init", "-q", "-b", "main")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-qm", "one")
	if err := os.RemoveAll(c.folder); err != nil {
		t.Fatal(err)
	}
	git(t, filepath.Dir(origin), "clone", "-q", origin, c.folder)
	write(t, filepath.Join(origin, "newer"), "")
	git(t, origin, "add", ".")
	git(t, origin, "commit", "-qm", "two")
	has := func() bool { _, err := os.Stat(filepath.Join(c.folder, "newer")); return err == nil }

	c.mustInstall("n\ny\nn\n") // Not the newer version, but install this one.
	if has() {
		t.Error("it updated without consent")
	}
	write(t, filepath.Join(c.folder, "deploy/env.example"), "changed by hand\n")
	c.mustInstall("y\ny\nn\n")
	if has() {
		t.Error("it updated a folder with changes")
	}
	git(t, c.folder, "checkout", "-q", "--", ".")
	c.mustInstall("y\ny\ny\nn\n")
	if !has() {
		t.Error("it did not update")
	}
}
