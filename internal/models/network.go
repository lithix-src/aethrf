// Package models talks to a model that the owner configured. It is the only package that
// connects to anything outside of the station, and it connects only to the address in the
// configuration.
package models

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

// Network finds and reaches addresses. Tests have one of their own.
type Network interface {
	Lookup(ctx context.Context, host string) ([]netip.Addr, error)
	Dial(ctx context.Context, address string) (net.Conn, error)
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
