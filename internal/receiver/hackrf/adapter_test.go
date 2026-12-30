package hackrf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// host is a pretend machine. files are created under its root.
func host(t *testing.T, dir string, files map[string]string) *Adapter {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return New(Options{ToolDir: dir, Root: root})
}

func fm() receiver.Request {
	return receiver.Request{JobID: "job_1", Profile: profile.Profile{
		ID: "fm", Class: profile.SpectrumSweep, MaxDuration: 30 * time.Second,
		Sweep: &profile.Sweep{
			StartHz: 88e6, StopHz: 108e6, BinWidthHz: 100_000, Sweeps: 1, Gains: profile.Gains{LNAGainDB: 16, VGAGainDB: 20},
		},
	}}
}

func wantFault(t *testing.T, err error, kind evidence.FaultKind, reason string, says ...string) *evidence.Fault {
	t.Helper()
	var f *evidence.Fault
	if !errors.As(err, &f) || f.Kind != kind || f.Reason != reason {
		t.Fatalf("got %v, want %s (%s)", err, kind, reason)
	}
	for _, s := range says {
		if !strings.Contains(f.Detail, s) {
			t.Errorf("detail %q does not mention %q", f.Detail, s)
		}
	}
	if strings.Contains(f.Detail, "sudo") {
		t.Errorf("detail %q suggests running as root", f.Detail)
	}
	return f
}

func TestObserve(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	before := time.Now()
	e, err := a.Observe(context.Background(), fm())
	if err != nil {
		t.Fatal(err)
	}
	if e.Mode != evidence.ModeHackRF || e.HardwareSerial != serial || e.AppliedGains != fm().Profile.Sweep.Gains {
		t.Errorf("evidence %+v", e)
	}
	if e.StartedAt.Before(before.Add(-10*time.Millisecond)) || !e.EndedAt.After(e.StartedAt) || e.EndedAt.After(time.Now()) {
		t.Errorf("it ran from %v to %v", e.StartedAt, e.EndedAt)
	}
	if s := e.Spectrum; s.StartHz != 88e6 || len(s.Data) != 204 || int(s.BinWidthHz) != 98039 {
		t.Errorf("%d bins of %v Hz from %d", len(s.Data), s.BinWidthHz, s.StartHz)
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -l 16 -g 20 -f 88:108 -w 100000 -N 1"
	if got := ran(t, dir, "hackrf_sweep"); len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	if _, err := a.Observe(context.Background(), fm()); err != nil {
		t.Fatal(err)
	}
	if n := len(ran(t, dir, "hackrf_info")); n != 1 {
		t.Errorf("a healthy board was checked %d times, want once", n)
	}
}

// hackrf_sweep would switch both off in the middle of its first sweep, when the board may be
// writing to the same chip. So it happens before every sweep, while the board rests.
func TestObserve_SwitchesOffBeforeTheSweep(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	a := host(t, dir, nil)
	for range 2 {
		if _, err := a.Observe(context.Background(), fm()); err != nil {
			t.Fatal(err)
		}
	}
	want := "env=[TZ=UTC] args=-d " + serial + " -o"
	if got := ran(t, dir, listenTool); len(got) != 2 || got[0] != want || got[1] != want {
		t.Errorf("ran  %q\nwant %q twice", got, want)
	}
}

// Without the program that does it, the sweep itself has to say it. The station never relies on
// what somebody else left behind.
func TestObserve_SwitchesOffInTheSweepIfNothingElseCan(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	if err := os.Remove(filepath.Join(dir, listenTool)); err != nil {
		t.Fatal(err)
	}
	if _, err := host(t, dir, nil).Observe(context.Background(), fm()); err != nil {
		t.Fatal(err)
	}
	if got := ran(t, dir, "hackrf_sweep"); len(got) != 1 || !strings.Contains(got[0], " -a 0 -p 0 ") {
		t.Errorf("ran %q", got)
	}
}

// Nobody knows then whether they are off, so nothing is measured.
func TestObserve_NoSweepIfSwitchingOffFails(t *testing.T) {
	dir := install(t, fake{Info: "info-ok", Rx: "refuse"})
	if _, err := host(t, dir, nil).Observe(context.Background(), fm()); err == nil {
		t.Error("it measured")
	}
	if got := ran(t, dir, "hackrf_sweep"); got != nil {
		t.Errorf("ran %q", got)
	}
}

func TestObserve_ReportsProgress(t *testing.T) {
	a := host(t, install(t, fake{Info: "info-ok"}), nil)
	req := fm()
	req.Profile.Sweep.Sweeps = 3
	var seen []int
	req.Progress = func(n int) { seen = append(seen, n) }
	if _, err := a.Observe(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if len(seen) == 0 || seen[len(seen)-1] != 3 {
		t.Errorf("progress %v, want to end at 3", seen)
	}
}

// The tool switches the amplifier on after sweeping began.
func TestObserve_DropsTheSweepBeforeTheAmplifierIsOn(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	req := fm()
	req.Profile.Sweep.Gains.AmpEnabled = true
	e, err := host(t, dir, nil).Observe(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got := ran(t, dir, "hackrf_sweep")[0]; !strings.Contains(got, "-a 1 -p 0") || !strings.HasSuffix(got, "-N 2") {
		t.Errorf("ran %q", got)
	}
	if e.Summary.PeakDB != -60 || e.Summary.MedianDB != -60 || !e.AppliedGains.AmpEnabled {
		t.Errorf("summary %+v, want only the second sweep", e.Summary)
	}
}

func TestPreflight(t *testing.T) {
	linux := map[string]string{"proc/version": "Linux version 6.8.0-generic"}
	wsl := map[string]string{"proc/version": "Linux version 6.6.87.2-microsoft-standard-WSL2"}
	dfu := map[string]string{"sys/bus/usb/devices/1-1/idVendor": "1fc9\n", "sys/bus/usb/devices/1-1/idProduct": "000c\n"}
	for name, c := range map[string]struct {
		info   string
		files  map[string]string
		kind   evidence.FaultKind
		reason string
		says   []string
	}{
		"missing":        {"info-none", linux, evidence.HardwareFault, "device_not_found", []string{"cable", "PortaPack"}},
		"missing in WSL": {"info-none", wsl, evidence.HardwareFault, "device_not_found", []string{"cable", "usbipd list", "1d50:6089", "Attached"}},
		"recovery mode":  {"info-none", dfu, evidence.HardwareFault, "device_not_found", []string{"DFU", "reset"}},
		"denied":         {"info-denied", linux, evidence.ReceiverUnavailable, "access_denied", []string{"udev", "plugdev"}},
		"busy":           {"info-busy", linux, evidence.ReceiverUnavailable, "device_busy", []string{"another program"}},
		"old firmware":   {"info-old", linux, evidence.ReceiverUnavailable, "firmware_too_old", []string{"2018.01.1", "1.02", "1.04", "2021.03.1"}},
		"two boards":     {"info-two", linux, evidence.ReceiverUnavailable, "device_ambiguous", []string{serial, "deadbeef"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := install(t, fake{Info: c.info})
			_, err := host(t, dir, c.files).Observe(context.Background(), fm())
			f := wantFault(t, err, c.kind, c.reason, c.says...)
			if c.reason == "device_not_found" && name != "missing in WSL" && strings.Contains(f.Detail, "usbipd") {
				t.Errorf("detail %q talks about Windows", f.Detail)
			}
			if ran(t, dir, "hackrf_sweep") != nil {
				t.Error("it swept anyway")
			}
		})
	}
}

func TestIdentity(t *testing.T) {
	const other = "000000000000000000000000deadbeef"
	for name, c := range map[string]struct {
		info, expected, reason, found string
	}{
		"the expected one":      {"info-ok", serial, "", ""},
		"the expected of two":   {"info-two", serial, "", ""},
		"a different one":       {"info-ok", other, "device_identity_mismatch", serial},
		"busy, but not ours":    {"info-busy", other, "device_identity_mismatch", serial},
		"a serial like an flag": {"info-ok", "-h", "device_identity_mismatch", serial},
	} {
		t.Run(name, func(t *testing.T) {
			dir := install(t, fake{Info: c.info})
			req := fm()
			req.Serial = c.expected
			_, err := host(t, dir, nil).Observe(context.Background(), req)
			if c.reason == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			if f := wantFault(t, err, evidence.HardwareFault, c.reason, c.expected, c.found); f.Found != c.found {
				t.Errorf("found %q, want %q", f.Found, c.found)
			}
			if ran(t, dir, "hackrf_sweep") != nil {
				t.Error("it swept with the wrong board")
			}
		})
	}
}

func TestToolMissing(t *testing.T) {
	for _, tool := range []string{"hackrf_info", "hackrf_sweep"} {
		dir := install(t, fake{Info: "info-ok"})
		if err := os.Remove(filepath.Join(dir, tool)); err != nil {
			t.Fatal(err)
		}
		_, err := host(t, dir, nil).Observe(context.Background(), fm())
		_ = wantFault(t, err, evidence.ReceiverUnavailable, "tool_missing", tool)
	}
}

func TestSweepFailures(t *testing.T) {
	for name, c := range map[string]struct {
		f      fake
		kind   evidence.FaultKind
		reason string
	}{
		"unplugged, exit 0":     {fake{Sweep: "sweep-unplug", InfoAfter: "info-none"}, evidence.HardwareFault, "usb_disconnected"},
		"stopped by itself":     {fake{Sweep: "sweep-unplug"}, evidence.HardwareFault, "tool_failure"},
		"no data":               {fake{Sweep: "sweep-silent"}, evidence.HardwareFault, "tool_failure"},
		"taken in the meantime": {fake{Sweep: "sweep-busy", InfoAfter: "info-busy"}, evidence.ReceiverUnavailable, "device_busy"},
		"denied by now":         {fake{Sweep: "sweep-denied", InfoAfter: "info-denied"}, evidence.ReceiverUnavailable, "access_denied"},
		"gone by now":           {fake{Sweep: "sweep-denied", InfoAfter: "info-none"}, evidence.HardwareFault, "device_not_found"},
		"nonsense":              {fake{Sweep: "garbage"}, evidence.HardwareFault, "tool_failure"},
		"too few sweeps":        {fake{Rows: 2}, evidence.HardwareFault, "tool_failure"},
	} {
		t.Run(name, func(t *testing.T) {
			c.f.Info = "info-ok"
			req := fm()
			req.Profile.Sweep.Sweeps = 3
			dir := install(t, c.f)
			a := host(t, dir, nil)
			e, err := a.Observe(context.Background(), req)
			_ = wantFault(t, err, c.kind, c.reason)
			if e.Spectrum != nil || e.Summary != nil {
				t.Errorf("a failed sweep returned evidence %+v", e)
			}
			n := len(ran(t, dir, "hackrf_info"))
			_, _ = a.Observe(context.Background(), req)
			if len(ran(t, dir, "hackrf_info")) == n {
				t.Error("the board was not checked again after a fault")
			}
		})
	}
}

// Whoever withdraws permission must be able to rely on the process being gone.
func TestStopEndsTheProcess(t *testing.T) {
	for _, how := range []string{"hang", "stubborn", "sweeping"} {
		t.Run(how, func(t *testing.T) {
			f := fake{Info: "info-ok", Sweep: how}
			if how == "sweeping" {
				f.Sweep, f.SlowMS = "", 100
			}
			dir := install(t, f)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			go func() {
				for ran(t, dir, "hackrf_sweep") == nil {
					time.Sleep(5 * time.Millisecond)
				}
				time.Sleep(50 * time.Millisecond)
				cancel()
			}()
			req := fm()
			req.Profile.Sweep.Sweeps = 1000
			start := time.Now()
			e, err := host(t, dir, nil).Observe(ctx, req)
			if !errors.Is(err, context.Canceled) || e.Spectrum != nil {
				t.Errorf("got %v", err)
			}
			if took := time.Since(start); took > 4*time.Second {
				t.Errorf("it took %v, but the station waits only 5 s", took)
			}
		})
	}
}
