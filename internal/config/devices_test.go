package config

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
)

func TestWaysInForOtherDevices(t *testing.T) {
	const open = "listen: 127.0.0.1:8437, "
	for in, want := range map[string]string{
		open + "addresses: ['https://my-pc.tail1234.ts.net']":                                  "",
		open + "addresses: ['https://my-pc.tail1234.ts.net:8443/']":                            "",
		open + "addresses: ['http://my-pc.tail1234.ts.net']":                                   "must look like https://",
		open + "addresses: ['https://my-pc.lan/page']":                                         "must look like https://",
		open + "addresses: ['https://8.8.8.8']":                                                "on the internet",
		"addresses: ['https://my-pc.lan']":                                                     "network.listen",
		"direct_listen: 0.0.0.0:8443, direct_names: [192.168.1.20]":                            "",
		"direct_listen: 0.0.0.0:8443, direct_names: [my-pc.lan, 10.6.0.1, 100.101.1.2]":        "",
		"direct_listen: 0.0.0.0:8443":                                                          "direct_names",
		"direct_names: [192.168.1.20]":                                                         "direct_listen",
		"direct_listen: 0.0.0.0:8443, direct_names: [8.8.8.8]":                                 "on the internet",
		"direct_listen: 0.0.0.0:8443, direct_names: ['https://my-pc']":                         "not a host name",
		"direct_listen: '0.0.0.0', direct_names: [my-pc]":                                      "a port",
		open + "direct_listen: 127.0.0.1:8437, direct_names: [my-pc]":                          "another port",
		"guest_listen: 127.0.0.1:8438, guest_address: 'https://my-pc.example.net:8443'":        "",
		"guest_listen: 127.0.0.1:8438":                                                         "guest_address",
		"guest_address: 'https://my-pc.example.net'":                                           "guest_listen",
		"guest_listen: 127.0.0.1:8438, guest_address: 'http://my-pc.example.net'":              "must look like https://",
		"guest_listen: 127.0.0.1:8438, guest_address: 'https://my-pc.example.net/x'":           "must look like https://",
		open + "guest_listen: 127.0.0.1:8437, guest_address: 'https://my-pc.example.net:8443'": "a port of its own",
	} {
		_, err := Parse([]byte(bare+"network: { "+in+" }\n"), func(string) string { return "" })
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", in, err, want)
		}
	}
}

func TestWaysInFromTheEnvironment(t *testing.T) {
	env := map[string]string{
		"AETHERRF_LISTEN": "127.0.0.1:8437", "AETHERRF_ADDRESSES": "https://my-pc.example.net",
		"AETHERRF_DIRECT_LISTEN": "0.0.0.0:8443", "AETHERRF_DIRECT_NAMES": "192.168.1.20, my-pc.lan",
	}
	c, err := Parse([]byte(bare), func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Network.DirectAddresses(); !slices.Equal(got, []string{"https://192.168.1.20:8443", "https://my-pc.lan:8443"}) {
		t.Errorf("direct addresses: %v", got)
	}
	if !slices.Equal(c.Network.Addresses, []string{"https://my-pc.example.net"}) {
		t.Errorf("addresses: %v", c.Network.Addresses)
	}
}

func TestPrivateAddresses(t *testing.T) {
	for in, want := range map[string]bool{
		"192.168.1.20": true, "10.6.0.2": true, "172.17.0.1": true, "100.101.1.2": true, "::ffff:192.168.1.20": true, "fd7a::1": true, "fe80::1%eth0": true,
		"8.8.8.8": false, "2001:db8::1": false, "100.128.0.1": false,
	} {
		if Private(netip.MustParseAddr(in)) != want {
			t.Errorf("%s: want private %v", in, want)
		}
	}
}
