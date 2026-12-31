package config

import (
	"net"
	"net/netip"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/radios"
)

// Private says whether an address belongs to this computer or a private network.
func Private(a netip.Addr) bool { return radios.Private(a) }

var hostName = regexp.MustCompile(`^(?i)[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// checkName accepts a private IP address or a host name.
func checkName(name string) string {
	if a, err := netip.ParseAddr(name); err == nil {
		if !Private(a) {
			return "is on the internet, and the station is only for private networks"
		}
		return ""
	}
	if len(name) > 253 || !hostName.MatchString(name) {
		return "is not a host name or an IP address"
	}
	return ""
}

// validateDevices checks the ways in for the owner's other devices.
func (n Network) validateDevices(fail func(format string, args ...any)) {
	n.validateGuests(fail)
	if len(n.Addresses) > 0 && n.Listen == "" {
		fail("network.addresses lead to network.listen, which is not set")
	}
	for _, at := range n.Addresses {
		u, err := url.Parse(at)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
			fail("network.addresses: %q must look like https://my-pc.example.net, and nothing after it", at)
		} else if why := checkName(u.Hostname()); why != "" {
			fail("network.addresses: %q %s", at, why)
		}
	}
	if n.DirectListen == "" {
		if len(n.DirectNames) > 0 {
			fail("network.direct_names is set but not network.direct_listen")
		}
		return
	}
	if !validListen(n.DirectListen) {
		fail("network.direct_listen %q must be an address and a port, such as 0.0.0.0:8443", n.DirectListen)
	}
	if n.DirectListen == n.Listen {
		fail("network.direct_listen must be another port than network.listen")
	}
	if len(n.DirectNames) == 0 {
		fail("network.direct_listen needs network.direct_names: what other devices call this computer, such as 192.168.1.20")
	}
	for _, name := range n.DirectNames {
		if why := checkName(name); why != "" {
			fail("network.direct_names: %q %s", name, why)
		}
	}
}

// DirectAddresses are where the direct port is reached.
func (n Network) DirectAddresses() []string {
	_, port, err := net.SplitHostPort(n.DirectListen)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(n.DirectNames))
	for _, name := range n.DirectNames {
		out = append(out, "https://"+net.JoinHostPort(name, port))
	}
	return out
}

func validListen(listen string) bool {
	_, port, err := net.SplitHostPort(listen)
	number, perr := strconv.Atoi(port)
	return err == nil && perr == nil && number >= 1 && number <= 65535
}

// validate refuses a port that would expose credentials by accident.
func (n Network) validate(fail func(format string, args ...any)) {
	n.validateDevices(fail)
	tls := n.TLSCert != "" || n.TLSKey != ""
	if n.Listen == "" {
		if tls || n.AllowPlaintext {
			fail("network has settings but no listen address")
		}
		return
	}
	host, _, _ := net.SplitHostPort(n.Listen)
	if !validListen(n.Listen) {
		fail("network.listen %q must be an address and a port, such as 127.0.0.1:8437", n.Listen)
		return
	}
	if tls {
		if n.TLSCert == "" || n.TLSKey == "" {
			fail("network.tls_cert and network.tls_key must be given together")
		} else if !filepath.IsAbs(n.TLSCert) || !filepath.IsAbs(n.TLSKey) {
			fail("network.tls_cert and network.tls_key must be absolute paths")
		}
		return
	}
	ip := net.ParseIP(host)
	if loopback := host == "localhost" || ip != nil && ip.IsLoopback(); !loopback && !n.AllowPlaintext {
		fail("network.listen %q can be reached from other machines, and credentials would cross the network in the clear: "+
			"set network.tls_cert and network.tls_key, or listen on 127.0.0.1. "+
			"Set network.allow_plaintext only if something else protects the port", n.Listen)
	}
}

// validateGuests keeps the public door apart from the others.
func (n Network) validateGuests(fail func(format string, args ...any)) {
	if n.GuestListen == "" && n.GuestAddress == "" {
		return
	}
	if !validListen(n.GuestListen) {
		fail("network.guest_listen %q must be an address and a port, such as 127.0.0.1:8438", n.GuestListen)
	}
	if n.GuestListen == n.Listen || n.GuestListen == n.DirectListen {
		fail("network.guest_listen needs a port of its own, because it leads to the internet and the others must not")
	}
	u, err := url.Parse(n.GuestAddress)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		fail("network.guest_address: %q must look like https://my-pc.example.ts.net:8443, and nothing after it", n.GuestAddress)
	}
	if slices.Contains(n.Addresses, n.GuestAddress) {
		fail("network.guest_address is also in network.addresses, and that one leads to the whole page")
	}
}
