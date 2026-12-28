// Package visual knows which pictures help to understand which kind of signal, in which
// order, and how to read them. The API, the page, agents and docs/VISUALS.md all get it from
// here. It is pure: it draws nothing, and it does not know what was recorded.
package visual

import (
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// Name is a visual. The values are part of the contract.
type Name string

// Visuals.
const (
	Map       Name = "map"
	Spectrum  Name = "spectrum"
	Waterfall Name = "waterfall"
	Level     Name = "level"
	Activity  Name = "activity"
	Messages  Name = "messages"
	Sound     Name = "sound"
	Video     Name = "video"
	Pictures  Name = "pictures"
)

// About describes a visual.
type About struct {
	Name  Name
	Title string
	Shows string // What is in it.
	Read  string // How to read it, for every kind of signal.
	Use   string // What a person can do with it.
	Needs string // Why it does not fit a signal that it does not fit.
}

const levels = "every signal has a level"

// All lists them.
var All = []About{
	{
		Map, "Map", "Where aircraft and ships said they were, each at its last position.",
		"A filled marker is recent and an outline is older. Nobody is moved on or guessed. Who is missing may only not have said where it is.",
		"Move and zoom it, choose a marker to see what it said, and open its record.",
		"only aircraft and ships on their message frequencies say where they are",
	},
	{
		Spectrum, "Spectrum", "How strong each frequency was in one scan.",
		"Frequency goes from left to right, and a higher line is a stronger signal. The level is relative, so compare it with the line around it.",
		"Click a peak to choose it, follow its level over time, and listen where that is allowed.", levels,
	},
	{
		Waterfall, "Waterfall", "Many scans at once, one row each, with the newest at the top.",
		"Bright means strong. A stripe from top to bottom stays on, and a dot was there in one scan only. A labeled band is time when nobody could look.",
		"Click a place to see when it was, how strong, and to open that record.", levels,
	},
	{
		Level, "Level over time", "How strong one frequency was in each scan.",
		"A flat line is a steady signal. A step that stays is a jump. A gap is time when nobody could look, and nothing fills it in.",
		"Choose how far back it goes, and point at it to read the time and the level.", levels,
	},
	{
		Activity, "On and off", "In which scans one frequency stood out from the noise.",
		"Each strip is one scan: on, off, or not observed. A scan looks for a moment, so a short signal between two scans is missed, and off does not prove silence.",
		"Choose how far back it goes, and click a strip to open its record.", levels,
	},
	{
		Messages, "Messages", "Who was heard in a record, from when to when, and what each one said.",
		"Each line is one sender, from the first to the last message. A value that was not received is left out.",
		"Read the values of each sender, and open the record.",
		"the station reads messages only of aircraft, ships, sensors and remotes, each on their own frequencies",
	},
	{
		Sound, "Sound", "A player for a public broadcast: the newest recording, or live while the page listens.",
		"Clear speech or music is a station. Even hiss is probably only static.",
		"Play, pause, move in it and save it. Listen live starts the receiver, and only a click does that.",
		"the station plays only FM radio and NOAA weather radio, which are broadcasts for the public",
	},
	{
		Video, "Television", "A video player for a television channel: the newest recording, or live while the page watches.",
		"A clear picture is a station that arrives well. Blocks or a picture that stands still mean that parts were lost, and that comes suddenly.",
		"Play, pause, move in it, fill the screen and save it. Choose another program of the channel. Watch live starts the receiver, and only a click does that.",
		"the station shows only television channels 2 to 36",
	},
	{
		Pictures, "Pictures", "Pictures that the International Space Station sent: the newest ones, or the one that is coming in, line by line.",
		"It is read from top to bottom. Colored grain means a weak signal, and an empty stripe is what did not arrive. Nothing is filled in.",
		"Look at each one in full size and save it. Look for new ones starts the receiver, and only a click does that.",
		"only the space station sends pictures that the station can receive, on 437.55 and 145.8 MHz",
	},
}

// Of returns what is known about a visual.
func Of(n Name) (About, bool) {
	i := slices.IndexFunc(All, func(a About) bool { return a.Name == n })
	if i < 0 {
		return About{}, false
	}
	return All[i], true
}

// Nature is how a kind of signal normally sends.
type Nature string

// Natures.
const (
	Analog        Nature = "analog"
	Digital       Nature = "digital"
	Mixed         Nature = "mixed" // Some of these are analog and some digital.
	UnknownNature Nature = "unknown"
)

var (
	stays   = []Name{Spectrum, Waterfall, Level, Activity} // Always on: its shape and level matter.
	still   = []Name{Spectrum, Level, Waterfall, Activity} // Always on, in one place: only its level changes.
	comes   = []Name{Activity, Waterfall, Spectrum, Level} // Comes and goes: when matters most.
	hops    = []Name{Waterfall, Activity, Spectrum, Level} // Comes and goes all over a band.
	pulses  = []Name{Activity, Spectrum, Waterfall, Level} // Messages in a place of their own, which a scan rarely meets.
	strange = []Name{Spectrum, Waterfall, Activity, Level}
)

// kinds has the nature of each type, and what shows best how strong it is.
var kinds = map[bands.Type]struct {
	nature Nature
	order  []Name
}{
	bands.FMBroadcast:         {Analog, stays},
	bands.WeatherRadio:        {Analog, stays},
	bands.TVBroadcast:         {Digital, still},
	bands.AircraftVoice:       {Analog, comes},
	bands.AircraftNavigation:  {Mixed, still},
	bands.AircraftPosition:    {Digital, comes},
	bands.ShipPosition:        {Digital, comes},
	bands.MarineVoice:         {Analog, comes},
	bands.Amateur:             {Mixed, comes},
	bands.TwoWayRadio:         {Mixed, comes},
	bands.MobilePhone:         {Digital, still},
	bands.WirelessSensor:      {Digital, comes},
	bands.WiFiBluetooth:       {Digital, hops},
	bands.Satellite:           {Mixed, comes},
	bands.SatelliteNavigation: {Digital, still},
	bands.ShortwaveBroadcast:  {Analog, still},
	bands.TimeSignal:          {Analog, still},
	bands.Radar:               {Analog, comes},
	bands.Unknown:             {UnknownNature, strange},
}

// NatureOf says how a type normally sends. Nobody measured it.
func NatureOf(t bands.Type) Nature { return kinds[t].nature }

// Levels lists the visuals that any frequency of a type has, best first.
func Levels(t bands.Type) []Name { return slices.Clone(kinds[t].order) }

// Fitting lists what fits a frequency, best first: what it says comes before how strong it
// is, a picture comes first, and sound comes right after the first look.
func Fitting(hz int64) []Name {
	out := Levels(bands.At(hz).Type)
	if kind := ReadAt(hz); kind != "" {
		return slices.Concat(OfMessages(kind), WithMessages(kind))
	}
	if _, ok := bands.Channel(hz); ok {
		out = slices.Insert(out, 1, Sound)
	} else if _, ok := bands.PicturesAt(hz); ok {
		out = slices.Insert(out, 0, Pictures)
	} else if _, ok := bands.TelevisionAt(hz); ok {
		out = slices.Insert(out, 0, Video)
	}
	return out
}

// OfMessages lists what shows messages of a kind.
func OfMessages(kind string) []Name {
	if Placed(kind) {
		return []Name{Map, Messages}
	}
	return []Name{Messages}
}

// WithMessages lists what shows how strong such messages were, after what they say.
func WithMessages(kind string) []Name {
	if Placed(kind) {
		return slices.Clone(pulses)
	}
	return slices.Clone(comes)
}

// Placed reports whether senders of a kind of message say where they are.
func Placed(kind string) bool { return kind == bands.ReadAircraft || kind == bands.ReadShips }

// ReadAt returns the kind of message that the station can read at a frequency, or "".
func ReadAt(hz int64) string {
	for _, r := range bands.Readings {
		if r.Near(hz) {
			return r.Kind
		}
	}
	return ""
}

// ReadingOf says how to read a visual for a type of signal.
func ReadingOf(n Name, t bands.Type) string {
	a, _ := Of(n)
	if n != Spectrum && n != Waterfall || t == bands.Unknown {
		return a.Read
	}
	for _, k := range bands.Kinds {
		if k.Type == t {
			return a.Read + " What to look for here: " + strings.ToLower(k.Look[:1]) + k.Look[1:]
		}
	}
	return a.Read
}

// Join writes names for a sentence.
func Join(all []Name) string {
	out := make([]string, len(all))
	for i, n := range all {
		out[i] = string(n)
	}
	return strings.Join(out, ", ")
}
