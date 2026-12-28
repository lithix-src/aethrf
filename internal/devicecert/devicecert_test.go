package devicecert

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTheCertificateStaysUntilItNoLongerFits(t *testing.T) {
	dir, now := t.TempDir(), time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	if Fingerprint(dir) != "" {
		t.Error("a fingerprint of nothing")
	}
	load := func(at time.Time, names ...string) string {
		t.Helper()
		c, err := Load(dir, names, at)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range names {
			if err := c.Leaf.VerifyHostname(n); err != nil {
				t.Error(err)
			}
		}
		if c.Leaf.IsCA {
			t.Error("it can sign others")
		}
		return Fingerprint(dir)
	}
	first := load(now, "192.168.1.20", "my-pc.lan")
	if again := load(now.AddDate(1, 0, 0), "192.168.1.20", "my-pc.lan"); again != first {
		t.Error("another certificate for the same names")
	}
	if load(now, "192.168.1.21") == first {
		t.Error("the old certificate for a new name")
	}
	last := Fingerprint(dir)
	if load(now.AddDate(5, 0, 0), "192.168.1.21") == last {
		t.Error("a certificate that ends in days was kept")
	}
	info, err := os.Stat(filepath.Join(dir, fileName))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("others can read the key: %v %v", info.Mode(), err)
	}
}
