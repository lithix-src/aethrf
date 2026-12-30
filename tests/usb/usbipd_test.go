// Package usb runs taskfiles/usbipd.sh, which finds the Windows program that hands over the HackRF, with
// stand-ins for that program and for wslpath.
package usb

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func program(t *testing.T, file, script string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("#!/bin/bash\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, path string) (string, error) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "../../taskfiles/usbipd.sh", "attach", "--busid", "1-6")
	cmd.Env = []string{"PATH=" + path}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestFindsUsbipd(t *testing.T) {
	bin, windows := t.TempDir(), filepath.Join(t.TempDir(), "Program Files", "usbipd-win")
	program(t, filepath.Join(bin, "wslpath"), `[ "$2" = 'C:\Program Files\usbipd-win' ] && echo "`+windows+`"`)

	out, err := run(t, bin)
	if err == nil || !strings.Contains(out, "docs/WINDOWS_WSL.md") {
		t.Errorf("without usbipd: %v, %q", err, out)
	}

	// A program that was started from WSL often does not have its folder on the path.
	program(t, filepath.Join(windows, "usbipd.exe"), `echo "folder: $*"`)
	if out, err := run(t, bin); err != nil || out != "folder: attach --busid 1-6\n" {
		t.Errorf("in its folder: %v, %q", err, out)
	}

	program(t, filepath.Join(bin, "usbipd.exe"), `echo "path: $*"`)
	if out, err := run(t, bin); err != nil || out != "path: attach --busid 1-6\n" {
		t.Errorf("on the path: %v, %q", err, out)
	}
}

func TestWithoutWSL(t *testing.T) {
	if out, err := run(t, t.TempDir()); err == nil || !strings.Contains(out, "usbipd was not found") {
		t.Errorf("%v, %q", err, out)
	}
}
