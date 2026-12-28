package snapshot

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/library/kinds"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Fit says whether a signal looks like its kind.
type Fit string

// Fits.
const (
	Yes        Fit = "yes"
	Partly     Fit = "partly"
	No         Fit = "no"
	FitUnknown Fit = "unknown"
)

// Reading is how far to trust it.
type Reading string

// Readings.
const (
	Good     Reading = "good"
	Weak     Reading = "weak"
	Doubtful Reading = "doubtful"
	Nothing  Reading = "nothing"
)

// Our judgement, and written in docs/SNAPSHOT.md.
const (
	weakDB     = 15 // Above the noise.
	besideDB   = 25 // By which a neighbor is so much stronger that this can be a part of it.
	multipleDB = 30 // By which the source of a false signal at twice its frequency is stronger.
	roundHz    = 10_000_000
)

func (m *Measured) because(format string, args ...any) {
	m.Because = append(m.Because, fmt.Sprintf(format, args...))
}

// judge compares a signal with its kind and with the other signals.
func (m *Measured) judge(all []Measured, l *looks) {
	m.fit(l)
	doubt := m.Fits == No
	if m.Shape == kinds.Thin && float64(m.FrequencyHz%roundHz) <= l.width || m.Shape == kinds.Thin && float64(roundHz-m.FrequencyHz%roundHz) <= l.width {
		doubt = true
		m.because("It is thin and at a multiple of 10 MHz, where receivers and other electronics often make a line of their own.")
	}
	for _, o := range all {
		off := math.Abs(float64(o.FrequencyHz - m.FrequencyHz))
		switch {
		case off == 0:
		case o.AboveDB >= m.AboveDB+besideDB && off <= 1.5*float64(bands.At(m.FrequencyHz).ApartHz):
			doubt = true
			m.because("It may be a part of the much stronger signal at %s MHz beside it.", megahertz(o.FrequencyHz))
		case o.AboveDB >= m.AboveDB+multipleDB:
			for n := int64(2); n <= 3; n++ {
				if math.Abs(float64(n*o.FrequencyHz-m.FrequencyHz)) <= max(1.5*l.width, 50_000)*float64(n) {
					doubt = true
					m.because("It is at %d times the frequency of the much stronger signal at %s MHz. An overloaded receiver shows such copies.", n, megahertz(o.FrequencyHz))
				}
			}
		}
	}
	switch {
	case doubt:
		m.Reading = Doubtful
	case m.AboveDB < weakDB:
		m.Reading = Weak
		m.because("Less than %d dB above the noise.", weakDB)
	default:
		m.Reading = Good
	}
	if e := m.Earlier; e != nil && e.Scans >= enoughLooks {
		m.because("In %d of %d earlier scans made alike it was there.", e.SeenIn, e.Scans)
	}
}

// fit checks what the kind expects, as far as these looks can show it.
func (m *Measured) fit(l *looks) {
	k, _ := kinds.Of(m.KindID)
	tested, failed, badly := 0, 0, false
	test := func(ok bool, format string, args ...any) {
		if tested++; !ok {
			failed++
			m.because(format, args...)
		}
	}
	e := k.Expect
	if len(e.WidthHz) == 2 {
		low, high := e.WidthHz[0], e.WidthHz[1]
		// It cannot look narrower than its bins do.
		wide := m.WidthHz > max(high, int64(thinBins*l.width))
		// Of a weak signal, and of one that touches others, only a part can be seen.
		narrow := m.WidthHz < low && m.AboveDB >= weakDB && m.WidthIs != widthCut
		if m.WidthIs != widthAtMost || m.WidthHz < low || float64(high) >= l.width {
			test(!wide && !narrow, "%s wide, and %s is %s.", width(m.WidthHz), strings.ToLower(k.Title), span(low, high))
		}
		badly = wide && m.WidthHz > 3*high || narrow && 3*m.WidthHz < low
	}
	// A weak signal shows only its top, which looks thin.
	if len(e.Shapes) > 0 && (m.AboveDB >= weakDB || m.Shape != kinds.Thin) && !tooCoarse(e, l.width) {
		test(slices.Contains(e.Shapes, m.Shape), "Its shape is %s, and %s is %s.", m.Shape, strings.ToLower(k.Title), either(e.Shapes))
	}
	if len(e.Patterns) > 0 && m.Pattern != kinds.NotKnown {
		test(slices.Contains(e.Patterns, m.Pattern), "Its pattern is %s, and %s is %s.", m.Pattern, strings.ToLower(k.Title), either(e.Patterns))
	}
	if len(e.AtHz) > 0 {
		off := math.Inf(1)
		for _, hz := range e.AtHz {
			off = min(off, math.Abs(float64(hz-m.FrequencyHz)))
		}
		test(off <= max(1.5*l.width, 12_000), "It is at none of the frequencies of its kind.")
	}
	if e.StepHz > 0 && l.width <= float64(e.StepHz)/3 {
		off := (m.FrequencyHz - e.OffsetHz) % e.StepHz
		off = min(off, e.StepHz-off)
		test(float64(off) <= max(l.width, float64(e.StepHz)/5), "It is between the channels of its kind.")
	}
	switch {
	case tested == 0 || k.ID == "unknown":
		m.Fits = FitUnknown
	case failed == 0:
		m.Fits = Yes
	case badly || failed >= 2:
		m.Fits = No
	default:
		m.Fits = Partly
	}
}

// tooCoarse is true if the bins are so wide that a hill of this kind is thin too.
func tooCoarse(e kinds.Expect, bin float64) bool {
	return !slices.Contains(e.Shapes, kinds.Thin) && len(e.WidthHz) == 2 && float64(e.WidthHz[1]) < (thinBins+2)*bin
}

func either[T ~string](all []T) string {
	var out []string
	for _, v := range all {
		out = append(out, string(v))
	}
	return strings.Join(out, " or ")
}

func width(hz int64) string {
	if hz >= 1_000_000 {
		return number(tenth(float64(hz)/1e6)) + " MHz"
	}
	return number(math.Round(float64(hz)/1e3)) + " kHz"
}

func span(low, high int64) string {
	switch {
	case high <= 1:
		return "not visible at all"
	case low == 0:
		return "up to " + width(high)
	}
	return width(low) + " to " + width(high)
}

// Actions.
const (
	LookCloser   = "look_closer"
	ReadMessages = "read_messages"
	WatchLive    = "watch_live"
)

// Closer is a place that deserves another look.
type Closer struct {
	FrequencyHz int64          `json:"frequency_hz"`
	Action      string         `json:"action"`
	Why         string         `json:"why"`
	ProfileID   string         `json:"profile_id,omitempty"`
	Range       *profile.Range `json:"range,omitempty"`
}

// closer ranks what is worth more time: what has no name, then what does not look like its
// kind, then what can be read. What is as it should be needs no second look. found has the
// strongest first.
func closer(found []Measured, l *looks) []Closer {
	type place struct {
		Closer
		rank int
	}
	var all []place
	read := map[string]bool{}
	sharp := float64(l.bins)*l.width <= 20_000_000 && l.width <= 12_000
	for _, m := range found {
		c := place{Closer: Closer{FrequencyHz: m.FrequencyHz, Action: LookCloser}}
		k, _ := kinds.Of(m.KindID)
		decoder, reads := decoderAt(m.FrequencyHz)
		switch {
		case m.Type == bands.Unknown && m.Reading != Doubtful:
			c.Why = "Nobody has a name for it."
		case k.Messages != nil && reads:
			if read[decoder] {
				continue
			}
			read[decoder] = true
			c.rank, c.Action, c.ProfileID, c.Why = 1, ReadMessages, decoder, "Its messages say what it is, and the spectrum does not."
		case m.Fits == No && m.Type != bands.Unknown:
			c.rank, c.Why = 2, "It does not look like its kind: "+m.Because[0]
		case m.Type == bands.Unknown:
			c.rank, c.Why = 3, "It has no name, and may be a false signal: "+m.Because[0]
		default:
			continue
		}
		if c.Action == LookCloser {
			if sharp {
				c.Action = WatchLive
			} else {
				around := profile.Around(m.FrequencyHz)
				// One look shows its neighbors too.
				if slices.ContainsFunc(all, func(o place) bool {
					return o.Range != nil && m.FrequencyHz >= o.Range.FromHz && m.FrequencyHz < o.Range.ToHz
				}) {
					continue
				}
				c.ProfileID, c.Range = profile.LookCloser, &around
			}
		}
		all = append(all, c)
	}
	slices.SortStableFunc(all, func(a, b place) int { return cmp.Compare(a.rank, b.rank) })
	// Unnamed ones alone must not take every place.
	const unnamed = 3
	first := slices.IndexFunc(all, func(p place) bool { return p.rank > 0 })
	if first < 0 {
		first = len(all)
	}
	if first > unnamed {
		later := slices.Clone(all[unnamed:first])
		all = append(append(slices.Clone(all[:unnamed]), all[first:]...), later...)
	}
	var out []Closer
	for _, p := range all[:min(len(all), mostCloser)] {
		out = append(out, p.Closer)
	}
	return out
}

// decoderAt returns the recipe that reads messages at a frequency.
func decoderAt(hz int64) (string, bool) {
	for _, e := range finder.Entries {
		if p, ok := e.Decoder(); ok && p.Reads() != "" && hz >= e.FromHz && hz < e.ToHz {
			return p.ID, true
		}
	}
	return "", false
}

// Messages is what was read.
type Messages struct {
	Kind      string // As bands.Readings names it.
	Senders   int    // That are listed.
	Messages  int
	HeardOnce int
	Seconds   float64
}

// Judged is a reading of messages with a judgement.
type Judged struct {
	Kind      string   `json:"kind"`
	Senders   int      `json:"senders"`
	Messages  int      `json:"messages"`
	HeardOnce int      `json:"heard_once"`
	Rate      *float64 `json:"per_sender_and_second,omitempty"`
	Reading   Reading  `json:"reading"`
	Because   string   `json:"because"`
}

func (m Messages) judge() *Judged {
	k, _ := kinds.Reads(m.Kind)
	out := &Judged{Kind: m.Kind, Senders: m.Senders, Messages: m.Messages, HeardOnce: m.HeardOnce, Reading: Good, Because: "Senders were heard more than once."}
	switch {
	case m.Messages == 0:
		out.Reading, out.Because = Nothing, "Nothing was read in "+number(math.Round(m.Seconds))+" seconds."
	case m.Senders == 0:
		out.Reading, out.Because = Weak, "No sender is sure enough to be listed."
	case k.Messages != nil && k.Messages.GoodRate > 0 && m.Seconds > 0:
		rate := math.Round(float64(m.Messages)/float64(m.Senders)/m.Seconds*100) / 100
		out.Rate = &rate
		out.Because = fmt.Sprintf("%s messages for each sender and second. One sends up to %s, and from %s on the reading is good.", number(rate), number(k.Messages.MostRate), number(k.Messages.GoodRate))
		if rate < k.Messages.GoodRate {
			out.Reading = Weak
		}
	}
	return out
}

func (j *Judged) summary() string {
	about, _ := bands.ReadingOf(j.Kind)
	if j.Senders == 0 {
		return about.None + "."
	}
	return fmt.Sprintf("%d %s in %s. The reading is %s.", j.Senders, about.Many, count(j.Messages, "message"), j.Reading)
}
