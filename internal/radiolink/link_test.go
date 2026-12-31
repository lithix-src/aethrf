package radiolink

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/radios"
)

func listen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

// rtlTCP stands in for rtl_tcp: it greets, and passes on what it hears.
func rtlTCP(t *testing.T) (at string, heard <-chan byte) {
	t.Helper()
	ln, out := listen(t), make(chan byte, 100)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = c.Write([]byte("RTL0 greeting"))
			for one := make([]byte, 1); ; {
				if _, err := c.Read(one); err != nil {
					break
				}
				out <- one[0]
			}
			_ = c.Close()
		}
	}()
	return ln.Addr().String(), out
}

func sharing(t *testing.T, radio string) (at string, key radios.Key) {
	t.Helper()
	id, err := NewIdentity()
	if err != nil {
		t.Fatal(err)
	}
	ln := listen(t)
	ended := make(chan error, 1)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { ended <- Share{id, radio, func(what string) { t.Log(what) }}.Serve(ctx, ln) }()
	t.Cleanup(func() {
		cancel()
		if err := <-ended; err != nil {
			t.Error(err)
		}
	})
	return ln.Addr().String(), id.Key()
}

func TestTheLinkPassesOnWhatIsNeeded(t *testing.T) {
	radio, heard := rtlTCP(t)
	at, key := sharing(t, radio)
	c, err := Dial(context.Background(), at, key)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	hello := make([]byte, 13)
	if _, err := io.ReadFull(c, hello); err != nil || string(hello) != "RTL0 greeting" {
		t.Fatalf("%q, %v", hello, err)
	}
	if _, err := c.Write([]byte{1, 5, 0, 0, 0, 14, 0, 0, 0, 0, 14, 0, 0, 0, 1, 1, 6, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	// The supply for an antenna amplifier is switched off, and never on. Asking for it ends the link.
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Read(hello); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("it goes on: %v", err)
	}
	got := make([]byte, 10)
	for i := range got {
		got[i] = <-heard
	}
	time.Sleep(50 * time.Millisecond)
	if len(heard) > 0 {
		t.Error("the radio heard more")
	}
	if !bytes.Equal(got, []byte{1, 5, 0, 0, 0, 14, 0, 0, 0, 0}) {
		t.Errorf("the radio heard %v", got)
	}
}

func TestOneProgramAtATime(t *testing.T) {
	radio, _ := rtlTCP(t)
	at, key := sharing(t, radio)
	first, err := Dial(context.Background(), at, key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Dial(context.Background(), at, key); !errors.Is(err, ErrBusy) {
		t.Errorf("%v", err)
	}
	time.AfterFunc(200*time.Millisecond, func() { _ = first.Close() })
	next, err := Dial(context.Background(), at, key) // It waits for the one that ends.
	if err != nil {
		t.Fatal(err)
	}
	_ = next.Close()
}

func TestWhoGetsNothing(t *testing.T) {
	radio, heard := rtlTCP(t)
	at, key := sharing(t, radio)
	_, other := sharing(t, radio)
	mixed := key
	mixed.Secret = other.Secret
	nobody := listen(t)
	_ = nobody.Close()
	closed, _ := sharing(t, nobody.Addr().String())
	for name, c := range map[string]struct {
		at   string
		key  radios.Key
		want error
	}{
		"nobody there":           {nobody.Addr().String(), key, ErrNoAnswer},
		"rtl_tcp without a lock": {radio, key, ErrNotProtected},
		"another computer":       {at, other, ErrStranger},
		"another secret":         {at, mixed, ErrRefused},
		"none of its keys":       {closed, key, ErrStranger},
	} {
		if _, err := Dial(context.Background(), c.at, c.key); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	// Without the protocol there is not even a greeting.
	plain, err := net.Dial("tcp", at)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = plain.Close() }()
	_, _ = plain.Write([]byte{1, 5, 0, 0, 0})
	said, _ := io.ReadAll(plain)
	if bytes.Contains(said, []byte("RTL0")) {
		t.Errorf("it said %q", said)
	}
	// Not even rtl_tcp without a lock did, which would take anything for commands.
	if len(heard) != 0 {
		t.Error("the radio heard something")
	}
}

func TestNoRadioThere(t *testing.T) {
	nobody := listen(t)
	_ = nobody.Close()
	at, key := sharing(t, nobody.Addr().String())
	if _, err := Dial(context.Background(), at, key); !errors.Is(err, ErrNoRadio) {
		t.Errorf("%v", err)
	}
}

// Who takes the place of the other computer never sees the secret.
func TestAStrangerGetsNoSecret(t *testing.T) {
	mine, _ := NewIdentity()
	thief, _ := NewIdentity()
	cert, err := thief.certificate()
	if err != nil {
		t.Fatal(err)
	}
	ln, got := listen(t), make(chan int, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		_, _ = io.WriteString(c, banner)
		tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, NextProtos: []string{protocol}})
		all, _ := io.ReadAll(tc)
		got <- len(all)
	}()
	if _, err := Dial(context.Background(), ln.Addr().String(), mine.Key()); !errors.Is(err, ErrStranger) {
		t.Errorf("%v", err)
	}
	if n := <-got; n != 0 {
		t.Errorf("it got %d bytes", n)
	}
}

func TestAnIdentityIsKept(t *testing.T) {
	file := filepath.Join(t.TempDir(), "new", "share-radio.key")
	first, made, err := LoadIdentity(file)
	if err != nil || !made {
		t.Fatal(made, err)
	}
	again, made, err := LoadIdentity(file)
	if err != nil || made || first.Key() != again.Key() {
		t.Errorf("made %v, %v", made, err)
	}
	if s, err := os.Stat(file); err != nil || s.Mode().Perm() != 0o600 {
		t.Errorf("%v, %v", s.Mode(), err)
	}
	if err := os.WriteFile(file, []byte("abcdef"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadIdentity(file); err == nil || strings.Contains(err.Error(), "abcdef") {
		t.Errorf("%v", err)
	}
}

func TestKeysAreKept(t *testing.T) {
	dir := t.TempDir()
	k, err := OpenKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := NewIdentity()
	if err := k.Set("pi.lan:1234", id.Key()); err != nil {
		t.Fatal(err)
	}
	if k, err = OpenKeys(dir); err != nil || k.Of("pi.lan:1234") != id.Key() || k.Of("shed.lan:1234").Given() {
		t.Errorf("%v", err)
	}
	if err := k.Set("pi.lan:1234", radios.Key{}); err != nil || k.Of("pi.lan:1234").Given() {
		t.Errorf("%v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, keysFile), []byte("rfr_x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if k, err = OpenKeys(dir); err == nil || strings.Contains(err.Error(), "rfr_x") || k.Of("pi.lan:1234").Given() {
		t.Errorf("%v", err)
	}
}
