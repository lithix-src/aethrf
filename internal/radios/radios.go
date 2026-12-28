// Package radios knows which kinds of radio there are. It opens none: it only gives names to
// what the operating system lists.
package radios

import (
	"regexp"
	"strings"
)

// Main is the ID of the station's first radio, which is there without being registered.
const Main = "main"

// Kind is how the station uses a radio.
type Kind string

// HackRF is the kind that the station can use today.
const HackRF Kind = "hackrf"

// Kinds lists all of them.
var Kinds = []Kind{HackRF}

// Model is what people call a kind.
func (k Kind) Model() string { return map[Kind]string{HackRF: "HackRF One"}[k] }

var hackrfSerial = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ValidSerial says whether a radio of this kind can have this serial number.
func (k Kind) ValidSerial(s string) bool { return k == HackRF && hackrfSerial.MatchString(s) }

// Found is a radio that is plugged in.
type Found struct {
	Kind   Kind // Empty if the station cannot use such a radio.
	Model  string
	Serial string // Empty if the system does not say.
	USBID  string // Vendor and product, such as 1d50:6089.
	Detail string // Why this one cannot be used. Empty if it can.
}

const notYet = "The station cannot use this kind of radio yet."

// sdrplay is the vendor of many models, which all need the same closed driver.
const sdrplay = "1df7:"

// Identify names the radio with these USB numbers. It is false for everything else.
func Identify(usbID, serial string) (Found, bool) {
	f := Found{USBID: usbID, Serial: serial}
	switch {
	case usbID == "1d50:6089":
		f.Kind, f.Model, f.Serial = HackRF, HackRF.Model(), strings.ToLower(serial)
		if !f.Kind.ValidSerial(f.Serial) {
			f.Serial, f.Detail = "", "It does not say its serial number, so the station could not tell it from another one."
		}
	case usbID == "0bda:2832", usbID == "0bda:2838":
		f.Model, f.Detail = "RTL-SDR", notYet
	case usbID == "1d50:60a1":
		f.Model, f.Detail = "Airspy", notYet
	case usbID == "03eb:800c":
		f.Model, f.Detail = "Airspy HF+", notYet
	case strings.HasPrefix(usbID, sdrplay):
		f.Model, f.Detail = "SDRplay", "The station cannot use this radio. It needs a closed driver of its maker, which is not part of the station."
	default:
		return Found{}, false
	}
	return f, true
}
