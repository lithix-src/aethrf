package receiver

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"

	"github.com/lithix-src/aetherrf/internal/radios"
)

// Host is the computer that radios are plugged into.
type Host interface {
	// Connected lists the known radios. It asks the operating system and opens none.
	Connected() ([]radios.Found, error)
	// Open returns a receiver for one more radio. It does not touch the hardware, and each
	// request still says which serial may be used.
	Open(kind radios.Kind, serial string) Receiver
}

// OnUSB lists the known radios among the USB devices of the system, whoever may open them.
// Root is where /sys is, and empty means /.
func OnUSB(root string) ([]radios.Found, error) {
	places, err := filepath.Glob(filepath.Join(cmp.Or(root, "/"), "sys/bus/usb/devices/*/idVendor"))
	if err != nil {
		return nil, err
	}
	out := []radios.Found{}
	for _, vendor := range places {
		at := filepath.Dir(vendor)
		value := func(name string) string {
			raw, err := os.ReadFile(filepath.Join(at, name))
			if err != nil {
				return "" // It was unplugged just now, or has no such value.
			}
			return strings.TrimSpace(string(raw))
		}
		if f, ok := radios.Identify(value("idVendor")+":"+value("idProduct"), value("serial")); ok {
			out = append(out, f)
		}
	}
	return out, nil
}
