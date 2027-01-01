package install

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// alone leaves the person with nothing but install.sh, as after downloading it.
func (c *computer) alone() (origin string) {
	c.t.Helper()
	origin = filepath.Join(filepath.Dir(c.folder), "origin")
	if err := os.Rename(c.folder, origin); err != nil {
		c.t.Fatal(err)
	}
	copyFile(c.t, filepath.Join(testkit.Root(), "install.sh"), filepath.Join(c.folder, "install.sh"))
	return origin
}

func TestTheScriptAloneGetsTheRest(t *testing.T) {
	c := newComputer(t)
	origin := c.alone()
	c.program("git", `case "$1" in clone) echo "git $*" >>"$FAKE/log"; cp -r "`+origin+`" "${@: -1}" ;; *) exit 1 ;; esac`)
	if _, ok := c.install(""); ok {
		t.Error("it went on without consent")
	}
	c.never(c.log(), "clone", "docker")

	out := c.mustInstall("y\ny\nn\n") // Get it, install it, no browser.
	c.wants(out, "sign-in=secret")
	c.wants(c.log(), "git clone", "https://github.com/lithix-src/aethrf")
	home := filepath.Join(c.fake, "aetherrf")
	if c.read(filepath.Join(home, "config/station.yaml")) == "" {
		t.Error("there are no settings in ~/aetherrf")
	}
	// Started alone again, it goes on with the folder that is there.
	write(t, filepath.Join(home, "config/station.yaml"), ownSettings)
	c.mustInstall("y\nn\n")
	c.never(c.log(), "git clone")
	if c.read(filepath.Join(home, "config/station.yaml")) != ownSettings {
		t.Error("the settings were replaced")
	}
}

func TestWithoutGitItGetsAnArchive(t *testing.T) {
	c := newComputer(t)
	origin := c.alone()
	c.hideDocker()
	for _, name := range []string{"cp", "ls", "gzip", "grep", "df", "awk"} {
		if _, err := os.Lstat(filepath.Join(c.fake, "bin", name)); err != nil {
			_ = os.Symlink("/usr/bin/"+name, filepath.Join(c.fake, "bin", name))
		}
	}
	c.program("curl", `echo "curl $*" >>"$FAKE/log"; [ ! -e "$FAKE/offline" ] && tar -C "`+filepath.Dir(origin)+`" -czf - origin`)
	c.set("offline", "")
	out, ok := c.install("y\ny\nn\n")
	if ok {
		t.Error("it went on without the files")
	}
	c.wants(out, "could not be downloaded")
	if _, err := os.Stat(filepath.Join(c.fake, "aetherrf")); err == nil {
		t.Error("half a folder was left")
	}
	c.unset("offline")
	c.wants(c.mustInstall("y\ny\nn\n"), "sign-in=secret")
	c.wants(c.log(), "https://github.com/lithix-src/aethrf/archive/")
}

func TestAnotherFolderOfThatNameIsLeftAlone(t *testing.T) {
	c := newComputer(t)
	c.alone()
	mine := filepath.Join(c.fake, "aetherrf", "thesis.txt")
	write(t, mine, "mine")
	if out, ok := c.install("y\ny\nn\n"); ok || !strings.Contains(out, "something else") {
		t.Errorf("got: %s", out)
	}
	if c.read(mine) != "mine" {
		t.Error("a file of the user is gone")
	}
}

func TestANameForTheStation(t *testing.T) {
	c := newComputer(t)
	if out, ok := c.install("y\nn\n", "--name", "My Garden"); ok || !strings.Contains(out, "lowercase") {
		t.Errorf("got: %s", out)
	}
	c.mustInstall("y\nn\n", "--name", "garden")
	settings := c.read(filepath.Join(c.folder, "config/station.yaml"))
	c.wants(settings, "\nstation_id: garden ")
	c.wants(settings, "\nmode: hackrf")
	// Records carry the name, so a station that is there keeps its own.
	out, ok := c.install("y\nn\n", "--name", "attic")
	if ok || c.read(filepath.Join(c.folder, "config/station.yaml")) != settings {
		t.Errorf("the name was changed: %s", out)
	}
}

func TestAMistakeInTheSettingsLeavesTheStationRunning(t *testing.T) {
	c := station(t)
	c.set("mistake", "aetherrf: /dev/stdin: invalid config:\nline 1: there is no setting \"statoin\"\n")
	out, ok := c.install("y\nn\n")
	if ok {
		t.Error("it went on")
	}
	c.wants(out, "config/station.yaml", "line 1: there is no setting", "as before")
	c.never(out, "/dev/stdin")
	c.never(c.log(), "compose build", "compose stop", "compose up")
	if c.read(filepath.Join(c.fake, "checked")) != ownSettings {
		t.Error("it checked something else")
	}
}

func TestAMistakeInTheEnvironmentLeavesTheStationRunning(t *testing.T) {
	c := station(t)
	c.set("bad-env", "AETHERRF_MODE: mode \"live\" must be hackrf or simulation\n")
	out, ok := c.install("y\nn\n")
	if ok {
		t.Error("it went on")
	}
	c.wants(out, ".env", "AETHERRF_MODE")
	c.never(c.log(), "compose stop", "compose up")
}

func TestItOnlyLooksWhenAskedTo(t *testing.T) {
	c := newComputer(t)
	out := c.mustInstall("", "--check")
	c.wants(out, "Docker", "Port 8437", "Space", "Nothing was changed")
	c.never(c.log(), "build", "compose up", "compose run", "sudo")
	if c.read(filepath.Join(c.folder, ".env")) != "" {
		t.Error("it wrote .env")
	}

	c.hideDocker()
	c.unset("bin/docker")
	if out, ok := c.install("", "--check"); ok || !strings.Contains(out, "Docker") {
		t.Errorf("it found nothing wrong without Docker: %s", out)
	}
	c.never(c.log(), "sudo", "apt-get")
}

func TestAPortInUseIsFoundBeforeAnythingChanges(t *testing.T) {
	s := station(t)
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	_, used, _ := net.SplitHostPort(l.Addr().String())
	c := newComputer(t)
	c.portLooked(c.folder, "1", used)
	s.portLooked(s.folder, "1", used)
	out, ok := c.install("y\nn\n")
	if ok {
		t.Error("it went on")
	}
	c.wants(out, "8437")
	c.never(c.log(), "build", "compose up")
	if c.read(filepath.Join(c.folder, ".env")) != "" {
		t.Error("it wrote .env")
	}
	// The station itself uses the port, so that is no reason to stop.
	s.mustInstall("y\nn\n")
}

// As in WSL, where nothing refuses a connection to a port that is not used.
func TestASilentPortDoesNotHoldItUp(t *testing.T) {
	c := newComputer(t)
	write(t, filepath.Join(c.fake, "bin", "bash"), `#!/bin/bash
case "$*" in *"/dev/tcp/"*) echo asked >>"$FAKE/log"; exec /bin/sleep 60 ;; esac
exec /bin/bash "$@"
`)
	began := time.Now()
	out := c.mustInstall("", "--check")
	if took := time.Since(began); took > 30*time.Second {
		t.Errorf("it took %s", took)
	}
	c.wants(c.log(), "asked")
	c.wants(out, "Port 8437 is free")
}
