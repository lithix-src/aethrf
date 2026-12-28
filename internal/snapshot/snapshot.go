// Package snapshot turns one or more spectra into what someone needs to know about them:
// which signals there are, how wide, of what shape, whether they come and go, whether they
// fit their kind, and what deserves another look. It measures, judges and ranks, so that a
// small model only has to explain. It is pure.
package snapshot

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/library/kinds"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

const (
	mostSignals = 8 // Those that are described one by one.
	mostCloser  = 5
	mostChecks  = 3
	wholeHz     = 1_000_000 // Scans begin and end at whole MHz.
)

// Frame is one look at a range.
type Frame struct {
	At       time.Time
	Spectrum evidence.Spectrum
	Sweeps   int // How many it averages. 1 if nobody knows.
}

// Options says what else is known.
type Options struct {
	// Most is how many signals are described. Zero is 8.
	Most int
	// To is when it ended. Without it, the last frame counts.
	To        time.Time
	Simulated bool
	// ReadsMessages is true for the spectrum beside a reading of messages by a HackRF, which then
	// makes lines of its own at places that are known.
	ReadsMessages bool
	Messages      *Messages
	// EarlierScans is how many scans were made alike before, and SeenEarlier in how many of them
	// there was a signal at a frequency.
	EarlierScans int
	SeenEarlier  func(hz int64) int
}

// Snapshot is the result. Its fields are in the order in which they matter, because a small
// model remembers the beginning best.
type Snapshot struct {
	Summary    string     `json:"summary"`
	Empty      string     `json:"empty_means"`
	Warnings   []string   `json:"warnings,omitempty"`
	Looked     Looked     `json:"looked"`
	Found      int        `json:"found"`
	ByReceiver int        `json:"by_receiver"`
	NoiseDB    *float64   `json:"noise_db,omitempty"`
	Messages   *Judged    `json:"messages,omitempty"`
	Kinds      []Group    `json:"kinds"`
	Signals    []Measured `json:"signals"`
	Closer     []Closer   `json:"look_closer"`
	Check      []Check    `json:"check"`
	CannotTell string     `json:"cannot_tell"`
}

// Looked is where and when. Seconds is from the first look to the end of the last.
type Looked struct {
	FromHz     int64   `json:"from_hz"`
	ToHz       int64   `json:"to_hz"`
	Title      string  `json:"title"`
	From       string  `json:"from"`
	To         string  `json:"to"`
	Seconds    float64 `json:"seconds"`
	Looks      int     `json:"looks"`
	BinWidthHz float64 `json:"bin_width_hz,omitempty"`
	Simulated  bool    `json:"simulated"`
}

// Group counts the signals of one kind.
type Group struct {
	KindID      string  `json:"kind_id"`
	Title       string  `json:"title"`
	Count       int     `json:"count"`
	StrongestHz int64   `json:"strongest_hz"`
	AboveDB     float64 `json:"strongest_above_noise_db"`
}

// Check is what to look at in a kind that was found.
type Check struct {
	KindID   string   `json:"kind_id"`
	LookFor  []string `json:"look_for"`
	Confused string   `json:"confused_with"`
	Next     string   `json:"next,omitempty"`
}

const cannotTell = "Who transmits, from where, and what it says. The type of a signal comes from its frequency alone. Levels are relative dB, so they do not say how quiet a place is."

// Of examines spectra of the same range, oldest first. Those on another grid than the last
// one are left out. Without any, only the messages are judged.
func Of(frames []Frame, o Options) Snapshot {
	s := Snapshot{Kinds: []Group{}, Signals: []Measured{}, Closer: []Closer{}, Check: []Check{}, CannotTell: cannotTell}
	s.Looked.Simulated = o.Simulated
	if o.Messages != nil {
		s.Messages = o.Messages.judge()
	}
	frames = alike(frames)
	if len(frames) == 0 {
		s.Looked.To = stamp(o.To)
		s.Looked.From = s.Looked.To
		s.words(nil)
		return s
	}
	l := newLooks(frames)
	s.looked(l, o.To)
	noise := math.Round(l.middle*10) / 10
	s.NoiseDB = &noise
	all := l.signals()
	found := all[:0]
	for _, m := range all {
		if o.ReadsMessages && bands.OwnLine(m.FrequencyHz) {
			s.ByReceiver++
			continue
		}
		if o.EarlierScans > 0 && o.SeenEarlier != nil {
			m.Earlier = &Earlier{o.EarlierScans, o.SeenEarlier(m.FrequencyHz)}
		}
		found = append(found, m)
	}
	for i := range found {
		found[i].judge(found, l)
	}
	slices.SortStableFunc(found, func(a, b Measured) int { return cmp.Compare(b.AboveDB, a.AboveDB) })
	s.Found, s.Kinds = len(found), groups(found)
	s.Closer = append(s.Closer, closer(found, l)...)
	s.Signals = append(s.Signals, found[:min(len(found), cmp.Or(o.Most, mostSignals))]...)
	if l.crowded() {
		s.Warnings = append(s.Warnings, "Strong signals fill much of this range, so the noise is judged too high. Weaker signals and whole blocks can go unseen, and all levels above the noise are too low.")
	}
	s.words(l)
	return s
}

// alike keeps the frames that can be compared bin by bin.
func alike(frames []Frame) []Frame {
	if len(frames) == 0 {
		return nil
	}
	last := frames[len(frames)-1].Spectrum
	var out []Frame
	for _, f := range frames {
		if s := f.Spectrum; s.StartHz == last.StartHz && s.BinWidthHz == last.BinWidthHz && len(s.Data) == len(last.Data) && len(s.Data) > 0 {
			f.Sweeps = max(1, f.Sweeps)
			out = append(out, f)
		}
	}
	return out
}

func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func megahertz(hz int64) string {
	return strconv.FormatFloat(math.Round(float64(hz)/1e3)/1e3, 'f', -1, 64)
}

func (s *Snapshot) looked(l *looks, to time.Time) {
	first, last := l.frames[0], l.frames[len(l.frames)-1].At
	if to.After(last) {
		last = to
	}
	from, until := first.Spectrum.StartHz, first.Spectrum.StartHz+int64(math.Round(float64(l.bins)*l.width))
	// The last bin can reach over the end that was asked for.
	if over := until % wholeHz; over > 0 && float64(over) < l.width {
		until -= over
	} else if under := wholeHz - over; over > 0 && float64(under) < l.width {
		until += under
	}
	s.Looked.FromHz, s.Looked.ToHz, s.Looked.Title = from, until, bands.Mostly(from, until)
	s.Looked.From, s.Looked.To, s.Looked.Seconds = stamp(first.At), stamp(last), tenth(last.Sub(first.At).Seconds())
	s.Looked.Looks, s.Looked.BinWidthHz = len(l.frames), math.Round(l.width)
}

func groups(found []Measured) []Group { // The strongest comes first.
	out := []Group{}
	for _, m := range found {
		i := slices.IndexFunc(out, func(g Group) bool { return g.KindID == m.KindID })
		if i < 0 {
			k, _ := kinds.Of(m.KindID)
			out = append(out, Group{m.KindID, k.Title, 1, m.FrequencyHz, m.AboveDB})
			continue
		}
		out[i].Count++
	}
	return out
}

// words writes the sentences, and what to check.
func (s *Snapshot) words(l *looks) {
	for _, g := range s.Kinds[:min(len(s.Kinds), mostChecks)] {
		k, _ := kinds.Of(g.KindID)
		s.Check = append(s.Check, checkOf(k))
	}
	about, reads := kinds.Kind{}, false
	if s.Messages != nil {
		if about, reads = kinds.Reads(s.Messages.Kind); reads && !slices.ContainsFunc(s.Check, func(c Check) bool { return c.KindID == about.ID }) {
			s.Check = append([]Check{checkOf(about)}, s.Check...)
			s.Check = s.Check[:min(len(s.Check), mostChecks)]
		}
		s.Summary = s.Messages.summary() + " "
	}
	if l == nil {
		s.Empty = about.Empty
		s.Summary += "Its spectrum is not stored any more, so there are only the messages."
		return
	}
	where := fmt.Sprintf("%s to %s MHz", megahertz(s.Looked.FromHz), megahertz(s.Looked.ToHz))
	if s.Found == 0 {
		s.Summary += fmt.Sprintf("From %s, %s, nothing stood out from the noise. That does not mean that nothing was on the air.", where, s.Looked.Title)
	} else {
		best := s.Signals[0]
		s.Summary += fmt.Sprintf("%s stood out from %s, %s. The strongest is at %s MHz, %s dB above the noise: probably %s.",
			count(s.Found, "signal"), where, s.Looked.Title, megahertz(best.FrequencyHz), number(best.AboveDB), best.Title)
	}
	s.Empty = fmt.Sprintf("Only %s was looked at, so this says nothing about other frequencies or times.", where)
	if !reads {
		// One kind explains an empty result, if the range is made for it.
		about = kinds.At((s.Looked.FromHz + s.Looked.ToHz) / 2)
		if b := bands.At((s.Looked.FromHz + s.Looked.ToHz) / 2); 2*(b.ToHz-b.FromHz) < s.Looked.ToHz-s.Looked.FromHz {
			about, _ = kinds.Of("unknown")
		}
	}
	s.Empty += " " + about.Empty
}

func checkOf(k kinds.Kind) Check {
	return Check{k.ID, k.LookFor, k.Confused[0].What + ": " + k.Confused[0].Tell, k.Next}
}

func count(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + one + "s"
}

func number(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func tenth(v float64) float64 { return math.Round(v*10) / 10 }

func decode(s evidence.Spectrum) []float64 { return spectrum.Decode(s.OffsetDB, s.ScaleDB, s.Data) }
