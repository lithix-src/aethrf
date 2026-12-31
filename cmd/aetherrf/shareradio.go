package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/lithix-src/aetherrf/internal/radiolink"
	"github.com/lithix-src/aetherrf/internal/radios"
)

const shareText = `
Give this to your station: open Settings, Radios, On another computer, as an owner.

  Address  %s
  Key      %s

Whoever has the key can use this radio. Clear this window afterwards.
`

// shareRadio runs beside rtl_tcp on the computer that has the radio. It needs no station there.
func shareRadio(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("share-radio", flag.ContinueOnError)
	at := flags.String("listen", "", "the private address of this computer and a port, such as 192.168.1.20:1234")
	radio := flags.String("radio", "127.0.0.1:1234", "where rtl_tcp is, on this computer")
	file := flags.String("key-file", "", "where the key is kept (default: aetherrf/share-radio.key in your configuration folder)")
	show := flags.Bool("show-key", false, "print the address and the key again, and end")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	where, err := shareAddress(*at)
	if err != nil {
		return err
	}
	if inside, err := netip.ParseAddrPort(*radio); err != nil || !inside.Addr().IsLoopback() {
		return errors.New("--radio must be on this computer, such as 127.0.0.1:1234. Start rtl_tcp without -a, so that nobody else reaches it")
	}
	if *file == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return errors.New("there is no configuration folder; name a file with --key-file")
		}
		*file = filepath.Join(dir, "aetherrf", "share-radio.key")
	}
	id, made, err := radiolink.LoadIdentity(*file)
	if err != nil {
		return err
	}
	if made || *show {
		if _, err := fmt.Fprintf(out, shareText, where, id.Key().Reveal()); err != nil || *show {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", where)
	if err != nil {
		return fmt.Errorf("%w. If rtl_tcp has this address, start it without -a", err)
	}
	say := func(what string) { fmt.Fprintln(os.Stderr, "share-radio:", what) }
	say("the radio at " + *radio + " is shared at " + where + ", encrypted, with whoever has the key")
	return radiolink.Share{Identity: id, Radio: *radio, Say: say}.Serve(ctx, ln)
}

// shareAddress takes only numbers of a private network, so that nobody opens a radio to the internet.
func shareAddress(given string) (string, error) {
	if where, ok := radios.Address(given); ok {
		if a, err := netip.ParseAddrPort(where); err == nil && !a.Addr().IsUnspecified() {
			return where, nil
		}
	}
	var mine []string
	all, _ := net.InterfaceAddrs()
	for _, one := range all {
		if n, ok := one.(*net.IPNet); ok {
			if a, ok := netip.AddrFromSlice(n.IP); ok && radios.Private(a) && !a.IsLoopback() && a.Unmap().Is4() {
				mine = append(mine, a.Unmap().String()+":1234")
			}
		}
	}
	hint := ""
	if len(mine) > 0 {
		hint = ". This computer has " + strings.Join(mine, ", ")
	}
	return "", fmt.Errorf("--listen must be an address of this computer in a private network, with a port%s", hint)
}
