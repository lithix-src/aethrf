package scenario

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func freeAddress(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().String()
}

// boot runs a whole daemon in real time and returns a client for its owner socket.
func boot(t *testing.T, network config.Network) *http.Client {
	t.Helper()
	return bootWith(t, func(c *config.Config) { c.Network = network })
}

func bootWith(t *testing.T, change func(*config.Config)) *http.Client {
	t.Helper()
	w := testkit.NewWorld(t)
	change(&w.Cfg)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, station.Options{
			Config: w.Cfg, Receiver: w.Rx, Version: "test", Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		})
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("daemon: %v", err)
		}
	})
	return &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", filepath.Join(w.Cfg.DataDir, "s.sock"))
	}}}
}

func status(c *http.Client, url, token string) int {
	req, err := http.NewRequest(http.MethodGet, url, http.NoBody)
	if err != nil {
		return 0
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.Do(req)
	if err != nil {
		return 0
	}
	_ = resp.Body.Close()
	return resp.StatusCode
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting until %s", what)
}

func TestNetwork_ThePortNeedsALogin(t *testing.T) {
	addr := freeAddress(t)
	owner := boot(t, config.Network{Listen: addr})
	remote := &http.Client{}
	eventually(t, "the port answers", func() bool { return status(remote, "http://"+addr+"/v1/health", "") == 200 })
	if s := status(remote, "http://"+addr+"/v1/station", ""); s != 401 {
		t.Errorf("no credential: %d, want 401", s)
	}
	resp, err := owner.Post("http://localhost/v1/admin/clients", "application/json",
		strings.NewReader(`{"name":"viewer","kind":"standalone","scopes":["observe"],"profiles":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(body), `"secret":"`)
	secret, _, _ := strings.Cut(rest, `"`)
	if s := status(remote, "http://"+addr+"/v1/station", secret); s != 200 {
		t.Errorf("enrolled client: %d, want 200: %s", s, body)
	}
}

func TestNetwork_ClosedByDefault(t *testing.T) {
	owner := boot(t, config.Network{})
	eventually(t, "the socket answers", func() bool { return status(owner, "http://localhost/v1/station", "") == 200 })
}

func TestNetwork_ABrokenPortDoesNotStopTheStation(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	owner := boot(t, config.Network{Listen: ln.Addr().String()})
	eventually(t, "the socket answers", func() bool { return status(owner, "http://localhost/v1/station", "") == 200 })
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the port opens once it is free", func() bool {
		return status(&http.Client{}, "http://"+ln.Addr().String()+"/v1/health", "") == 200
	})
}
