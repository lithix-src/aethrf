package radios

import (
	"net"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

// shared is what some private networks across the internet give out, such as Tailscale.
var shared = netip.MustParsePrefix("100.64.0.0/10")

// Private says whether an address belongs to this computer or a private network.
func Private(a netip.Addr) bool {
	a = a.Unmap().WithZone("")
	return a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast() || shared.Contains(a)
}

var hostName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)

// Address returns the one way to write where a radio on another computer is. It looks nothing up,
// so a name may still turn out to lead to the internet.
func Address(s string) (string, bool) {
	host, port, err := net.SplitHostPort(strings.ToLower(strings.TrimSpace(s)))
	if err != nil || len(host) > 250 {
		return "", false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return "", false
	}
	if a, err := netip.ParseAddr(host); err == nil {
		if a.Zone() != "" || !Private(a) {
			return "", false
		}
		host = a.Unmap().String()
	} else if !hostName.MatchString(host) {
		return "", false
	}
	return net.JoinHostPort(host, strconv.FormatUint(n, 10)), true
}

// Host returns the part of an Address that names a computer, or "" if that is a single word, such
// as attic, which people also use for other things.
func Host(address string) string {
	if host, _, err := net.SplitHostPort(address); err == nil && strings.ContainsAny(host, ".:") {
		return host
	}
	return ""
}
