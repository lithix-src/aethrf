// Package phone runs taskfiles/phone.sh, which `task phone:…` uses, against stand-ins for
// Tailscale, Windows and ip. What it says about the real ones was read, not tried.
package phone

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The stand-in keeps what it serves in a file, and prints it like "tailscale serve status".
const tailscale = `#!/bin/sh
echo "$*" >>calls
case "$*" in
  "status") [ ! -f stopped ] ;;
  "serve status") cat served 2>/dev/null || echo "No serve config" ;;
  "serve --bg --https=443 8437") printf 'https://my-pc.example.ts.net (tailnet only)\n|-- / proxy http://127.0.0.1:8437\n\n' >>served ;;
  "serve --bg --https=10443 8437") printf 'https://my-pc.example.ts.net:10443 (tailnet only)\n|-- / proxy http://127.0.0.1:8437\n\n' >>served ;;
  "funnel --bg --https=8443 8438") printf 'https://my-pc.example.ts.net:8443 (Funnel on)\n|-- / proxy http://127.0.0.1:8438\n\n' >>served ;;
  "funnel --bg --https=10000 8438") printf 'https://my-pc.example.ts.net:10000 (Funnel on)\n|-- / proxy http://127.0.0.1:8438\n\n' >>served ;;
  "funnel --https=8443 off"|"funnel --https=10000 off") awk '/Funnel on/ { skip = 1 } !skip { print } /^$/ { skip = 0 }' served >rest; mv rest served ;;
  "serve --https=443 off"|"serve --https=10443 off") rm served ;;
  *) exit 2 ;;
esac
`

// windows is where the script looks for the Tailscale of Windows. Without a stand-in there is none, and
// never the real one of the computer that runs these tests.
const windows = "Program Files/Tailscale/tailscale.exe"

const example = "AETHERRF_CONFIG_FILE=config/station.yaml\n# A comment stays.\nCOMPOSE_FILE=compose.yaml:compose.network.yaml\n"

type computer struct {
	t       *testing.T
	dir     string
	version string
}

func newComputer(t *testing.T, version string) computer {
	c := computer{t, t.TempDir(), version}
	c.write(".env", example, 0o600)
	c.write("version", version, 0o600)
	c.write("bin/tailscale", tailscale, 0o700)
	c.write("bin/ip", "#!/bin/sh\necho '192.0.2.1 via 192.168.1.1 dev eth0 src 192.168.1.20 uid 1000'\n", 0o700)
	c.write("bin/powershell.exe", "#!/bin/sh\nprintf '169.254.3.4\\r\\n192.168.7.7\\r\\n'\n", 0o700)
	return c
}

func (c computer) write(name, text string, mode os.FileMode) {
	path := filepath.Join(c.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		c.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		c.t.Fatal(err)
	}
}

func (c computer) env() string {
	raw, err := os.ReadFile(filepath.Join(c.dir, ".env"))
	if err != nil {
		c.t.Fatal(err)
	}
	return string(raw)
}

func (c computer) run(args ...string) (string, error) {
	script, err := filepath.Abs("../../taskfiles/phone.sh")
	if err != nil {
		c.t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(c.t.Context(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", append([]string{script}, args...)...)
	cmd.WaitDelay = time.Second
	cmd.Dir = c.dir
	cmd.Env = []string{"PATH=" + filepath.Join(c.dir, "bin") + ":/usr/bin:/bin", "AETHERRF_PROC_VERSION=" + filepath.Join(c.dir, "version"),
		"AETHERRF_WINDOWS_TAILSCALE=" + filepath.Join(c.dir, windows)}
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

func has(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in:\n%s", part, text)
		}
	}
}

func TestTailscaleIsTurnedOnAndOff(t *testing.T) {
	c := newComputer(t, "Linux")
	for range 2 { // A second time changes nothing.
		has(t, c.must("tailscale"), "https://my-pc.example.ts.net")
		if got := c.env(); got != example+"AETHERRF_ADDRESSES=https://my-pc.example.ts.net\n" {
			t.Fatalf(".env is\n%s", got)
		}
	}
	c.must("tailscale-off")
	if got := c.env(); got != example {
		t.Errorf(".env is\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(c.dir, "served")); err == nil {
		t.Error("Tailscale still serves the station")
	}
}

func TestWhatTailscaleServesAlreadyIsKept(t *testing.T) {
	c := newComputer(t, "Linux")
	other := "https://my-pc.example.ts.net (tailnet only)\n|-- / proxy http://127.0.0.1:3000\n\n"
	c.write("served", other, 0o600)
	out, err := c.run("tailscale")
	if err == nil {
		t.Fatalf("it replaced another service:\n%s", out)
	}
	has(t, out, "task phone:tailscale -- 10443")
	if c.env() != example {
		t.Error("a refusal changed .env")
	}
	c.must("tailscale", "10443")
	has(t, c.env(), "AETHERRF_ADDRESSES=https://my-pc.example.ts.net:10443\n")
}

func TestAnAddressThatTheInternetReachesIsRefused(t *testing.T) {
	c := newComputer(t, "Linux")
	c.write("served", "https://my-pc.example.ts.net (Funnel on)\n|-- / proxy http://127.0.0.1:8437\n\n", 0o600)
	out, err := c.run("tailscale")
	if err == nil || c.env() != example {
		t.Fatalf("Funnel was accepted:\n%s", out)
	}
	has(t, out, "internet")
}

func TestWithoutTailscaleItSaysWhatToDo(t *testing.T) {
	c := newComputer(t, "Linux")
	c.write("stopped", "", 0o600)
	out, err := c.run("tailscale")
	if err == nil {
		t.Fatal("it went on without Tailscale")
	}
	has(t, out, "https://tailscale.com/download")
	c.must("tailscale-off") // Nothing was on, so there is nothing to complain about.
}

func TestTheTailscaleOfWindowsIsFoundFromWSL(t *testing.T) {
	c := newComputer(t, "Linux version 6 microsoft-standard-WSL2")
	c.write(windows, tailscale, 0o700)
	if err := os.Remove(filepath.Join(c.dir, "bin/tailscale")); err != nil {
		t.Fatal(err)
	}
	has(t, c.must("tailscale"), "https://my-pc.example.ts.net")
	has(t, c.calls(), "serve --bg --https=443 8437")
}

func TestTheDirectPortFindsTheAddress(t *testing.T) {
	for version, want := range map[string]string{"Linux": "192.168.1.20", "Linux version 6 microsoft-standard-WSL2": "192.168.7.7"} {
		c := newComputer(t, version)
		c.must("direct")
		has(t, c.env(), "AETHERRF_DIRECT_NAMES="+want+"\n", "COMPOSE_FILE=compose.yaml:compose.network.yaml:compose.phone.yaml\n")
		if got := strings.TrimSpace(c.must("first-direct")); got != "https://"+want+":8443" {
			t.Errorf("the link goes to %s", got)
		}
		has(t, c.must("firewall"), "8443")
		c.must("direct-off")
		if got := c.env(); got != example {
			t.Errorf(".env is:\n%s", got)
		}
	}
}

func TestTheDirectPortTakesNames(t *testing.T) {
	c := newComputer(t, "Linux")
	c.must("direct", "192.168.1.30", "my-pc.lan")
	has(t, c.env(), "AETHERRF_DIRECT_NAMES=192.168.1.30,my-pc.lan\n")
	c.write("bin/ip", "#!/bin/sh\nexit 1\n", 0o700)
	if out, err := c.run("direct"); err == nil {
		t.Errorf("no address, and no complaint:\n%s", out)
	}
}
