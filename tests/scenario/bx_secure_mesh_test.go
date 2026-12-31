package scenario

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/devicecert"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const loginsPath, secretPath = "/v1/admin/clients", "/v1/me/secret"

// invite makes the login of a device, with a code that works once.
func invite(w *testkit.World, name string, scopes ...string) testkit.Client {
	return testkit.Want[testkit.Client](w.Owner(), 201, "POST", loginsPath, "", map[string]any{
		"name": name, "kind": "standalone", "scopes": scopes, "profiles": []string{}, "one_time": true})
}

func hashOf(secret string) map[string]any {
	sum := sha256.Sum256([]byte(secret))
	return map[string]any{"secret_sha256": hex.EncodeToString(sum[:])}
}

const madeByDevice, madeByThief = "rfc_a-secret-that-the-device-made", "rfc_a-secret-that-somebody-else-made"

// BX. A code works once, does nothing else, and its picture is worth nothing afterwards.
func TestBX_ACodeWorksOnce(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		made := invite(w, "garden", "report")
		if made.CodeUntil == "" || made.Links == nil || len(made.Links) != 0 {
			t.Errorf("%+v without an encrypted way in", made)
		}
		code, device := w.As(made.Secret), w.As(madeByDevice)
		code.Refused(403, "forbidden", "PUT", sourcePath+"garden", "", map[string]any{"name": "Garden", "kind": "receiver"})
		code.Refused(403, "forbidden", "GET", "/v1/me", "", nil)
		device.Refused(401, "unauthenticated", "PUT", sourcePath+"garden", "", map[string]any{"name": "Garden", "kind": "receiver"})

		code.Refused(400, "invalid_parameter", "POST", secretPath, "", map[string]any{"secret_sha256": "00ff"})
		code.Refused(400, "invalid_parameter", "POST", secretPath, "", hashOf(made.Secret)) // It would work twice.

		// The same request again is a reply that was lost. Any other is somebody else.
		for range 2 {
			if c := testkit.Want[testkit.Client](code, 200, "POST", secretPath, "", hashOf(madeByDevice)); c.ID != made.ID || c.CodeUntil != "" || c.Secret != "" {
				t.Errorf("%+v", c)
			}
		}
		code.Refused(410, "code_used", "POST", secretPath, "", hashOf(madeByThief))
		join(device, "garden", "Garden")
		device.Refused(403, "forbidden", "POST", secretPath, "", hashOf(madeByThief))
		w.Sleep(16 * time.Minute)
		testkit.Want[testkit.Client](code, 200, "POST", secretPath, "", hashOf(madeByDevice))
		sends(device, "garden", report(w, nil, reached))
		raw, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(raw+w.Logged(), madeByDevice) || strings.Contains(raw+w.Logged(), made.Secret) {
			t.Error("a secret is in the journal or in the log")
		}
	})
}

// BX. A code that nobody used ends with its login, also over a restart, and its name is free again.
func TestBX_AnUnusedCodeEnds(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		first := invite(w, "garden", "report")
		w.As("rfc_once_unknown").Refused(401, "unauthenticated", "POST", secretPath, "", hashOf(madeByDevice))
		w.Owner().Refused(409, "invalid_state", "POST", loginsPath, "", map[string]any{"name": "garden", "kind": "standalone", "scopes": []string{"report"}, "profiles": []string{}})
		w.Stop()
		w.Start()
		w.Sleep(16 * time.Minute)
		w.As(first.Secret).Refused(410, "code_expired", "POST", secretPath, "", hashOf(madeByDevice))
		second := invite(w, "garden", "report")
		testkit.Want[testkit.Client](w.As(second.Secret), 200, "POST", secretPath, "", hashOf(madeByDevice))
		for _, c := range testkit.Want[struct{ Clients []testkit.Client }](w.Owner(), 200, "GET", loginsPath, "", nil).Clients {
			if want := map[string]string{first.ID: "revoked", second.ID: "active"}[c.ID]; c.State != want {
				t.Errorf("%+v, want %s", c, want)
			}
		}
	})
}

// BX. The code to scan has the address and, for the station's own certificate, its fingerprint.
func TestBX_TheLinkNamesTheStation(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Network = config.Network{Addresses: []string{"https://my-pc.example.net/"}, DirectListen: "127.0.0.1:18443", DirectNames: []string{"192.168.1.20"}}
		if _, err := devicecert.Load(w.Cfg.DataDir, w.Cfg.Network.DirectNames, w.Now()); err != nil {
			t.Fatal(err)
		}
		w.Start()
		defer w.Stop()
		made := invite(w, "garden", "report")
		mark := devicecert.Fingerprint(w.Cfg.DataDir)
		if len(made.Links) != 2 || made.Links[0].URL != "https://my-pc.example.net/#device="+made.Secret || made.Links[0].Certificate != "" ||
			made.Links[1].URL != "https://192.168.1.20:18443/#device="+made.Secret+"&cert="+mark || made.Links[1].Certificate != mark {
			t.Errorf("%+v", made.Links)
		}
		for _, one := range made.Links {
			if len(one.QR) < 21 || len(one.QR) != len(one.QR[0]) {
				t.Errorf("%v is no code to scan", one.QR)
			}
		}
		if other := w.Enroll("other", "standalone", []string{"report"}, nil); other.Links != nil || other.CodeUntil != "" {
			t.Errorf("%+v", other)
		}
	})
}

// BX. A device that may only report reads nothing, is one source, and leaves nothing behind when it is lost.
func TestBX_ALostDevice(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		lost := w.Enroll("lost", "standalone", []string{"report"}, nil)
		device, phone := w.As(lost.Secret), phoneOf(w, "phone")
		join(device, "lost", "Lost")
		join(device, "lost", "The lost one")
		sends(device, "lost", report(w, spot(51.48, 0), reached))
		join(phone, "pocket", "The phone")
		sends(phone, "pocket", report(w, spot(51.5, 0), reached))
		device.Refused(403, "forbidden", "GET", meshPath, "", nil)
		device.Refused(403, "forbidden", "GET", "/v1/station", "", nil)
		device.Refused(409, "invalid_state", "PUT", sourcePath+"another", "", map[string]any{"name": "Another", "kind": "phone"})

		testkit.Want[testkit.Client](w.Owner(), 200, "POST", loginsPath+"/"+lost.ID+"/revoke", "", nil)
		device.Refused(401, "unauthenticated", "POST", sourcePath+"lost/reports", "", report(w, nil, reached))
		if got := meshOf(phone); len(got.Sources) != 1 || got.Sources[0].ID != "pocket" || len(got.Places) != 1 {
			t.Errorf("%+v", got)
		}
		if left, _ := filepath.Glob(filepath.Join(filepath.Dir(w.JournalPath()), "mesh", "lost*")); len(left) != 0 {
			t.Errorf("%v", left)
		}
		if e := w.Events("source.left"); len(e) != 1 {
			t.Errorf("%+v", e)
		}
	})
}

// BX. A device can end its own login, and nobody else's.
func TestBX_ADeviceLeaves(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		device, phone := w.As(w.Enroll("garden", "standalone", []string{"report"}, nil).Secret), phoneOf(w, "phone")
		join(device, "garden", "Garden")
		sends(device, "garden", report(w, spot(51.48, 0), reached))
		w.Owner().Refused(403, "forbidden", "POST", "/v1/me/revoke", "", nil)
		if c := testkit.Want[testkit.Client](device, 200, "POST", "/v1/me/revoke", "", nil); c.State != "revoked" {
			t.Errorf("%+v", c)
		}
		device.Refused(401, "unauthenticated", "POST", "/v1/me/revoke", "", nil)
		if got := meshOf(phone); len(got.Sources) != 0 {
			t.Errorf("%+v", got.Sources)
		}
	})
}

// BX. One device cannot flood the station, and the others are not slowed.
func TestBX_AFloodOfReports(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		noisy, phone := phoneOf(w, "noisy"), phoneOf(w, "phone")
		join(noisy, "noisy", "Noisy")
		join(phone, "pocket", "The phone")
		// As many as wait after a time without a network are taken.
		for i := range 1000 {
			sends(noisy, "noisy", report(w, spot(51.48+float64(i%3)/100, 0), reached))
		}
		noisy.Refused(429, "too_many_reports", "POST", sourcePath+"noisy/reports", "", report(w, nil, reached))
		sends(phone, "pocket", report(w, nil, reached))
		w.Sleep(2 * time.Second)
		sends(noisy, "noisy", report(w, nil, reached))
		w.Sleep(20 * time.Minute)
		for i := range 1000 {
			if s := sends(noisy, "noisy", report(w, nil, reached)); s.State != "reporting" {
				t.Fatal(fmt.Sprint(i, s))
			}
		}
	})
}
