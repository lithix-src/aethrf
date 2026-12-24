package config

import (
	"net"
	"path/filepath"
	"strconv"
)

// validate refuses a port that would expose credentials by accident.
func (n Network) validate(fail func(format string, args ...any)) {
	tls := n.TLSCert != "" || n.TLSKey != ""
	if n.Listen == "" {
		if tls || n.AllowPlaintext {
			fail("network has settings but no listen address")
		}
		return
	}
	host, port, err := net.SplitHostPort(n.Listen)
	if number, perr := strconv.Atoi(port); err != nil || perr != nil || number < 1 || number > 65535 {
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
