// Package channels decides which public broadcasts are worth offering: those that arrive here now,
// as far as the newest scans and receptions show, and those that someone keeps. It is pure.
package channels

import (
	"cmp"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/signals"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

const (
	// Days is how far back anything counts.
	Days = 7
	// looksThatCount is how many scans in a row must miss a channel before it goes. One can be weak.
	looksThatCount = 3
	// freshFor is how long a look says something about now.
	freshFor = 24 * time.Hour
	// triedFor is how long a channel that could not be received is not worth another try.
	triedFor = 6 * time.Hour

	// A television channel fills its 6 MHz evenly, so its middle level counts. A line in it does not.
	blockAboveDB = 6
	// Below about 15 dB nothing can be read, and a scan is not exact.
	peakAboveDB = 12
)

// Kind is one type of broadcast, and how to look for it.
type Kind struct {
	Type   bands.Type
	Title  string
	Ranges [][2]int64
	// Recipes look at all of it. The first one covers most.
	Recipes []string
	// mostBinHz is the widest bin with which a scan still shows weak ones.
	mostBinHz float64
	// halfHz is how much of a channel to each side a scan must cover to say something about it.
	halfHz int64
}

// Kinds lists all, in the order in which they are shown.
var Kinds = []Kind{
	{bands.TVBroadcast, "Television", bands.TelevisionRanges(), []string{"find-television-uhf", "find-television-vhf", "find-television-low"}, 200_000, 2_400_000},
	{bands.FMBroadcast, "FM radio", [][2]int64{{87_500_000, 108_000_000}}, []string{"find-fm-radio"}, 100_000, 50_000},
	{bands.WeatherRadio, "NOAA weather radio", [][2]int64{{162_387_500, 162_562_500}}, []string{"find-weather-radio"}, 25_000, 12_500},
}

// At returns the frequency to tune to for one within a channel of this kind.
func (k Kind) At(hz int64) (int64, bool) {
	if k.Type == bands.TVBroadcast {
		c, ok := bands.TelevisionAt(hz)
		return c.MiddleHz, ok
	}
	if bands.At(hz).Type != k.Type {
		return 0, false
	}
	return bands.Channel(hz)
}

// Of returns the kind that a frequency belongs to, and the frequency to tune to.
func Of(hz int64) (Kind, int64, bool) {
	for _, k := range Kinds {
		if at, ok := k.At(hz); ok {
			return k, at, true
		}
	}
	return Kind{}, 0, false
}

// Scan is where a sweep looked.
type Scan struct {
	ReceiverID, ObservationID string
	At                        int64 // When it ended.
	StartHz, StopHz           int64
	BinHz                     float64
}

// Useful reports whether a scan can show weak channels of this kind.
func (k Kind) Useful(s Scan) bool {
	return s.BinHz <= k.mostBinHz && slices.ContainsFunc(k.Ranges, func(r [2]int64) bool { return s.StartHz < r[1] && s.StopHz > r[0] })
}

func (k Kind) covers(s Scan, hz int64) bool {
	return s.StartHz <= hz-k.halfHz && s.StopHz >= hz+k.halfHz
}

// all lists every frequency on which a channel of this kind can be.
func (k Kind) all() []int64 {
	step, out := map[bands.Type]int64{bands.TVBroadcast: bands.WidthTelevisionHz, bands.FMBroadcast: 100_000, bands.WeatherRadio: 25_000}[k.Type], []int64{}
	for _, r := range k.Ranges {
		for hz := r[0] + step/2; hz < r[1]; hz += step {
			if at, ok := k.At(hz); ok && (len(out) == 0 || out[len(out)-1] != at) {
				out = append(out, at)
			}
		}
	}
	return out
}

// Newest picks the scans that decide, newest first: for each radio and channel the newest three that
// cover it. The others need not be read. scans come newest first.
func (k Kind) Newest(scans []Scan) []Scan {
	type place struct {
		radio string
		hz    int64
	}
	looks, all, out := map[place]int{}, k.all(), []Scan{}
	for _, s := range scans {
		if !k.Useful(s) {
			continue
		}
		counts := false
		for _, hz := range all {
			if at := (place{s.ReceiverID, hz}); k.covers(s, hz) && looks[at] < looksThatCount {
				looks[at]++
				counts = true
			}
		}
		if counts {
			out = append(out, s)
		}
	}
	return out
}

// Look is a scan with the channels that it shows, and how far above the noise they are.
type Look struct {
	Scan
	Seen map[int64]float64
}

// Seen finds the channels in what stood out in a scan. For television it takes the spectrum.
func (k Kind) Seen(found []signals.Signal, s evidence.Spectrum) map[int64]float64 {
	if k.Type == bands.TVBroadcast {
		return blocks(s)
	}
	out := map[int64]float64{}
	for _, f := range found {
		if at, ok := k.At(f.Hz); ok && !f.Own {
			out[at] = max(out[at], f.AboveDB)
		}
	}
	return out
}

func blocks(s evidence.Spectrum) map[int64]float64 {
	db, all, in := spectrum.Decode(s.OffsetDB, s.ScaleDB, s.Data), []float64{}, map[int64][]float64{}
	for i, v := range db {
		if v != v { // No data.
			continue
		}
		all = append(all, v)
		hz := s.StartHz + int64((float64(i)+0.5)*s.BinWidthHz)
		if c, ok := bands.TelevisionAt(hz); ok && max(hz-c.MiddleHz, c.MiddleHz-hz) < 2_500_000 {
			in[c.MiddleHz] = append(in[c.MiddleHz], v)
		}
	}
	slices.Sort(all)
	out := map[int64]float64{}
	if len(all) == 0 {
		return out
	}
	noise := spectrum.Quantile(all, 0.1)
	for at, levels := range in {
		slices.Sort(levels)
		if spectrum.Quantile(levels, 0.5) > noise+blockAboveDB && levels[len(levels)-1] >= noise+peakAboveDB {
			out[at] = spectrum.Quantile(levels, 0.5) - noise
		}
	}
	return out
}

// Try is what became of watching or listening to a channel.
type Try struct {
	ReceiverID, ObservationID string
	At                        int64
	Hz                        int64
	Arrived                   bool
	There                     bool   // Something was there, even if it could not be received.
	Name                      string // What the station calls itself.
	Programs                  []evidence.TVProgram
}

// Kept is a channel that someone wants in the list.
type Kept struct {
	Hz   int64
	Name string
}

// State says whether a channel arrives.
type State string

// The states, the most useful first.
const (
	Here       State = "here"
	Missed     State = "missed"
	Old        State = "old"
	NotChecked State = "not_checked"
	Gone       State = "gone"
	Unreadable State = "unreadable"
)

var states = []State{Here, Missed, Old, NotChecked, Gone, Unreadable}

// Channel is one to offer.
type Channel struct {
	Hz                        int64
	State                     State
	Kept, Received            bool
	Name                      string
	AboveDB                   float64 // 0 if no scan showed it.
	SeenAt                    int64
	ReceiverID, ObservationID string
	Programs                  []evidence.TVProgram // Those that a television channel sent when it last arrived.
}

// List returns the channels worth knowing about, the most useful first, and when somebody last looked.
// looks and tries come newest first.
func (k Kind) List(looks []Look, tries []Try, kept []Kept, now int64) (out []Channel, lookedAt int64) {
	where, radios := map[int64]bool{}, []string{}
	note := func(radio string, at int64) {
		if !slices.Contains(radios, radio) {
			radios = append(radios, radio)
		}
		lookedAt = max(lookedAt, at)
	}
	for _, l := range looks {
		note(l.ReceiverID, l.At)
		for hz := range l.Seen {
			where[hz] = true
		}
	}
	for _, t := range tries {
		note(t.ReceiverID, t.At)
		where[t.Hz] = true
	}
	names := map[int64]string{}
	for _, one := range kept {
		where[one.Hz], names[one.Hz] = true, one.Name
	}
	for hz := range where {
		best := Channel{Hz: hz, State: NotChecked}
		for i, radio := range radios {
			if one := k.at(hz, radio, looks, tries, now); i == 0 || better(one, best) < 0 {
				best = one
			}
		}
		name, wanted := names[hz]
		if !wanted && (best.State == Gone || best.State == NotChecked) {
			continue
		}
		best.Kept = wanted
		if i := slices.IndexFunc(tries, func(t Try) bool { return t.Hz == hz && t.Name != "" }); i >= 0 {
			best.Name = tries[i].Name
		}
		if i := slices.IndexFunc(tries, func(t Try) bool { return t.Hz == hz && len(t.Programs) > 0 }); i >= 0 {
			best.Programs = tries[i].Programs
		}
		best.Name = cmp.Or(name, best.Name)
		out = append(out, best)
	}
	slices.SortFunc(out, better)
	return out, lookedAt
}

func better(a, b Channel) int {
	no := func(yes bool) int {
		if yes {
			return 0
		}
		return 1
	}
	return cmp.Or(slices.Index(states, a.State)-slices.Index(states, b.State), no(a.Kept)-no(b.Kept), no(a.Received)-no(b.Received),
		cmp.Compare(b.AboveDB, a.AboveDB), cmp.Compare(a.Hz, b.Hz))
}

// at says how a channel arrives at one radio.
func (k Kind) at(hz int64, radio string, looks []Look, tries []Try, now int64) Channel {
	out := Channel{Hz: hz, State: NotChecked}
	failed, there := int64(0), false
	for _, t := range tries {
		if t.Hz != hz || t.ReceiverID != radio {
			continue
		}
		if t.Arrived {
			out.Received, out.SeenAt, out.ObservationID, out.ReceiverID = true, t.At, t.ObservationID, radio
			break
		}
		failed, there = max(failed, t.At), there || t.There
	}
	covering := []Look{}
	for _, l := range looks {
		if l.ReceiverID == radio && k.covers(l.Scan, hz) && len(covering) < looksThatCount {
			covering = append(covering, l)
		}
	}
	for _, l := range covering {
		if above, ok := l.Seen[hz]; ok {
			out.AboveDB = above
			if l.At > out.SeenAt {
				out.SeenAt, out.ObservationID, out.ReceiverID = l.At, l.ObservationID, radio
			}
			break
		}
	}
	missed, shown := 0, out.AboveDB > 0
	for _, l := range covering {
		if l.At > out.SeenAt {
			missed++
		}
	}
	if failed > out.SeenAt {
		missed++ // Trying is a look, too.
	}
	switch {
	case failed != 0 && now-failed <= triedFor.Milliseconds() && (there || shown):
		out.State = Unreadable
	case out.SeenAt == 0 && len(covering) == 0 && failed == 0:
	case out.SeenAt == 0 || missed >= looksThatCount:
		out.State = Gone
	case now-out.SeenAt > freshFor.Milliseconds():
		out.State = Old
	case missed > 0:
		out.State = Missed
	default:
		out.State = Here
	}
	return out
}
