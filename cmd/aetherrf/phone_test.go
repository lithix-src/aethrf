package main

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestTheAddressForAPhone(t *testing.T) {
	both := config.Network{Addresses: []string{"https://my-pc.example.net/"}, DirectListen: "0.0.0.0:8443", DirectNames: []string{"192.168.1.20"}}
	for _, c := range []struct {
		n      config.Network
		given  string
		want   string
		direct bool
	}{
		{both, "", "https://my-pc.example.net", false},
		{both, "https://192.168.1.20:8443", "https://192.168.1.20:8443", true},
		{config.Network{DirectListen: "0.0.0.0:8443", DirectNames: []string{"my-pc.lan"}}, "", "https://my-pc.lan:8443", true},
		{both, "http://192.168.1.20:8437", "", false}, // The login would cross the network in the clear.
		{config.Network{Listen: "127.0.0.1:8437"}, "", "", false},
	} {
		got, direct, err := phoneAddress(c.n, c.given)
		if got != c.want || direct != c.direct || (err != nil) != (c.want == "") {
			t.Errorf("%q: %q %v %v, want %q %v", c.given, got, direct, err, c.want, c.direct)
		}
	}
}

func TestSigningInAPhone(t *testing.T) {
	w := testkit.NewWorld(t)
	w.Cfg.Network = config.Network{DirectListen: "127.0.0.1:18443", DirectNames: []string{"127.0.0.1"}}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, station.Options{Config: w.Cfg, Receiver: w.Rx, Version: "test", Logger: slog.New(slog.DiscardHandler)})
	}()
	defer func() { cancel(); <-done }()
	var out bytes.Buffer
	var err error
	for range 100 {
		out.Reset()
		if err = signInPhone(w.Cfg, "", &out); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{`https://127\.0\.0\.1:18443/#sign-in=rfc_\w+`, `phone-\d{8}-\d{6}`, `([0-9A-F]{2} ){15}`, "▀", "revoke-client cli_"} {
		if !regexp.MustCompile(want).MatchString(text) {
			t.Errorf("%s is missing in:\n%s", want, text)
		}
	}
	for line := range strings.Lines(text) {
		if n := len([]rune(line)); n > 130 {
			t.Errorf("a line of %d characters", n)
		}
	}
}

func TestTheCodeForTheApp(t *testing.T) {
	w := testkit.NewWorld(t)
	w.Cfg.Network = config.Network{Listen: "127.0.0.1:18444", Addresses: []string{"https://my-pc.example.net"}}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, station.Options{Config: w.Cfg, Receiver: w.Rx, Version: "test", Logger: slog.New(slog.DiscardHandler)})
	}()
	defer func() { cancel(); <-done }()
	var out bytes.Buffer
	var err error
	for range 100 {
		out.Reset()
		if err = signInApp(w.Cfg, "", &out); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	if text := out.String(); !regexp.MustCompile(`https://my-pc\.example\.net/#sign-in=rfc_\w+`).MatchString(text) || strings.Contains(text, "rfc_once_") {
		t.Errorf("%s", text)
	}
	body, err := call(w.Cfg.Socket, request{method: "GET", path: "/v1/admin/clients"})
	if err != nil {
		t.Fatal(err)
	}
	made := body.(map[string]any)["clients"].([]any)[0].(map[string]any)
	if made["kind"] != "standalone" || len(made["scopes"].([]any)) != 3 {
		t.Errorf("%v", made)
	}
	// The app does not know the station's own certificate.
	if err := signInApp(config.Config{Network: config.Network{DirectListen: "0.0.0.0:8443", DirectNames: []string{"192.168.1.20"}}}, "", &out); err == nil {
		t.Error("a code that the app cannot use")
	}
}
