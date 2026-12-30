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

// The board leaves the list of USB devices and comes back. Nothing opens it in between.
func TestRestart(t *testing.T) {
	dir := install(t, fake{Info: "info-ok"})
	h := computer(t, dir, map[string][3]string{"1-1": {"1d50", "6089", serial}})
	at := filepath.Join(h.opts.Root, "sys/bus/usb/devices/1-1")
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		for len(ran(t, dir, listenTool)) == 0 {
			time.Sleep(5 * time.Millisecond)
		}
		_ = os.Rename(at, at+"-away") // Its files are still listed, but not under a name with idVendor.
		_ = os.Rename(at+"-away/idVendor", at+"-away/was")
		time.Sleep(700 * time.Millisecond)
		if n := len(ran(t, dir, "hackrf_info")); n != 0 {
			t.Errorf("hackrf_info ran %d times while the board was away", n)
		}
		_ = os.Rename(at+"-away/was", at+"-away/idVendor")
	}()
	a := h.Open(radios.HackRF, serial).(*Adapter)
	if err := a.Restart(context.Background(), serial, nil); err != nil {
		t.Fatal(err)
	}
	<-gone
	if got, want := ran(t, dir, listenTool), "env=[TZ=UTC] args=-d "+serial+" -r"; len(got) != 1 || got[0] != want {
		t.Errorf("ran  %q\nwant %q", got, want)
	}
	if a.board != serial {
		t.Errorf("it was checked and is %q", a.board)
	}
}

func TestRestart_DoesNotComeBack(t *testing.T) {
	dir := install(t, fake{Info: "info-ok", InfoAfter: "info-none"})
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	a := host(t, dir, map[string]string{"proc/version": "Linux version 6.6.87.2-microsoft-standard-WSL2"})
	_ = wantFault(t, a.Restart(ctx, serial, nil), evidence.HardwareFault, evidence.ReasonDeviceNotFound, "usbipd attach --wsl")
}

func TestRestart_NotThereAtAll(t *testing.T) {
	a := host(t, install(t, fake{Info: "info-none", Rx: "refuse"}), nil)
	_ = wantFault(t, a.Restart(context.Background(), serial, nil), evidence.HardwareFault, evidence.ReasonDeviceNotFound, "No HackRF was found")
}
