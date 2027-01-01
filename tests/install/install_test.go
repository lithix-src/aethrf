// Package install runs install.sh against stand-ins for Docker and sudo. See scenario AF.
package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const working = `{
  "receiver": {
    "state": "ok"
  }
}`

// computer is one on which someone installs the station, with a folder that holds AetherRF.
type computer struct {
	t            *testing.T
	folder, fake string
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	raw, err := os.ReadFile(from)
	if err != nil {
		t.Fatal(err)
	}
	write(t, to, string(raw))
}

func newComputer(t *testing.T) *computer {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := &computer{t: t, folder: filepath.Join(base, "aetherrf"), fake: filepath.Join(base, "fake")}
	c.unpack(c.folder)
	copyFile(t, "testdata/docker", filepath.Join(base, "docker"))
	copyFile(t, "testdata/docker", filepath.Join(c.fake, "bin", "docker"))
	copyFile(t, "testdata/sudo", filepath.Join(c.fake, "bin", "sudo"))
	c.program("uname", `case "$1" in -m) echo x86_64 ;; -r) echo 6.8.0-generic ;; *) echo Linux ;; esac`)
	c.program("sleep", "")
	c.program("systemctl", "")
	c.program("xdg-open", `echo "open $*" >>"$FAKE/log"`)
	c.set("status", working)
	return c
}

// unpack puts what the script needs into a folder, as a ZIP of a version would.
func (c *computer) unpack(folder string) {
	for _, f := range []string{"install.sh", "deploy/install-docker.sh", "deploy/install-look.sh", "deploy/install-settings.sh",
		"deploy/aetherrf.example.yaml", "deploy/env.example",
		"tools/image-clean/clean.sh", "tools/image-clean/superseded.awk"} {
		copyFile(c.t, filepath.Join(testkit.Root(), f), filepath.Join(folder, f))
	}
	c.portLooked(folder, "$PORT", "1") // Nothing uses port 1.
}

// portLooked changes at which port the script looks, in the copy in this folder. A station may be
// running on the computer of these tests, and would be found at the real one.
func (c *computer) portLooked(folder, from, to string) {
	c.t.Helper()
	path := filepath.Join(folder, "deploy/install-look.sh")
	text, before := c.read(path), `- "`+from+`" 2>/dev/null; }`
	if !strings.Contains(text, "\nPORT=8437\n") || strings.Count(text, before) != 1 {
		c.t.Fatalf("%s does not look at port 8437 where these tests expect it", path)
	}
	write(c.t, path, strings.Replace(text, before, `- "`+to+`" 2>/dev/null; }`, 1))
}

func (c *computer) program(name, body string) {
	write(c.t, filepath.Join(c.fake, "bin", name), "#!/usr/bin/env bash\n"+body+"\n")
}

func (c *computer) set(name, text string) { write(c.t, filepath.Join(c.fake, name), text) }

func (c *computer) unset(name string) { _ = os.RemoveAll(filepath.Join(c.fake, name)) }

func (c *computer) read(path string) string {
	raw, _ := os.ReadFile(path)
	return string(raw)
}

func (c *computer) log() string { return c.read(filepath.Join(c.fake, "log")) }

// install runs the script with the answers someone types. Without more of them, input ends.
func (c *computer) install(answers string, args ...string) (string, bool) {
	c.t.Helper()
	c.unset("log")
	cmd := exec.Command("bash", append([]string{filepath.Join(c.folder, "install.sh")}, args...)...)
	path := filepath.Join(c.fake, "bin")
	if _, err := os.Stat(filepath.Join(c.fake, "only")); err != nil {
		path += ":/usr/bin:/bin"
	}
	cmd.Env = []string{"PATH=" + path, "HOME=" + c.fake, "USER=ann", "FAKE=" + c.fake}
	cmd.Stdin = strings.NewReader(answers)
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

func (c *computer) mustInstall(answers string, args ...string) string {
	c.t.Helper()
	out, ok := c.install(answers, args...)
	if !ok {
		c.t.Fatalf("it failed:\n%s\n%s", out, c.log())
	}
	return out
}

func (c *computer) wants(text string, parts ...string) {
	c.t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			c.t.Errorf("%q is missing in:\n%s", p, text)
		}
	}
}

func (c *computer) never(text string, parts ...string) {
	c.t.Helper()
	for _, p := range parts {
		if strings.Contains(text, p) {
			c.t.Errorf("%q must not be in:\n%s", p, text)
		}
	}
}

func TestFirstInstallationEndsAtTheSignInLink(t *testing.T) {
	c := newComputer(t)
	out := c.mustInstall("y\nn\n")
	c.wants(out, "http://127.0.0.1:8437/#sign-in=secret", "HackRF works")
	c.wants(c.log(), "compose build", "host-dev/bus/usb", "compose up -d --no-build --wait")
	c.never(c.log(), "sudo", "--entrypoint tar", "open http")
	if c.read(filepath.Join(c.folder, ".env")) != c.read(filepath.Join(c.folder, "deploy/env.example")) {
		t.Error(".env is not the example")
	}
	if c.read(filepath.Join(c.folder, "config/station.yaml")) != c.read(filepath.Join(c.folder, "deploy/aetherrf.example.yaml")) {
		t.Error("config/station.yaml is not the example")
	}
}

func TestNothingChangesWithoutConsent(t *testing.T) {
	for _, answers := range []string{"", "n\n", "what\n"} {
		c := newComputer(t)
		if _, ok := c.install(answers); ok {
			t.Errorf("%q: it went on", answers)
		}
		c.never(c.log(), "compose build", "compose up", "sudo")
		if c.read(filepath.Join(c.folder, ".env")) != "" {
			t.Errorf("%q: it wrote .env", answers)
		}
	}
}

func TestDockerIsInstalledOnlyWhenAgreed(t *testing.T) {
	policy := `for p in "$@"; do case "$p" in docker.io | docker-compose-v2 | docker-buildx) printf '%s:\n  Candidate: 2.40.1\n' "$p" ;; esac; done`
	c := newComputer(t)
	c.unset("bin/docker")
	c.program("apt-get", "")
	c.program("apt-cache", policy)
	c.hideDocker()
	out, ok := c.install("n\n")
	if ok {
		t.Error("it went on without Docker")
	}
	c.wants(out, "docker.io docker-compose-v2 docker-buildx")
	c.never(c.log(), "sudo")

	c.mustInstall("y\ny\n")
	c.wants(c.log(), "sudo apt-get install -y docker.io docker-compose-v2 docker-buildx")
}

// hideDocker makes sure that a Docker on the computer that runs the test is not found.
func (c *computer) hideDocker() {
	for _, name := range []string{"bash", "env", "sed", "cat", "cp", "mkdir", "dirname", "date", "tar", "head", "tail", "rm", "tr", "id", "mv", "chmod", "timeout"} {
		path := "/usr/bin/" + name
		if _, err := os.Stat(path); err != nil {
			path = "/bin/" + name
		}
		if err := os.Symlink(path, filepath.Join(c.fake, "bin", name)); err != nil {
			c.t.Fatal(err)
		}
	}
	c.set("only", "")
}

func TestWithoutAPackageManagerItPointsToTheGuide(t *testing.T) {
	c := newComputer(t)
	c.unset("bin/docker")
	c.hideDocker()
	out, ok := c.install("y\ny\n")
	if ok {
		t.Error("it went on without Docker")
	}
	c.wants(out, "https://docs.docker.com/engine/install/")
}

func TestSudoIsUsedWhenDockerIsNotAllowed(t *testing.T) {
	c := newComputer(t)
	c.set("denied", "")
	out := c.mustInstall("n\ny\nn\n") // Not into the group, yes to installing, no browser.
	c.wants(out, "sign-in=secret", "root")
	c.wants(c.log(), "sudo env AETHERRF_VERSION=")
	c.never(c.log(), "usermod")
}

func TestAStoppedDockerIsStartedOnlyWhenAgreed(t *testing.T) {
	c := newComputer(t)
	c.set("stopped", "")
	if _, ok := c.install("n\n"); ok {
		t.Error("it went on")
	}
	c.never(c.log(), "systemctl")
	c.mustInstall("y\ny\nn\n")
	c.wants(c.log(), "sudo systemctl enable --now docker")
}

func TestInWSLItPointsToTheWindowsScript(t *testing.T) {
	c := newComputer(t)
	c.program("uname", `case "$1" in -m) echo x86_64 ;; -r) echo 6.6.87.2-microsoft-standard-WSL2 ;; *) echo Linux ;; esac`)
	c.set("stopped", "")
	c.hideDocker()
	out, ok := c.install("y\ny\ny\n")
	if ok {
		t.Error("it went on")
	}
	c.wants(out, "dockerd (moby)", "install.cmd")
	c.never(c.log(), "sudo")
}

func TestUnsuitableComputersAreRefused(t *testing.T) {
	for name, body := range map[string]string{
		"macOS":  `case "$1" in -m) echo arm64 ;; *) echo Darwin ;; esac`,
		"32-bit": `case "$1" in -m) echo armv7l ;; *) echo Linux ;; esac`,
	} {
		c := newComputer(t)
		c.program("uname", body)
		if _, ok := c.install("y\ny\n"); ok {
			t.Errorf("%s: it went on", name)
		}
		c.never(c.log(), "compose")
	}
	c := newComputer(t)
	c.set("info", "[name=rootless]\n")
	if out, ok := c.install("y\ny\n"); ok || !strings.Contains(out, "rootless") {
		t.Errorf("rootless: %s", out)
	}
}

func TestAFaultOfTheHackRFIsExplained(t *testing.T) {
	c := newComputer(t)
	c.set("status", "{\n  \"receiver\": {\n    \"state\": \"error\",\n    \"reason\": \"device_not_found\",\n    \"detail\": \"No HackRF was found. Check the \\\"data\\\" cable.\"\n  }\n}")
	out := c.mustInstall("y\nn\n")
	c.wants(out, `No HackRF was found. Check the "data" cable.`, "keeps trying", "sign-in=secret")
	c.never(out, "HackRF works")
}

func TestUnknownOptionsAreRefusedAndHelpChangesNothing(t *testing.T) {
	c := newComputer(t)
	if _, ok := c.install("", "--force"); ok {
		t.Error("it took an unknown option")
	}
	c.wants(c.mustInstall("", "--help"), "--yes")
	c.never(c.log(), "docker")
}
