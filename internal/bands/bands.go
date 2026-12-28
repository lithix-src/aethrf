// Package bands says what radio frequencies are normally used for, and which of them may be
// turned into sound. It is the only place that knows: the API, the web page and
// docs/BANDS.md all come from it. It is pure, and it never says what a signal is, only what
// is likely.
package bands

import "slices"

// Type is a kind of signal, as people would name it.
type Type string

// Signal types. The values are part of the contract.
const (
	FMBroadcast         Type = "fm_broadcast"
	WeatherRadio        Type = "weather_radio"
	TVBroadcast         Type = "tv_broadcast"
	AircraftVoice       Type = "aircraft_voice"
	AircraftNavigation  Type = "aircraft_navigation"
	AircraftPosition    Type = "aircraft_position"
	ShipPosition        Type = "ship_position"
	MarineVoice         Type = "marine_voice"
	Amateur             Type = "amateur"
	TwoWayRadio         Type = "two_way_radio"
	MobilePhone         Type = "mobile_phone"
	WirelessSensor      Type = "wireless_sensor"
	WiFiBluetooth       Type = "wifi_bluetooth"
	Satellite           Type = "satellite"
	SatelliteNavigation Type = "satellite_navigation"
	ShortwaveBroadcast  Type = "shortwave_broadcast"
	TimeSignal          Type = "time_signal"
	Radar               Type = "radar"
	Unknown             Type = "unknown"
)

// Output is what this version of the station can show of a type.
type Output string

// Outputs.
const (
	Audio          Output = "audio"
	Video          Output = "video"
	LevelsOnly     Output = "levels_only"
	Messages       Output = "messages" // What they say, on the frequencies that have a decoder.
	DecoderPlanned Output = "decoder_planned"
)

// AircraftMessagesHz is where aircraft broadcast what the station can read.
const AircraftMessagesHz = 1_090_000_000

// The two channels on which ships broadcast what the station can read.
const (
	ShipMessagesLowHz  = 161_975_000
	ShipMessagesHighHz = 162_025_000
)

// Kind describes a type.
type Kind struct {
	Type   Type   `json:"type"`
	Title  string `json:"title"`
	Output Output `json:"output"`
	Guide
}

// Pattern is how the signals of a band normally behave.
type Pattern string

// Patterns.
const (
	Steady Pattern = "steady" // On the air all the time.
	Bursts Pattern = "bursts" // Short, with silence in between.
	Passes Pattern = "passes" // There for minutes, a few times a day.
	Varies Pattern = "varies" // No rule.
)

// Kinds lists every type.
var Kinds = []Kind{
	{FMBroadcast, "FM radio station", Audio, guides[FMBroadcast]},
	{WeatherRadio, "Weather radio", Audio, guides[WeatherRadio]},
	{TVBroadcast, "Television", Video, guides[TVBroadcast]},
	{AircraftVoice, "Aircraft voice", LevelsOnly, guides[AircraftVoice]},
	{AircraftNavigation, "Aircraft navigation beacon", LevelsOnly, guides[AircraftNavigation]},
	{AircraftPosition, "Aircraft position", Messages, guides[AircraftPosition]},
	{ShipPosition, "Ship position", Messages, guides[ShipPosition]},
	{MarineVoice, "Marine voice", LevelsOnly, guides[MarineVoice]},
	{Amateur, "Amateur radio", LevelsOnly, guides[Amateur]},
	{TwoWayRadio, "Two-way radio", LevelsOnly, guides[TwoWayRadio]},
	{MobilePhone, "Mobile phone network", LevelsOnly, guides[MobilePhone]},
	{WirelessSensor, "Wireless sensor or remote", Messages, guides[WirelessSensor]},
	{WiFiBluetooth, "Wi-Fi or Bluetooth", LevelsOnly, guides[WiFiBluetooth]},
	{Satellite, "Satellite", LevelsOnly, guides[Satellite]},
	{SatelliteNavigation, "Satellite navigation", LevelsOnly, guides[SatelliteNavigation]},
	{ShortwaveBroadcast, "AM or shortwave radio station", LevelsOnly, guides[ShortwaveBroadcast]},
	{TimeSignal, "Time signal", LevelsOnly, guides[TimeSignal]},
	{Radar, "Radar", LevelsOnly, guides[Radar]},
	{Unknown, "Unknown signal", LevelsOnly, guides[Unknown]},
}

// Title names a type in plain words.
func (t Type) Title() string {
	for _, k := range Kinds {
		if k.Type == t {
			return k.Title
		}
	}
	return string(t)
}

// Valid reports whether t is in the contract.
func (t Type) Valid() bool {
	return slices.ContainsFunc(Kinds, func(k Kind) bool { return k.Type == t })
}

// Band is a range of frequencies with one main use.
type Band struct {
	FromHz int64  `json:"from_hz"`
	ToHz   int64  `json:"to_hz"` // Not included.
	Type   Type   `json:"type"`
	Title  string `json:"title"`
	About  string `json:"about"`
	// Pattern says whether a signal that is missing from a scan means anything.
	Pattern Pattern `json:"pattern"`
	// ApartHz is how close two separate signals normally are.
	ApartHz int64 `json:"-"`
}

// At returns the band that holds a frequency. Outside of every band the type is Unknown.
func At(hz int64) Band {
	i, _ := slices.BinarySearchFunc(Plan, hz, func(b Band, hz int64) int {
		if b.ToHz <= hz {
			return -1
		}
		return 1
	})
	if i < len(Plan) && Plan[i].FromHz <= hz {
		return Plan[i]
	}
	return Band{FromHz: hz, ToHz: hz + 1, Type: Unknown, Title: Unknown.Title(), About: "The band table has no entry for this frequency.", Pattern: Varies, ApartHz: 300 * kHz}
}

// Ranges returns the bands of a type.
func Ranges(t Type) []Band {
	return slices.DeleteFunc(slices.Clone(Plan), func(b Band) bool { return b.Type != t })
}

// PlayableEnds are the lowest and the highest frequency that can be played in a band.
func (b Band) PlayableEnds() (from, to int64) {
	const step = 25 * kHz // Every channel is on a multiple of it.
	from, to = (b.FromHz+step-1)/step*step, b.ToHz/step*step
	for from < b.ToHz && !Playable(from) {
		from += step
	}
	for to > from && !Playable(to) {
		to -= step
	}
	return from, to
}

// Within returns the bands that a range touches, in order.
func Within(startHz, stopHz int64) []Band {
	return slices.DeleteFunc(slices.Clone(Plan), func(b Band) bool { return b.ToHz <= startHz || b.FromHz >= stopHz })
}

// Mostly names the band that a range is mostly in.
func Mostly(startHz, stopHz int64) string {
	if stopHz-startHz > 1_000*mhz {
		return "many bands at once"
	}
	if band := Plain(startHz, stopHz); band != "" {
		return "the band “" + band + "”"
	}
	return "a range that the band table does not know"
}

// Plain is the name alone, or nothing for a very wide or an unknown range.
func Plain(startHz, stopHz int64) string {
	if stopHz-startHz > 1_000_000_000 {
		return ""
	}
	best, most := "", int64(0)
	for _, b := range Within(startHz, stopHz) {
		if n := min(stopHz, b.ToHz) - max(startHz, b.FromHz); n > most {
			best, most = b.Title, n
		}
	}
	return best
}

// Playable reports whether a frequency carries a public broadcast that the station may turn
// into sound: an FM broadcast channel or one of the seven NOAA weather channels. Everything
// else may be private, and the receiver refuses it.
func Playable(hz int64) bool {
	switch At(hz).Type {
	case FMBroadcast:
		return hz%(100*kHz) == 0
	case WeatherRadio:
		return hz >= 162_400*kHz && hz <= 162_550*kHz && hz%(25*kHz) == 0
	}
	return false
}

// Channel returns the playable frequency that a measured peak most likely belongs to.
func Channel(hz int64) (int64, bool) {
	nearest := func(step int64) int64 { return (hz + step/2) / step * step }
	off := func(channel int64) int64 { return max(hz-channel, channel-hz) }
	channel := int64(0)
	switch At(hz).Type {
	case FMBroadcast:
		// Stations in the Americas use odd tenths of a MHz only. A peak in a spectrum is not
		// exact, so another one is believed only if it is very close.
		channel = nearest(100 * kHz)
		if channel/(100*kHz)%2 == 0 && off(channel) > 20*kHz {
			channel += 100 * kHz
			if hz < channel-100*kHz {
				channel -= 200 * kHz
			}
		}
	case WeatherRadio:
		channel = nearest(25 * kHz)
	}
	return channel, Playable(channel)
}
