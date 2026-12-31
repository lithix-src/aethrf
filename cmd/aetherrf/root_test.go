package main

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// Scenario BY, at the station's own computer.
func TestTheLinksForRoot(t *testing.T) {
	w := testkit.NewWorld(t)
	w.Cfg.Network = config.Network{Listen: "127.0.0.1:18445", Addresses: []string{"https://my-pc.example.net"}}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, station.Options{Config: w.Cfg, Receiver: w.Rx, Version: "test", Logger: slog.New(slog.DiscardHandler)})
	}()
	defer func() { cancel(); <-done }()
	var out bytes.Buffer
	wants := func(what string, err error, want string) {
		t.Helper()
		if err != nil || !regexp.MustCompile(want).MatchString(out.String()) {
			t.Errorf("%s: %v, and no %s in:\n%s", what, err, want, out.String())
		}
		out.Reset()
	}
	for range 100 {
		if _, err := rootIsOn(w.Cfg.Socket); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	const code = `root=[a-z2-7]{4}(-[a-z2-7]{4}){7}\n`
	wants("setup", rootSetup(w.Cfg, "", false, &out), `http://127\.0\.0\.1:18445/#`+code)
	wants("setup on a phone", rootSetup(w.Cfg, "", true, &out), `https://my-pc\.example\.net/#`+code)
	wants("signing in without root", signIn(w.Cfg, "", &out), `#sign-in=rfc_\w+\n`)
	for _, r := range []request{
		{"POST", "/v1/admin/root/recovery-codes", map[string]any{"replace": true}},
		{"POST", "/v1/admin/root", nil},
	} {
		if _, err := call(w.Cfg.Socket, r); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(1100 * time.Millisecond) // The name of a login has its second.
	wants("signing in", signIn(w.Cfg, "", &out), `#sign-in=rfc_\w+&`+code)
	wants("a phone", signInPhone(w.Cfg, "", &out), `#sign-in=rfc_once_\w+&`+code)
	reset, err := ownerCalls["root-reset"](nil)(nil)
	if err == nil {
		_, err = call(w.Cfg.Socket, reset)
	}
	if on, err2 := rootIsOn(w.Cfg.Socket); err != nil || err2 != nil || on {
		t.Errorf("after a reset: %v %v %v", on, err, err2)
	}
}
