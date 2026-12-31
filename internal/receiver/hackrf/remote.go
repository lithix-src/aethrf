package hackrf

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// lookupTime is how long finding the address of a name may take.
const lookupTime = 3 * time.Second

// locate finds where a radio on another computer is. The name is looked up here and the program gets
// the number that was checked, so that a name cannot lead somewhere else afterwards. What it says
// goes to everyone who sees the radio, so no fault names the address.
func (a *Adapter) locate(ctx context.Context, where string) error {
	host, port, err := net.SplitHostPort(where)
	if err != nil {
		return unreachable("Its address makes no sense.")
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		return unreachable("Its address makes no sense.")
	}
	found := []netip.Addr{}
	if one, err := netip.ParseAddr(host); err == nil {
		found = append(found, one)
	} else {
		look := a.opts.Lookup
		if look == nil {
			look = func(ctx context.Context, host string) ([]netip.Addr, error) {
				return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
			}
		}
		ctx, cancel := context.WithTimeout(ctx, lookupTime)
		defer cancel()
		if found, err = look(ctx, host); err != nil || len(found) == 0 {
			return unreachable("Its name leads nowhere. Check that the station has a network. Names ending in .local often do not work in a container: use the IP address then.")
		}
	}
	for _, one := range found {
		if radios.Private(one) {
			a.at = netip.AddrPortFrom(one.Unmap().WithZone(""), uint16(n))
			return nil
		}
	}
	return unavailable(evidence.ReasonNotPrivate, "Its name leads to an address on the internet. The station connects to receivers only in private networks, and sent nothing there.")
}

func unreachable(why string) error {
	return unavailable(evidence.ReasonSourceUnreachable, why)
}

// diagnoseRemote makes a fault of what the program said. None of it blames the radio, which nobody
// here can ask.
func diagnoseRemote(failure error) error {
	said := failure.Error()
	for _, known := range []struct{ said, reason, detail string }{
		{"no greeting", evidence.ReasonDeviceBusy, "The other computer accepts the connection and says nothing. rtl_tcp serves one program at a time: close the other one that uses it."},
		{"too slow", evidence.ReasonNetworkTooSlow, "The samples came more than 2 seconds late. The station needs about 5 MB each second from there, so use a cable instead of Wi-Fi, or a stronger Wi-Fi."},
		{"no answer to a test", evidence.ReasonSourceUnreachable, "It greets like rtl_tcp and does not follow its commands. Use rtl_tcp from the package rtl-sdr."},
		{"no answer", evidence.ReasonSourceUnreachable, "Nothing answers there. Check that the other computer is on, that rtl_tcp runs with -a and an address that others reach, and that the station has a network."},
		{"not rtl_tcp", evidence.ReasonSourceUnreachable, "Something else answers there, and not rtl_tcp. Check the port. If share-radio runs there, the station needs its key: enter it under Settings, Radios."},
		{"unknown tuner", evidence.ReasonAdapterError, "The RTL-SDR there has a tuner that the station does not know."},
		{"silent", evidence.ReasonSourceUnreachable, "It stopped sending. Check the other computer, its radio and the network."},
		{"ended", evidence.ReasonSourceUnreachable, "It ended the connection. Check the other computer and its radio."},
	} {
		if strings.Contains(said, "network failed: "+known.said) {
			return unavailable(known.reason, known.detail)
		}
	}
	if strings.Contains(said, errStalled.Error()) {
		return unreachable("It sent nothing for 5 seconds.")
	}
	return unavailable(evidence.ReasonAdapterError, "Receiving over the network failed: "+said)
}
