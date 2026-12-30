package radios

import "testing"

func TestAddress(t *testing.T) {
	for in, want := range map[string]string{
		"pi.lan:1234": "pi.lan:1234", " PI.lan:01234 ": "pi.lan:1234", "192.168.1.9:1234": "192.168.1.9:1234", "[::ffff:10.0.0.1]:80": "10.0.0.1:80",
		"[fd00::9]:1234": "[fd00::9]:1234", "localhost:1234": "localhost:1234", "100.80.1.2:1": "100.80.1.2:1",
		"": "", "pi.lan": "", "pi.lan:0": "", "pi.lan:65536": "", ":1234": "", "1.1.1.1:1234": "", "0.0.0.0:1234": "", "[fe80::1%eth0]:1234": "",
		"http://pi.lan:1234": "", "pi_lan:1234": "", "-pi:1234": "", "pi lan:1234": "", "pi.lan:12a": "", "255.255.255.255:1234": "",
	} {
		if got, ok := Address(in); got != want || ok != (want != "") {
			t.Errorf("%q becomes %q, %v; want %q", in, got, ok, want)
		}
	}
}
