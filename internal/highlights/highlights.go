// Package highlights says what is worth a person's look in a record, with fixed rules. Every
// highlight has a reason, the place where its data is, and what does not follow from it. It is
// pure, and it never names a cause that nobody recorded.
package highlights

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/changes"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
)

// Weight says how much something deserves a look. The values are part of the contract.
type Weight string

// Weights, in the order in which highlights are shown.
const (
	Look    Weight = "look"    // Unusual, or a problem.
	Notable Weight = "notable" // Worth knowing.
	Context Weight = "context" // Helps to understand the rest.
)

// Basis is how something is known. The values are part of the contract.
type Basis string

// Bases.
const (
	Measured   Basis = "measured"
	Compared   Basis = "compared"
	Received   Basis = "received"
	Decoded    Basis = "decoded"
	SenderSaid Basis = "sender_said"
	BandPlan   Basis = "band_plan"
	Recorded   Basis = "recorded"
)

// Things to do next, as for changes.
const (
	listen    = "listen"
	watchLive = "watch_live"
	scanAgain = "scan_again"
	history   = "view_history"
	antenna   = "check_antenna"
)

// Source is a place in an answer of the API.
type Source struct {
	Path    string `json:"path"`
	Pointer string `json:"pointer"` // RFC 6901.
}

// Sender is one entry in the list of who was read.
type Sender struct {
	Kind  string `json:"kind"`
	Index int    `json:"index"`
}

// Highlight is one fact about one record, in the form of the contract's schema.
type Highlight struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"`
	Weight      Weight   `json:"weight"`
	Title       string   `json:"title"`
	Plain       string   `json:"plain"`
	Technical   string   `json:"technical"`
	Basis       Basis    `json:"basis"`
	Sources     []Source `json:"sources"`
	CannotTell  string   `json:"cannot_tell"`
	FrequencyHz int64    `json:"frequency_hz,omitempty"`
	Sender      *Sender  `json:"sender,omitempty"`
	Actions     []string `json:"actions"`
	// Subject says what it is about besides its frequency, so that the same thing is recognized
	// in another record.
	Subject string `json:"-"`
	// reachHz is how far away the same signal can seem to be in another scan.
	reachHz int64
}

// Same reports whether something of this kind in another record of the same recipe is the
// same thing.
func (h Highlight) Same(kind, subject string, hz int64) bool {
	d := h.FrequencyHz - hz
	return h.Kind == kind && h.Subject == subject && d >= -h.reachHz && d <= h.reachHz
}

// Change is one change with the words that the API has for it.
type Change struct {
	changes.Change
	Detail  string
	Actions []string
}

// Comparison is what a scan was compared with. Nil if there was nothing to compare.
type Comparison struct {
	Scans     int  // Earlier ones that were made alike.
	TooFew    bool // To know what is usual. Then there are no changes.
	Unchanged int
	Changes   []Change // In the order of the API.
	Swings    changes.Swings
	Span      time.Duration // From the first of those scans to this one.
	From, To  string        // The same, as the API writes times.
}

// Blind is time without a receiver just before the record.
type Blind struct {
	ReceiverID string // The radio of the record. Another one could not have made it.
	Total      time.Duration
	From, To   string // The window that was looked at, as the API writes times.
	Segment    int    // The first such one in the coverage of that window.
}

// Record is everything that the rules look at.
type Record struct {
	ID          string
	Recipe      profile.Profile
	Simulated   bool
	Manual      bool // Settings other than those of the recipe.
	Gains       profile.Gains
	Dropouts    *int
	Examined    bool // Somebody looked for signals.
	Expired     bool // Its spectrum is gone.
	Scan        bool // Timed, not live.
	Signals     []signals.Signal
	Receptions  []Reception
	StationText *evidence.StationText // Nil if nobody looked for any.
	Reads       bool                  // It was made to read messages.
	ReadingKind string
	Read        evidence.Decoded
	Compared    *Comparison
	Blind       Blind
}

// Reception is one recording of a station.
type Reception struct {
	FrequencyHz int64
	evidence.Reception
}

// Result is what the rules found.
type Result struct {
	Highlights []Highlight
	Summary    string
	// Incomplete says what is missing for a complete answer. Empty if nothing is.
	Incomplete string
}

type finder struct {
	Record
	path string
	out  []Highlight
}

// Find applies the rules to a record.
func Find(r Record) Result {
	f := &finder{Record: r, path: "/v1/observations/" + url.PathEscape(r.ID)}
	f.aboutTheRecord()
	switch {
	case r.Reads:
		f.messages()
	case r.Recipe.Audio != nil:
		f.sound()
	case r.Recipe.Sweep != nil:
		f.changes()
		f.signals()
	}
	order := []Weight{Look, Notable, Context}
	slices.SortStableFunc(f.out, func(a, b Highlight) int { return slices.Index(order, a.Weight) - slices.Index(order, b.Weight) })
	res := Result{Highlights: f.out}
	if r.Recipe.Sweep != nil && r.Expired {
		res.Incomplete = "Its spectrum was removed by retention, so this record can no longer be compared with others."
		if !r.Examined {
			res.Incomplete = "Its spectrum was removed by retention before anyone looked for signals in it."
		}
	}
	res.Summary = sumUp(res)
	return res
}

func sumUp(r Result) string {
	look := 0
	for _, h := range r.Highlights {
		if h.Weight == Look {
			look++
		}
	}
	text := "The rules found nothing that needs a closer look."
	switch {
	case look == 1:
		text = "1 thing deserves a look: " + r.Highlights[0].Title + "."
	case look > 1:
		text = fmt.Sprintf("%d things deserve a look. First: %s.", look, r.Highlights[0].Title)
	case r.Incomplete != "":
		text = "In what is still kept, the rules found nothing that needs a closer look."
	}
	if r.Incomplete != "" {
		text += " There may have been more. " + r.Incomplete
	}
	return text
}

// add appends a highlight. Its ID is its kind and what tells it apart from others of the kind.
func (f *finder) add(h Highlight, apart string) {
	h.ID = h.Kind
	if apart != "" {
		h.ID += "-" + apart
	}
	if h.Actions == nil {
		h.Actions = []string{}
	}
	f.out = append(f.out, h)
}

func (f *finder) own(pointer string) Source { return Source{f.path, pointer} }

func (f *finder) aboutTheRecord() {
	if f.Dropouts != nil && *f.Dropouts > 0 {
		f.add(Highlight{
			Kind: "samples_lost", Weight: Look, Basis: Recorded, Sources: []Source{f.own("/dropouts")},
			Title:      "Samples were lost",
			Plain:      "The computer could not keep up with the radio for moments, so parts are missing from this record.",
			Technical:  "The receiver counted " + count(*f.Dropouts, "loss", "losses") + " of samples on their way over USB. The gaps are not filled.",
			CannotTell: "What was in the missing parts, and why the computer was too slow.",
			Actions:    []string{scanAgain},
		}, "")
	}
	if f.Gains.AmpEnabled {
		f.add(Highlight{
			Kind: "amplifier_on", Weight: Notable, Basis: Recorded, Sources: []Source{f.own("/applied_gains/amp_enabled")},
			Title:      "The amplifier was on",
			Plain:      "An extra amplifier was on. It can help with weak signals. Near a strong transmitter it can show signals that are not there.",
			Technical:  "The RF amplifier adds about 11 dB before the mixer. Overload there shows as intermodulation: false peaks, and a raised noise floor.",
			CannotTell: "Whether any signal in this record is a false one. A scan without the amplifier can show that.",
			Actions:    []string{scanAgain},
		}, "")
	}
	if f.Gains.BiasTeeEnabled {
		f.add(Highlight{
			Kind: "antenna_power_on", Weight: Notable, Basis: Recorded, Sources: []Source{f.own("/applied_gains/bias_tee_enabled")},
			Title:      "Power was on the antenna port",
			Plain:      "The receiver fed power into the antenna cable. An active antenna needs it, and some other antennas do not tolerate it.",
			Technical:  "The bias-tee puts 3.3 V DC on the antenna port. A passive antenna that is a short circuit for DC loads it.",
			CannotTell: "Which antenna was connected, and whether it needs the power.",
			Actions:    []string{antenna},
		}, "")
	}
	if f.Manual {
		g := f.Gains
		f.add(Highlight{
			Kind: "manual_settings", Weight: Context, Basis: Recorded, Sources: []Source{f.own("/config_source"), f.own("/applied_gains")},
			Title:      "Someone changed the settings",
			Plain:      "This record used other settings than its recipe, so its levels do not compare directly with the usual ones.",
			Technical:  fmt.Sprintf("Manual override: LNA %d dB, VGA %d dB, amplifier %s, bias-tee %s.", g.LNAGainDB, g.VGAGainDB, onOff(g.AmpEnabled), onOff(g.BiasTeeEnabled)),
			CannotTell: "How it would have looked with the settings of the recipe.",
		}, "")
	}
	if b := f.Blind; b.Total >= time.Minute {
		minutes := count(int(b.Total.Round(time.Minute)/time.Minute), "minute", "minutes")
		f.add(Highlight{
			Kind: "blind_before", Weight: Context, Basis: Recorded,
			Sources:    []Source{{"/v1/coverage?from=" + b.From + "&to=" + b.To + "&receiver_id=" + b.ReceiverID, "/segments/" + strconv.Itoa(b.Segment)}},
			Title:      "Nobody was watching just before",
			Plain:      "In the hour before this record the station could not receive for " + minutes + ". Something new may have begun in that time.",
			Technical:  "Coverage of the hour before has " + minutes + " of station_offline, hardware_fault or receiver_unavailable.",
			CannotTell: "What happened in that time. It is a gap, and not a sign that nothing was there.",
			Actions:    []string{history},
		}, "")
	}
	if f.Simulated {
		f.add(Highlight{
			Kind: "simulated", Weight: Context, Basis: Recorded, Sources: []Source{f.own("/mode")},
			Title:      "This is made up",
			Plain:      "The simulated receiver made this record. Nothing in it was received.",
			Technical:  "mode is simulation. Simulated records are kept in a journal of their own.",
			CannotTell: "Anything about real signals.",
		}, "")
	}
}

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// near names a measured frequency only as finely as the bins allow, so that the same signal
// has the same name in every scan.
func (f *finder) near(hz int64) string {
	step := int64(1_000)
	for _, s := range []int64{10_000, 100_000} {
		if f.Recipe.Sweep.BinWidthHz >= s/2 {
			step = s
		}
	}
	return mhz((hz + step/2) / step * step)
}

func mhz(hz int64) string { return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64) + " MHz" }

func apart(hz int64) string { return strconv.FormatInt(hz, 10) }

// probably names what a frequency is normally used for, never as a fact.
func probably(hz int64) string {
	b := bands.At(hz)
	if b.Type == bands.Unknown {
		return "not in the band table"
	}
	return "probably " + lower(b.Type.Title())
}

// lower starts a title in lower case, unless it begins with an abbreviation or a name.
func lower(s string) string {
	if len(s) < 2 || s[1] < 'a' || strings.HasPrefix(s, "Wi-Fi") {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
