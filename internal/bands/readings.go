package bands

import "slices"

// Reading describes messages that the station can read.
type Reading struct {
	Kind  string  // As the API names it: in holds, in the path, and in a live message.
	Title string  // Of a record of them.
	Many  string  // What sends them, for “3 ships”.
	None  string  // What to say if nobody was heard.
	Hz    []int64 // Where they are sent.
	Width int64   // How far from there one can show in a spectrum.
}

// Kinds of message.
const (
	ReadAircraft = "aircraft"
	ReadShips    = "ships"
	ReadDevices  = "devices"
)

// Readings lists what can be read.
var Readings = []Reading{
	{ReadAircraft, "Aircraft messages", "aircraft", "No aircraft was heard", []int64{AircraftMessagesHz}, 1_500_000},
	{ReadShips, "Ship messages", "ships and other stations", "No ship was heard", []int64{ShipMessagesLowHz, ShipMessagesHighHz}, 25_000},
	{ReadDevices, "Messages of sensors and remotes", "sensors and remotes", "No sensor or remote was heard", DevicesHz, DevicesWidthHz},
}

// DevicesHz are the frequencies around which the station can read wireless sensors and
// remotes, and DevicesWidthHz is how far from there.
var DevicesHz = []int64{315 * mhz, 319_500 * kHz, 345 * mhz, 390 * mhz, 433_920 * kHz, 915 * mhz}

// DevicesWidthHz is what is received at least on either side of one of DevicesHz.
const DevicesWidthHz = 90 * kHz

// ReadingsClockHz is the sample rate at which messages are read. A receiver hears the
// multiples of its own clock as thin lines that stay on, and OwnLineHz is how far from there
// one can be found: about one bin of the spectrum.
const (
	ReadingsClockHz = 8 * mhz
	OwnLineHz       = 8 * kHz
)

// ReadingOf returns the messages of a kind.
func ReadingOf(kind string) (Reading, bool) {
	i := slices.IndexFunc(Readings, func(r Reading) bool { return r.Kind == kind })
	if i < 0 {
		return Reading{}, false
	}
	return Readings[i], true
}

// Near reports whether a signal can be one of these messages.
func (r Reading) Near(hz int64) bool {
	return slices.ContainsFunc(r.Hz, func(at int64) bool { return hz > at-r.Width && hz < at+r.Width })
}

// OwnLine reports whether a line beside a reading of messages is probably made by the
// receiver itself: at a multiple of its sample rate.
func OwnLine(hz int64) bool { return (hz+OwnLineHz)%ReadingsClockHz <= 2*OwnLineHz }
