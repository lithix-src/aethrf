package phone

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (c computer) calls() string {
	raw, err := os.ReadFile(filepath.Join(c.dir, "calls"))
	if err != nil {
		c.t.Fatal(err)
	}
	return string(raw)
}

func TestLinksLeadFromTheInternetToTheirPortOnly(t *testing.T) {
	c := newComputer(t, "Linux")
	c.must("tailscale")
	before := c.env()
	for range 2 {
		has(t, c.must("links"), "https://my-pc.example.ts.net:8443/share")
		has(t, c.env(), "AETHERRF_GUEST_ADDRESS=https://my-pc.example.ts.net:8443\n", ":compose.guest.yaml\n", "AETHERRF_ADDRESSES=https://my-pc.example.ts.net\n")
	}
	for _, call := range strings.Split(c.calls(), "\n") {
		if strings.HasPrefix(call, "funnel") && strings.Contains(call, "8437") {
			t.Errorf("the internet was led to the station: %s", call)
		}
	}
	// The way for the owner's own devices works on, and is not taken for a public one.
	c.must("tailscale")
	c.must("links-off")
	if got := c.env(); got != before {
		t.Errorf(".env is\n%s", got)
	}
	c.must("links-off") // Again, and nothing is on.
	if raw, _ := os.ReadFile(filepath.Join(c.dir, "served")); !strings.Contains(string(raw), "8437") || strings.Contains(string(raw), "8438") {
		t.Errorf("Tailscale serves\n%s", raw)
	}
}

func TestLinksKeepClearOfTheDirectPort(t *testing.T) {
	c := newComputer(t, "Linux")
	c.must("direct")
	has(t, c.must("links"), "https://my-pc.example.ts.net:10000/share")
}

func TestLinksNeedTailscale(t *testing.T) {
	c := newComputer(t, "Linux")
	c.write("stopped", "", 0o600)
	if out, err := c.run("links"); err == nil || c.env() != example {
		t.Fatalf("it went on:\n%s", out)
	}
	c.must("links-off")
	// Turned on, and Tailscale stopped since: it must not claim that the door is closed.
	if err := os.Remove(filepath.Join(c.dir, "stopped")); err != nil {
		t.Fatal(err)
	}
	c.must("links")
	c.write("stopped", "", 0o600)
	if out, err := c.run("links-off"); err == nil {
		t.Fatalf("it said that it is off:\n%s", out)
	}
}
