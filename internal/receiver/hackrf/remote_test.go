package hackrf

import (
	"context"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

const pi = "pi.lan:1234"

// far returns an adapter for a pretend RTL-SDR on another computer, whose name leads to these.
func far(t *testing.T, f fake, leadsTo ...string) (receiver.Receiver, string) {
	t.Helper()
	dir := install(t, f)
	h := computer(t, dir, nil)
	h.opts.Lookup = func(_ context.Context, host string) (out []netip.Addr, err error) {
		if host != "pi.lan" {
			t.Errorf("it looked up %s", host)
		}
		for _, a := range leadsTo {
			out = append(out, netip.MustParseAddr(a))
		}
		return out, nil
	}
	return h.Open(radios.RTLTCP, pi), dir
}

func farScan(bias bool) receiver.Request {
	req := fmScan(1)
	req.Serial = pi
	req.Profile.Sweep.Gains.BiasTeeEnabled = bias
	return req
}

func TestRemote_ScansWithTheCheckedAddress(t *testing.T) {
	a, dir := far(t, fake{}, "8.8.8.8", "192.168.1.9")
	if c := a.Classes(); !slices.Contains(c, profile.BroadcastAudio) || slices.Contains(c, profile.BroadcastTV) {
		t.Errorf("classes %v", c)
	}
	e, err := a.Observe(context.Background(), farScan(true))
	if err != nil {
		t.Fatal(err)
	}
	if e.HardwareSerial != pi || !e.AppliedGains.Tuner || e.AppliedGains.BiasTeeEnabled {
		t.Errorf("%+v", e)
	}
	if got := ran(t, dir, tunerTool); len(got) != 1 || !strings.HasSuffix(got[0], "args=-t 192.168.1.9:1234 -g 360 -p 0 -r 88:107 -n 24 -N 1") {
		t.Errorf("%q", got)
	}
	req := planes(5)
	req.Serial = pi
	if e, err = a.Observe(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if got := addresses(e.Decoded); !slices.Equal(got, []string{"4840d6", "485020"}) {
		t.Errorf("aircraft %v", got)
	}
}

func TestRemote_SaysWhatIsWrong(t *testing.T) {
	home := []string{"192.168.1.9"}
	for name, c := range map[string]struct {
		says    string
		leadsTo []string
		reason  string
		runs    int
	}{
		"no such name":       {"", nil, evidence.ReasonSourceUnreachable, 0},
		"on the internet":    {"", []string{"8.8.8.8"}, evidence.ReasonNotPrivate, 0},
		"nothing there":      {"no answer", home, evidence.ReasonSourceUnreachable, 1},
		"another program":    {"not rtl_tcp", home, evidence.ReasonSourceUnreachable, 1},
		"in use":             {"no greeting", home, evidence.ReasonDeviceBusy, 1},
		"slow":               {"too slow", home, evidence.ReasonNetworkTooSlow, 1},
		"it went away":       {"ended", home, evidence.ReasonSourceUnreachable, 1},
		"commands are lost":  {"no answer to a test", home, evidence.ReasonSourceUnreachable, 1},
		"an unknown tuner":   {"unknown tuner", home, evidence.ReasonAdapterError, 1},
		"something else":     {"no socket", home, evidence.ReasonAdapterError, 1},
		"it stopped sending": {"silent", home, evidence.ReasonSourceUnreachable, 1},
	} {
		t.Run(name, func(t *testing.T) {
			a, dir := far(t, fake{Rx: "far", Says: c.says}, c.leadsTo...)
			_, err := a.Observe(context.Background(), farScan(false))
			f := fault(t, err)
			if f.Kind != evidence.ReceiverUnavailable || f.Reason != c.reason || f.Detail == "" {
				t.Errorf("%+v", f)
			}
			if strings.Contains(f.Detail, "pi.lan") || strings.Contains(f.Detail, "192.168") || strings.Contains(f.Detail, "8.8.8.8") {
				t.Errorf("it names the address: %s", f.Detail)
			}
			if n := len(ran(t, dir, tunerTool)); n != c.runs {
				t.Errorf("the program ran %d times", n)
			}
		})
	}
}

func TestRemote_TwoStationsFromOneConnection(t *testing.T) {
	a, dir := far(t, fake{}, "192.168.1.9")
	v1, some := nth(3)
	one, finishOne := liveAt(98_500_000, v1)
	one.Serial = pi
	first := observe(context.Background(), a, one)
	until(t, some, first)
	v2, more := nth(3)
	two, finishTwo := liveAt(98_900_000, v2)
	two.Serial = pi
	second := observe(context.Background(), a, two)
	until(t, more, second)
	close(finishOne)
	r1 := got(t, first)
	close(finishTwo)
	for i, r := range []ended{r1, got(t, second)} {
		if r.err != nil || r.e.HardwareSerial != pi || !r.e.AppliedGains.Tuner {
			t.Fatalf("%d: %+v, %v", i, r.e.AppliedGains, r.err)
		}
		if s := r.e.Spectrum; s.StartHz < 97_300_000 || s.StartHz+int64(float64(len(s.Data))*s.BinWidthHz) > 99_100_000 {
			t.Errorf("%d: the spectrum begins at %d with %d bins", i, s.StartHz, len(s.Data))
		}
	}
	// rtl_tcp serves one program at a time, so there may be only one.
	if got := ran(t, dir, tunerTool); len(got) != 1 || !strings.Contains(got[0], "-t 192.168.1.9:1234 ") {
		t.Errorf("%q", got)
	}
}
