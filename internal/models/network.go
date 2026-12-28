// Package models talks to a model of the owner. It is the only package that connects
// to anything outside of the station: to an address of the configuration, one that an owner set or
// searches, and to the few services of package research that an owner turned on.
package models

import (
	"context"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

// Network finds and reaches addresses. Tests have one of their own.
type Network interface {
	Lookup(ctx context.Context, host string) ([]netip.Addr, error)
	Dial(ctx context.Context, address string) (net.Conn, error)
	// Gateway is the way out of this computer or container, or invalid if it is not known.
	Gateway() netip.Addr
	// Roots are the certificates to trust, or nil for those of the computer.
	Roots() *x509.CertPool
}

// Real is the computer's own network.
type Real struct{}

// Lookup implements Network.
func (Real) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// Dial implements Network.
func (Real) Dial(ctx context.Context, address string) (net.Conn, error) {
	return (&net.Dialer{Timeout: connectTime}).DialContext(ctx, "tcp", address)
}

// Roots implements Network.
func (Real) Roots() *x509.CertPool { return nil }

// Gateway implements Network. It is known on Linux only.
func (Real) Gateway() netip.Addr {
	raw, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return netip.Addr{}
	}
	return gateway(string(raw))
}

// gateway finds the default route in the kernel's table, which has addresses in reverse.
func gateway(table string) netip.Addr {
	for line := range strings.Lines(table) {
		f := strings.Fields(line)
		if len(f) < 3 || f[1] != "00000000" {
			continue
		}
		b, err := hex.DecodeString(f[2])
		if err != nil || len(b) != 4 || f[2] == "00000000" {
			continue
		}
		return netip.AddrFrom4([4]byte{b[3], b[2], b[1], b[0]})
	}
	return netip.Addr{}
}

const connectTime = 5 * time.Second

var (
	errPublic       = errors.New("the address is outside of this computer and private networks")
	errNotEncrypted = errors.New("the address is on the internet and the connection is not encrypted")
	errNoHost       = errors.New("the name leads nowhere")
)

// dialError says that an allowed address did not accept a connection.
type dialError struct{ error }

func (e *dialError) Unwrap() error { return e.error }

// shared is what providers and some private networks across the internet use.
var shared = netip.MustParsePrefix("100.64.0.0/10")

func private(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsLoopback() || a.IsPrivate() || shared.Contains(a)
}

// transport connects only where the configuration allows. The address is checked after the
// name was looked up, and then used itself, so that a name cannot lead somewhere else.
func transport(c config.Connection, n Network, encrypted bool) *http.Transport {
	return &http.Transport{
		// No proxy: it would see the evidence, and could lead anywhere.
		Proxy:                  nil,
		DisableKeepAlives:      true,
		TLSHandshakeTimeout:    connectTime,
		MaxResponseHeaderBytes: 64 << 10,
		DialContext: func(ctx context.Context, _, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			found := []netip.Addr{}
			if a, err := netip.ParseAddr(host); err == nil {
				found = append(found, a)
			} else if found, err = n.Lookup(ctx, host); err != nil || len(found) == 0 {
				return nil, errors.Join(errNoHost, err)
			}
			last := errPublic
			for _, a := range found {
				if !private(a) {
					if !c.AllowPublic || !a.Unmap().IsGlobalUnicast() {
						continue
					}
					if !encrypted {
						last = errNotEncrypted
						continue
					}
				}
				conn, err := n.Dial(ctx, net.JoinHostPort(a.Unmap().String(), port))
				if err == nil {
					return conn, nil
				}
				last = &dialError{err}
			}
			return nil, last
		},
	}
}
