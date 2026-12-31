package hackrf

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radiolink"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// share starts share-radio with a server behind it that greets like rtl_tcp and says no more.
func share(t *testing.T) (address string, key radios.Key) {
	t.Helper()
	listen := func() net.Listener {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		return ln
	}
	radio, front := listen(), listen()
	go func() {
		for {
			c, err := radio.Accept()
			if err != nil {
				return
			}
			_, _ = c.Write([]byte("RTL0\x00\x00\x00\x05\x00\x00\x00\x1d"))
		}
	}()
	id, err := radiolink.NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); _ = radio.Close() })
	go func() {
		_ = radiolink.Share{Identity: id, Radio: radio.Addr().String(), Say: func(string) {}}.Serve(ctx, front)
	}()
	return front.Addr().String(), id.Key()
}

func TestLink_TheProgramGetsAProtectedConnection(t *testing.T) {
	at, key := share(t)
	dir := install(t, fake{})
	a := computer(t, dir, nil).Open(radios.RTLTCP, at)
	req := farScan(false)
	req.Serial, req.Key = at, key
	for range 2 { // The second one gets a connection of its own.
		if _, err := a.Observe(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	view, some := nth(3)
	live, finish := liveAt(98_500_000, view)
	live.Serial, live.Key = at, key
	r := observe(context.Background(), a, live)
	until(t, some, r)
	close(finish)
	if r := got(t, r); r.err != nil || r.e.HardwareSerial != at {
		t.Errorf("%+v", r.err)
	}
	for _, line := range ran(t, dir, tunerTool) {
		if !strings.Contains(line, "-t fd:3 ") || strings.Contains(line, key.Reveal()) {
			t.Errorf("%q", line)
		}
	}
}

func TestLink_WithoutProtectionItDoesNotGoOn(t *testing.T) {
	at, key := share(t)
	_, other := share(t)
	plain, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = plain.Close() }()
	go func() {
		if c, err := plain.Accept(); err == nil {
			_, _ = c.Write([]byte("RTL0\x00\x00\x00\x05\x00\x00\x00\x1d"))
			time.Sleep(time.Second)
			_ = c.Close()
		}
	}()
	dir := install(t, fake{})
	for name, c := range map[string]struct {
		at  string
		key radios.Key
	}{"rtl_tcp alone": {plain.Addr().String(), key}, "another computer": {at, other}} {
		a := computer(t, dir, nil).Open(radios.RTLTCP, c.at)
		req := farScan(false)
		req.Serial, req.Key = c.at, c.key
		_, err := a.Observe(context.Background(), req)
		if f := fault(t, err); f.Reason != evidence.ReasonNotTrusted || strings.Contains(f.Detail, "127.0.0.1") {
			t.Errorf("%s: %+v", name, f)
		}
	}
	if n := len(ran(t, dir, tunerTool)); n != 0 {
		t.Errorf("the program ran %d times", n)
	}
}
