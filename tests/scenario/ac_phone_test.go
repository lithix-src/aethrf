package scenario

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// Scenario AC: the station from a phone.

type devicePorts struct {
	Open      bool
	Addresses []string
	Direct    *struct {
		Listen      string
		Addresses   []string
		Certificate string `json:"certificate_sha256"`
	}
}

func portsOf(t *testing.T, owner *http.Client) devicePorts {
	t.Helper()
	resp, err := owner.Get("http://localhost/v1/admin/configuration")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var c struct{ Network devicePorts }
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		t.Fatal(err)
	}
	return c.Network
}

func ownerLogin(t *testing.T, owner *http.Client) string {
	t.Helper()
	resp, err := owner.Post("http://localhost/v1/admin/clients", "application/json", strings.NewReader(`{"name":"phone","kind":"owner"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var made struct{ Secret string }
	if err := json.NewDecoder(resp.Body).Decode(&made); err != nil || made.Secret == "" {
		t.Fatalf("no login: %v", err)
	}
	return made.Secret
}

func TestAC_BothWaysInAreOffAtFirst(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		got := testkit.Get[struct{ Network devicePorts }](w, "/v1/admin/configuration", nil).Network
		if got.Open || got.Direct != nil || len(got.Addresses) != 0 {
			t.Errorf("something is open: %+v", got)
		}
		w.Stop()
	})
}

func TestAC_TheDirectPortIsEncryptedAndNeedsALogin(t *testing.T) {
	addr := freeAddress(t)
	owner := bootWith(t, func(c *config.Config) {
		c.Network = config.Network{DirectListen: addr, DirectNames: []string{"127.0.0.1", "my-pc.lan"}}
	})
	// The phone accepts one certificate: the one whose fingerprint the owner was shown.
	var seen *x509.Certificate
	phone := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // The fingerprint is compared instead, as a person does.
		VerifyConnection:   func(s tls.ConnectionState) error { seen = s.PeerCertificates[0]; return nil },
	}}}
	eventually(t, "the direct port answers", func() bool { return status(phone, "https://"+addr+"/v1/health", "") == 200 })

	ports := portsOf(t, owner)
	if ports.Open || ports.Direct == nil || ports.Direct.Addresses[0] != "https://"+addr || !strings.HasPrefix(ports.Direct.Addresses[1], "https://my-pc.lan:") {
		t.Fatalf("the owner is told: %+v", ports)
	}
	sum := sha256.Sum256(seen.Raw)
	if hex.EncodeToString(sum[:]) != ports.Direct.Certificate {
		t.Error("the owner is told another fingerprint")
	}
	if err := seen.VerifyHostname("my-pc.lan"); err != nil {
		t.Error(err)
	}
	if s := status(phone, "https://"+addr+"/v1/station", ""); s != 401 {
		t.Errorf("no credential: %d, want 401", s)
	}
	if s := status(phone, "https://"+addr+"/v1/station", ownerLogin(t, owner)); s != 200 {
		t.Errorf("the owner's phone: %d, want 200", s)
	}
	if s := status(&http.Client{}, "http://"+addr+"/v1/health", ""); s == 200 {
		t.Error("it also answers without encryption")
	}
}

// Something in front, such as Tailscale Serve, encrypts and passes on. The page and a live
// answer that goes on have to come through it.
func TestAC_AnAddressInFront(t *testing.T) {
	addr := freeAddress(t)
	owner := bootWith(t, func(c *config.Config) {
		c.Network = config.Network{Listen: addr, Addresses: []string{"https://my-pc.example.net"}}
	})
	at, err := url.Parse("http://" + addr)
	if err != nil {
		t.Fatal(err)
	}
	front := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(at))
	defer front.Close()
	phone := front.Client()
	eventually(t, "the station answers", func() bool { return status(phone, front.URL+"/v1/health", "") == 200 })
	if got := portsOf(t, owner); len(got.Addresses) != 1 || got.Addresses[0] != "https://my-pc.example.net" || got.Direct != nil {
		t.Errorf("the owner is told: %+v", got)
	}
	if s := status(phone, front.URL+"/v1/station", ""); s != 401 {
		t.Errorf("no credential: %d, want 401", s)
	}
	secret := ownerLogin(t, owner)
	call := func(method, path, body string) *http.Response {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		t.Cleanup(cancel)
		req, err := http.NewRequestWithContext(ctx, method, front.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+secret)
		req.Header.Set("Idempotency-Key", "from-the-phone")
		resp, err := phone.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		return resp
	}
	raw, _ := io.ReadAll(call("GET", "/", "").Body)
	if !strings.Contains(string(raw), "<title>AetherRF</title>") {
		t.Errorf("the page: %s", raw)
	}
	var job struct{ ID string }
	if err := json.NewDecoder(call("POST", "/v1/jobs", `{"profile_id":"fm_baseline","live":true,"start_within_seconds":60}`).Body).Decode(&job); err != nil || job.ID == "" {
		t.Fatalf("no live view: %v", err)
	}
	eventually(t, "the live view comes through", func() bool {
		var first struct{ Type string }
		return json.NewDecoder(call("GET", "/v1/jobs/"+job.ID+"/live", "").Body).Decode(&first) == nil && first.Type == "status"
	})
	call("POST", "/v1/jobs/"+job.ID+"/cancel", "")
}
