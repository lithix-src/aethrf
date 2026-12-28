package models

import "testing"

func TestGateway(t *testing.T) {
	const head = "Iface\tDestination\tGateway\tFlags\n"
	for table, want := range map[string]string{
		head + "eth0\t000011AC\t00000000\t0001\neth0\t00000000\t010011AC\t0003\n": "172.17.0.1",
		head + "eth0\t000011AC\t00000000\t0001\n":                                 "invalid IP",
		head + "lo\t00000000\t00000000\t0001\n":                                   "invalid IP",
		"":                                                                        "invalid IP", "eth0 00000000 zz": "invalid IP",
	} {
		if got := gateway(table).String(); got != want {
			t.Errorf("%q: %s, want %s", table, got, want)
		}
	}
}
