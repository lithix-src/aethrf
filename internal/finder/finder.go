// Package finder knows what a HackRF can look for: known kinds of signals from 1 MHz to
// 6 GHz, how to scan for each, and what to expect. The API, the web page and
// docs/SIGNALS.md all come from it. It is pure, and it never says what was received.
package finder

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	kHz = 1_000
	mhz = 1_000_000
)

const (
	// All stands for every built-in recipe in the list of a client's profiles.
	All = "finder"
	// Check is the recipe that looks at everything a HackRF can receive.
	Check  = "reception-check"
	prefix = "find-"
)

// Ease is how likely someone receives a signal with a HackRF and a simple antenna.
type Ease string

// Eases.
const (
	Easy     Ease = "easy"
	Possible Ease = "possible"
	Hard     Ease = "hard"
)

// Group is a heading for entries.
type Group struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Own is the group of the recipes that belong to the station's owner.
const Own = "own"

// Groups lists the headings in the order in which people look for them.
var Groups = []Group{
	{"broadcast", "Radio and television"}, {"weather", "Weather"}, {"aircraft", "Aircraft"}, {"sea", "Ships and boats"},
	{"home", "Around the house"}, {"phones", "Phones and internet"}, {"space", "Satellites and space"},
	{"voice", "Two-way radio"}, {"amateur", "Amateur radio"}, {"far", "Long distance, below 30 MHz"}, {Own, "Your own"},
}

// Entry is one thing to look for.
type Entry struct {
	ID    string
	Title string
	Group string
	// Type is empty if the band table has no type for it.
	Type         bands.Type
	FromHz, ToHz int64
	BinWidthHz   int64
	Sweeps       int
	Ease         Ease
	About        string // What it is.
	Look         string // How it looks in a spectrum.
	When         string // When it is on the air.
	Needs        string // What it takes to receive it.
	Words        string // More that people may search for.
}

// Recipe returns the scan for an entry.
func (e Entry) Recipe() profile.Profile {
	return sweep(prefix+e.ID, e.Title, e.FromHz/mhz, (e.ToHz+mhz-1)/mhz, e.BinWidthHz, e.Sweeps)
}

// decoders are the recipes that read messages or pictures, by the entry that they belong to. In none is
// the amplifier on.
var decoders = map[string]profile.Profile{
	"aircraft-positions": {
		ID: prefix + "aircraft-messages", Title: "Aircraft messages, 1090 MHz", Class: profile.AviationADSB, MaxDuration: 2 * time.Minute,
		// Far aircraft are weak, and nothing else is strong here.
		ADSB: &profile.Decode{Seconds: 30, Gains: profile.Gains{LNAGainDB: 40, VGAGainDB: 20}},
	},
	"remotes-315": devices("315", "315", 315*mhz), "alarms-319": devices("319", "319.5", 319_500*kHz), "alarms-345": devices("345", "345", 345*mhz),
	"garage-390": devices("390", "390", 390*mhz), "sensors-433": devices("433", "433.92", 433_920*kHz), "meters": devices("915", "915", 915*mhz),
	"space-pictures-437": pictures("437", "437.55", 437_550*kHz), "space-pictures-145": pictures("145", "145.8", 145_800*kHz),
	"ship-positions": {
		ID: prefix + "ship-messages", Title: "Ship messages (AIS)", Class: profile.MaritimeAIS, MaxDuration: 4 * time.Minute,
		// Weather radio and pagers close by can be strong, so this leaves some room.
		AIS: &profile.Decode{Seconds: 120, Gains: profile.Gains{LNAGainDB: 32, VGAGainDB: 30}},
	},
}

// DeviceRecipe returns the recipe that reads sensors and remotes around a frequency.
func DeviceRecipe(hz int64) (profile.Profile, bool) {
	for _, p := range decoders {
		if p.ISM != nil && p.ISM.FrequencyHz == hz {
			return p, true
		}
	}
	return profile.Profile{}, false
}

// devices reads sensors and remotes. They are close by and strong, so the gains are lower.
func devices(name, title string, hz int64) profile.Profile {
	return profile.Profile{
		ID: prefix + "devices-" + name, Title: "Sensors and remotes, " + title + " MHz", Class: profile.ISMSensors, MaxDuration: 4 * time.Minute,
		ISM: &profile.Decode{FrequencyHz: hz, Seconds: 120, Gains: profile.Gains{LNAGainDB: 24, VGAGainDB: 24}},
	}
}

// pictures looks for those of the space station during a whole pass. It is weak and far away.
func pictures(name, title string, hz int64) profile.Profile {
	return profile.Profile{
		ID: prefix + "pictures-" + name, Title: "Pictures of the space station, " + title + " MHz", Class: profile.ISSPictures, MaxDuration: 11 * time.Minute,
		SSTV: &profile.Decode{FrequencyHz: hz, Seconds: 600, Gains: profile.Gains{LNAGainDB: 40, VGAGainDB: 24}},
	}
}

// PictureRecipe returns the recipe that looks for pictures on a frequency.
func PictureRecipe(hz int64) (profile.Profile, bool) {
	for _, p := range decoders {
		if p.SSTV != nil && p.SSTV.FrequencyHz == hz {
			return p, true
		}
	}
	return profile.Profile{}, false
}

// Decoder returns the recipe that reads the messages or pictures of an entry, if there is one. The
// station still needs a receiver that can run it.
func (e Entry) Decoder() (profile.Profile, bool) {
	p, ok := decoders[e.ID]
	return p, ok
}

func sweep(id, title string, startMHz, stopMHz, binHz int64, sweeps int) profile.Profile {
	return profile.Profile{
		ID: id, Title: title, Class: profile.SpectrumSweep, MaxDuration: 2 * time.Minute,
		Sweep: &profile.Sweep{
			StartHz: startMHz * mhz, StopHz: stopMHz * mhz, BinWidthHz: binHz, Sweeps: sweeps,
			Gains: profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB},
		},
	}
}

var recipes = func() []profile.Profile {
	out := []profile.Profile{
		sweep(Check, "Reception check", 1, 6000, 100*kHz, 20),
		sweep(profile.LookCloser, "Closer look", 1, 6000, 10*kHz, 1), // Each job replaces the range and what depends on it.
	}
	for _, e := range Entries {
		out = append(out, e.Recipe())
		if p, ok := e.Decoder(); ok {
			out = append(out, p)
		}
	}
	return append(out, Around...)
}()

// Around are short readings for the question who is near, one after the other. They miss more
// than the long ones: a ship at anchor speaks every 3 minutes, and some sensors rarely.
var Around = []profile.Profile{
	shorter("aircraft-positions", "aircraft-short", "Aircraft messages, short", 20),
	shorter("ship-positions", "ship-short", "Ship messages (AIS), short", 60),
	shorter("sensors-433", "devices-433-short", "Sensors and remotes, 433.92 MHz, short", 45),
}

func shorter(entry, name, title string, seconds int) profile.Profile {
	p := decoders[entry]
	p.ID, p.Title = prefix+name, title
	for _, d := range []**profile.Decode{&p.ADSB, &p.AIS, &p.ISM} {
		if *d != nil {
			one := **d
			one.Seconds = seconds
			*d = &one
		}
	}
	return p
}

// Recipes returns every built-in recipe.
func Recipes() []profile.Profile { return slices.Clone(recipes) }

// Recipe returns a built-in recipe by its ID.
func Recipe(id string) (profile.Profile, bool) {
	i := slices.IndexFunc(recipes, func(p profile.Profile) bool { return p.ID == id })
	if i < 0 {
		return profile.Profile{}, false
	}
	return recipes[i], true
}

// Reserved reports whether a recipe ID belongs to the finder.
func Reserved(id string) bool {
	return id == All || id == Check || id == profile.LookCloser || strings.HasPrefix(id, prefix)
}

// View is what suits the output of an entry.
func (e Entry) View() string {
	if p, _ := e.Decoder(); p.SSTV != nil {
		return "pictures"
	}
	switch output(e.Type) {
	case bands.Audio:
		return "player"
	case bands.Messages, bands.DecoderPlanned:
		return "messages"
	}
	return "spectrum"
}

// Output says what the station can show. reads is true if it has a decoder for the entry.
func (e Entry) Output(reads bool) string {
	if reads {
		decoder, _ := e.Decoder()
		if decoder.SSTV != nil {
			return "The station can receive the pictures, once or live, and keeps them. They appear line by line. What is spoken there stays closed."
		}
		about, _ := bands.ReadingOf(decoder.Reads())
		if about.Kind == bands.ReadDevices {
			return "The station can read the messages, once or live: which sensors and remotes are near, and what the sensors measure. The code of a remote is never shown, unless an owner registered the remote as their own."
		}
		return "The station can read the messages, once or live: which " + about.Many + " are near, and what they say about themselves. A message that was damaged on the way is not repaired or guessed."
	}
	switch output(e.Type) {
	case bands.Audio:
		return "The station can play it, live and recorded."
	case bands.Messages, bands.DecoderPlanned:
		return "Its messages cannot be read, because this station has no decoder for them. You see the spectrum: when something was sent, and how strongly."
	}
	return "You see the spectrum: when it is there, and how strongly. The station does not decode or play it."
}

func output(t bands.Type) bands.Output {
	for _, k := range bands.Kinds {
		if k.Type == t {
			return k.Output
		}
	}
	return bands.LevelsOnly
}

// Bursts reports whether one scan often misses what is there.
func (e Entry) Bursts() bool {
	b := bands.At(e.FromHz + (e.ToHz-e.FromHz)/2)
	return b.Pattern == bands.Bursts || b.Pattern == bands.Passes
}

var frequency = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)\s*(hz|khz|mhz|ghz)?$`)

// Frequency reads "1090", "162.55 MHz" or "2.4ghz". Without a unit it is MHz.
func Frequency(q string) (hz int64, ok bool) {
	m := frequency.FindStringSubmatch(strings.ToLower(strings.TrimSpace(q)))
	if m == nil {
		return 0, false
	}
	n, err := strconv.ParseFloat(m[1], 64)
	unit := map[string]float64{"hz": 1, "khz": 1e3, "": 1e6, "mhz": 1e6, "ghz": 1e9}[m[2]]
	if err != nil || n*unit > 1e12 {
		return 0, false
	}
	return int64(math.Round(n * unit)), true
}

// Matches reports whether an entry fits what someone typed: a frequency in its range, or
// words that all occur in what is said about it.
func (e Entry) Matches(q string) bool {
	if hz, ok := Frequency(q); ok {
		return hz >= e.FromHz && hz < e.ToHz
	}
	text := strings.ToLower(strings.Join([]string{e.ID, e.Title, e.groupTitle(), e.Type.Title(), e.Words}, " "))
	for _, word := range strings.Fields(strings.ToLower(q)) {
		if !strings.Contains(text, word) && !strings.Contains(text, strings.TrimSuffix(word, "s")) {
			return false
		}
	}
	return true
}

func (e Entry) groupTitle() string {
	for _, g := range Groups {
		if g.ID == e.Group {
			return g.Title
		}
	}
	return ""
}

// Mine turns a recipe of the station's owner into an entry, or returns false if it
// measures no spectrum.
func Mine(p profile.Profile) (Entry, bool) {
	if p.Sweep == nil {
		return Entry{}, false
	}
	e := Entry{
		ID: p.ID, Title: p.Title, Group: Own, FromHz: p.Sweep.StartHz, ToHz: p.Sweep.StopHz, Ease: Possible,
		About: "A recipe of this station.", Look: "As its range suggests.",
		When: "The station has no note about it.", Needs: "The station has no note about it.",
	}
	if e.Title == "" {
		e.Title = p.ID
	}
	var most int64
	for _, b := range bands.Within(e.FromHz, e.ToHz) {
		share := min(e.ToHz, b.ToHz) - max(e.FromHz, b.FromHz)
		if share <= most {
			continue
		}
		most, e.Type, e.Look = share, b.Type, lookOf(b.Type)
		e.About = "A recipe of this station. Its range is mostly used for: " + b.Title + ". " + b.About
	}
	return e, true
}

func lookOf(t bands.Type) string {
	for _, k := range bands.Kinds {
		if k.Type == t {
			return k.Look
		}
	}
	return ""
}
