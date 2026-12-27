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
)

// Readings lists what can be read.
var Readings = []Reading{
	{ReadAircraft, "Aircraft messages", "aircraft", "No aircraft was heard", []int64{AircraftMessagesHz}, 1_500_000},
	{ReadShips, "Ship messages", "ships and other stations", "No ship was heard", []int64{ShipMessagesLowHz, ShipMessagesHighHz}, 25_000},
}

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
