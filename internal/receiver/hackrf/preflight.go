package hackrf

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

const (
	checkTimeout = 10 * time.Second
	// The first USB API that can sweep, 1.04, came with this firmware.
	sweepAPI      = 0x0104
	sweepFirmware = "2021.03.1"
	usbVendor     = "1d50"
	usbProduct    = "6089"
	dfuVendor     = "1fc9"
	dfuProduct    = "000c"
)

// board is one HackRF as hackrf_info describes it.
type board struct {
	serial   string // Empty if the device could not be opened at all.
	firmware string // Empty if it could be opened but not used.
	api      int
}

var (
	serialLine   = regexp.MustCompile(`(?m)^Serial number: ([0-9a-f]{32})$`)
	firmwareLine = regexp.MustCompile(`(?m)^Firmware Version: (.*) \(API:([0-9a-f]+)\.([0-9a-f]{2})\)$`)
)

func parseInfo(text string) []board {
	var out []board
	for _, part := range strings.Split(text, "Found HackRF\n")[1:] {
		var b board
		if m := serialLine.FindStringSubmatch(part); m != nil {
			b.serial = m[1]
		}
		if m := firmwareLine.FindStringSubmatch(part); m != nil {
			b.firmware = m[1]
			if v, err := strconv.ParseInt(m[2]+m[3], 16, 32); err == nil {
				b.api = int(v)
			}
		}
		out = append(out, b)
	}
	return out
}

func hardware(reason, detail string) *evidence.Fault {
	return &evidence.Fault{Kind: evidence.HardwareFault, Reason: reason, Detail: detail}
}

func unavailable(reason, detail string) *evidence.Fault {
	return &evidence.Fault{Kind: evidence.ReceiverUnavailable, Reason: reason, Detail: detail}
}

// preflight returns the serial of the board to use, or a fault that says what to do.
func (a *Adapter) preflight(ctx context.Context, expected string, others []string) (string, error) {
	path, err := a.tool("hackrf_info")
	if err != nil {
		return "", err
	}
	leave, err := a.gate.enter(ctx)
	if err != nil {
		return "", err
	}
	defer leave()
	check, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	var text strings.Builder
	out, err := run(check, program{path: path}, func(r io.Reader) error {
		_, err := io.Copy(&text, io.LimitReader(r, 64<<10))
		return err
	})
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if check.Err() != nil {
		return "", hardware(evidence.ReasonTimeout, "hackrf_info did not finish. Unplug the HackRF and plug it in again.")
	}
	boards := parseInfo(text.String())
	if len(boards) == 0 {
		if err != nil && !strings.Contains(text.String(), "No HackRF boards found") {
			return "", hardware(evidence.ReasonToolFailure, "hackrf_info failed: "+err.Error())
		}
		return "", a.notFound()
	}
	boards = slices.DeleteFunc(boards, func(b board) bool { return b.serial != expected && slices.Contains(others, b.serial) })
	if len(boards) == 0 {
		f := hardware(evidence.ReasonDeviceNotFound, fmt.Sprintf(
			"HackRF %s was not found, only others that the station uses too. Check its cable, which must carry data, and its power.", expected))
		if a.inWSL() {
			f.Detail += " On Windows, `usbipd list` must show it as Attached. With several HackRFs, attach each by its own BUSID: `usbipd attach --wsl --busid BUSID --auto-attach`."
		}
		return "", f
	}
	b, fault := choose(boards, expected)
	if fault != nil {
		return "", fault
	}
	if fault := usable(b, out); fault != nil {
		return "", fault
	}
	return b.serial, nil
}

// choose picks the expected board, or the only one if none is expected yet.
func choose(boards []board, expected string) (board, *evidence.Fault) {
	var serials []string
	denied := false
	for _, b := range boards {
		if b.serial == "" {
			denied = true
			continue
		}
		if b.serial == expected {
			return b, nil
		}
		serials = append(serials, b.serial)
	}
	switch {
	case denied:
		return board{}, unavailable(evidence.ReasonAccessDenied,
			"The HackRF is connected, but the station may not open it. Install its udev rule (Ubuntu's package hackrf has it), add the station's user to the group plugdev, and plug the board in again.")
	case expected != "":
		f := hardware(evidence.ReasonIdentityMismatch, fmt.Sprintf(
			"This station uses HackRF %s, but found %s. Connect the original, or accept this one as an owner.", expected, strings.Join(serials, " and ")))
		if len(serials) == 1 {
			f.Found = serials[0]
		}
		return board{}, f
	case len(boards) > 1:
		return board{}, unavailable(evidence.ReasonDeviceAmbiguous, fmt.Sprintf(
			"There are several HackRFs: %s. Connect only one, or name the one to use as an owner.", strings.Join(serials, " and ")))
	}
	return boards[0], nil
}

func usable(b board, out output) *evidence.Fault {
	switch {
	case b.firmware == "" && strings.Contains(out.stderr, "hackrf_open() failed"):
		return unavailable(evidence.ReasonDeviceBusy, "The HackRF is in use by another program. Close that program.")
	case b.firmware == "":
		return hardware(evidence.ReasonToolFailure, "The HackRF does not say which firmware it has"+out.because()+". Unplug it and plug it in again.")
	case b.api < sweepAPI:
		return unavailable(evidence.ReasonFirmwareTooOld, fmt.Sprintf(
			"The HackRF has firmware %s with USB API %x.%02x. Sweeping needs 1.04, which came with firmware %s. docs/WINDOWS_WSL.md explains the update.",
			b.firmware, b.api>>8, b.api&0xff, sweepFirmware))
	}
	return nil
}

func (a *Adapter) notFound() *evidence.Fault {
	if a.onUSB(dfuVendor, dfuProduct) {
		return hardware(evidence.ReasonDeviceNotFound, "A board in DFU recovery mode is connected. Press its reset button to start it normally.")
	}
	if a.onUSB(usbVendor, usbProduct) {
		return unavailable(evidence.ReasonAccessDenied, "The system sees the HackRF, but the station does not. In a container, /dev/bus/usb has to be passed in.")
	}
	detail := "No HackRF was found. Check its cable, which must carry data, and its power. If it has a PortaPack, choose HackRF mode on it."
	if a.inWSL() {
		detail += " On Windows, `usbipd list` must show 1d50:6089 as Attached. If it does not, run `usbipd attach --wsl --hardware-id 1d50:6089 --auto-attach`."
	}
	return hardware(evidence.ReasonDeviceNotFound, detail)
}

func (a *Adapter) inWSL() bool {
	raw, err := os.ReadFile(filepath.Join(a.opts.Root, "proc/version"))
	return err == nil && strings.Contains(strings.ToLower(string(raw)), "microsoft")
}

// onUSB says whether the kernel knows such a device, whoever may open it.
func (a *Adapter) onUSB(vendor, product string) bool {
	found, err := filepath.Glob(filepath.Join(a.opts.Root, "sys/bus/usb/devices/*/idVendor"))
	if err != nil {
		return false
	}
	is := func(path, want string) bool {
		raw, err := os.ReadFile(path)
		return err == nil && strings.TrimSpace(string(raw)) == want
	}
	for _, v := range found {
		if is(v, vendor) && is(filepath.Join(filepath.Dir(v), "idProduct"), product) {
			return true
		}
	}
	return false
}
