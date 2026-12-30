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

// The kinds that the station can use today.
const (
	HackRF Kind = "hackrf"
	RTLSDR Kind = "rtlsdr"
	RTLTCP Kind = "rtl_tcp" // An RTL-SDR on another computer.
)

// Kinds lists all of them.
var Kinds = []Kind{HackRF, RTLSDR, RTLTCP}

// Model is what people call a kind.
func (k Kind) Model() string {
	return map[Kind]string{HackRF: "HackRF One", RTLSDR: "RTL-SDR", RTLTCP: "RTL-SDR on another computer"}[k]
}

// Tuner says that a kind has the one gain and the bandwidth of an RTL-SDR.
func (k Kind) Tuner() bool { return k == RTLSDR || k == RTLTCP }

// Remote says that a kind is reached over the network. Its radios have an address where others have
// a serial, and nobody can check which radio it is.
func (k Kind) Remote() bool { return k == RTLTCP }

// Range is what a kind receives at all. For an RTL-SDR it is that of the usual tuner, R820T or R828D.
func (k Kind) Range() (low, high int64) {
	if k.Tuner() {
		return 24_000_000, 1_766_000_000
	}
	return 1_000_000, 6_000_000_000
}

// Receives says whether all of a span is in its range.
func (k Kind) Receives(low, high int64) bool {
	from, to := k.Range()
	return high == 0 || low >= from && high <= to
}

var serials = map[Kind]*regexp.Regexp{
	HackRF: regexp.MustCompile(`^[0-9a-f]{32}$`),
	RTLSDR: regexp.MustCompile(`^[!-~]{1,32}$`), // Anyone can write a new one into the radio.
}

// ValidSerial says whether a radio of this kind can have this serial number.
func (k Kind) ValidSerial(s string) bool { return serials[k] != nil && serials[k].MatchString(s) }

// Found is a radio that is plugged in.
type Found struct {
	Kind   Kind // Empty if the station cannot use such a radio.
	Model  string
	Serial string // Empty if the system does not say.
	USBID  string // Vendor and product, such as 1d50:6089.
	Detail string // Why this one cannot be used. Empty if it can.
}

const newSerial = "Give it one of its own with rtl_eeprom -s, from the package rtl-sdr, while no other one is connected."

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
		f.Kind, f.Model = RTLSDR, RTLSDR.Model()
		if !f.Kind.ValidSerial(serial) {
			f.Serial, f.Detail = "", "It has no usable serial number, so the station could not tell it from another one. "+newSerial
		}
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

// Doubtful says of each radio that shares its serial with another one that it cannot be used.
func Doubtful(found []Found) []Found {
	out := append([]Found{}, found...)
	for i, a := range out {
		for k, b := range found {
			if i != k && a.Kind != "" && a.Kind == b.Kind && a.Serial != "" && a.Serial == b.Serial {
				out[i].Detail = "Another radio has the same serial number, so the station could not tell them apart. " + newSerial
			}
		}
	}
	return out
}
