package hackrf

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
)

const second = "000000000000000000000000deadbeef" // In the capture info-two.

func computer(t *testing.T, dir string, usb map[string][3]string) *Host {
	t.Helper()
	root := t.TempDir()
	for port, d := range usb {
		at := filepath.Join(root, "sys/bus/usb/devices", port)
		if err := os.MkdirAll(at, 0o700); err != nil {
			t.Fatal(err)
		}
		for i, name := range []string{"idVendor", "idProduct", "serial"} {
			if d[i] == "" {
				continue
			}
			if err := os.WriteFile(filepath.Join(at, name), []byte(d[i]+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return NewHost(Options{ToolDir: dir, Root: root})
}

// Two adapters use two boards, each with its own serial and check.
func TestHost_TwoBoards(t *testing.T) {
	dir := install(t, fake{Info: "info-two"})
	h := computer(t, dir, nil)
	for _, one := range []struct{ mine, other string }{{serial, second}, {second, serial}} {
		req := fm()
		req.Serial, req.Others = one.mine, []string{one.other}
		e, err := h.Open(radios.HackRF, one.mine).Observe(context.Background(), req)
		if err != nil || e.HardwareSerial != one.mine {
			t.Errorf("asked for %s, got %s, %v", one.mine, e.HardwareSerial, err)
		}
	}
}

// The other radios of the station are no strangers: this one is missing, not exchanged.
func TestHost_OnlyTheOtherOneIsThere(t *testing.T) {
	h := computer(t, install(t, fake{Info: "info-ok"}), nil)
	req := fm()
	req.Serial, req.Others = second, []string{serial}
	_, err := h.Open(radios.HackRF, second).Observe(context.Background(), req)
	if f := wantFault(t, err, evidence.HardwareFault, evidence.ReasonDeviceNotFound, second); f.Found != "" {
		t.Errorf("found %s", f.Found)
	}
}

// While one program opens its board, no other program asks who is there.
func TestHost_ChecksWaitUntilABoardIsOpen(t *testing.T) {
	dir := install(t, fake{Info: "info-two", Sweep: "hang"})
	h := computer(t, dir, nil)
	ctx, cancel := context.WithCancel(context.Background())
	req := fm()
	req.Serial = serial
	ended := make(chan struct{})
	go func() { defer close(ended); _, _ = h.Open(radios.HackRF, serial).Observe(ctx, req) }()
	for len(ran(t, dir, "hackrf_sweep")) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	soon, stop := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer stop()
	other := fm()
	other.Serial = second
	if _, err := h.Open(radios.HackRF, second).Observe(soon, other); err == nil {
		t.Error("it did not wait")
	}
	if n := len(ran(t, dir, "hackrf_info")); n != 1 {
		t.Errorf("hackrf_info ran %d times while a board was being opened", n)
	}
	cancel()
	<-ended
}

// Nor does it switch another board off, because it would open every free one to find it.
func TestHost_SwitchingOffWaitsUntilABoardIsOpen(t *testing.T) {
	dir := install(t, fake{})
	h := computer(t, dir, nil)
	leave, err := h.gate.enter(context.Background()) // As another board that is being opened.
	if err != nil {
		t.Fatal(err)
	}
	defer leave()
	soon, stop := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer stop()
	a := h.Open(radios.HackRF, second).(*Adapter)
	a.board = second // It was checked before.
	other := fm()
	other.Serial = second
	if _, err := a.Observe(soon, other); err == nil {
		t.Error("it did not wait")
	}
	if got := ran(t, dir, listenTool); got != nil {
		t.Errorf("ran %q while a board was being opened", got)
	}
}

func TestHost_ListsWhatIsConnected(t *testing.T) {
	dir := install(t, fake{})
	h := computer(t, dir, map[string][3]string{
		"1-1": {"1d50", "6089", serial}, "1-2": {"0bda", "2838", "00000001"}, "1-3": {"1d50", "60a1", "x"}, "2-1": {"1d50", "6089", ""}, "usb1": {"1d6b", "0002", "x"},
	})
	found, err := h.Connected()
	if err != nil || len(found) != 4 {
		t.Fatalf("found %+v, %v", found, err)
	}
	if f := found[0]; f.Kind != radios.HackRF || f.Serial != serial || f.Detail != "" || f.USBID != "1d50:6089" {
		t.Errorf("the HackRF: %+v", f)
	}
	if f := found[1]; f.Kind != radios.RTLSDR || f.Serial != "00000001" || f.Detail != "" {
		t.Errorf("the RTL-SDR: %+v", f)
	}
	if f := found[2]; f.Kind != "" || f.Model != "Airspy" || f.Detail == "" {
		t.Errorf("the Airspy: %+v", f)
	}
	if f := found[3]; f.Detail == "" {
		t.Errorf("a HackRF without a serial number cannot be told apart: %+v", f)
	}
	if n := len(ran(t, dir, "hackrf_info")); n != 0 {
		t.Error("looking opened a radio")
	}
}
