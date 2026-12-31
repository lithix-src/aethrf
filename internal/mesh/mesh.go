// Package mesh keeps what other sources than the station's own radios found, such as phones: which source, what,
// where and when. It is apart from the journal, because none of it is evidence of the station, and it has
// no way to hold a name or number of anybody's phone, network or device.
package mesh

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/whereabouts"
)

const (
	// Lifetime is how long a finding is known. Together they tell roughly where a phone was, so it is no limit
	// that can be raised.
	Lifetime = 7 * 24 * time.Hour
	// SquareDeg is the side of the squares that places are moved to. It protects people in the same way.
	SquareDeg = 0.01
	// WorstAccuracyM is how far off a place may be. A vaguer one would name the wrong square.
	WorstAccuracyM = 5_000
	// MostSources and mostFindings bound the disk.
	MostSources  = 16
	mostFindings = 500
	// MostInReport is how many findings fit into one report.
	MostInReport = 20
	// ReportsWithin is how old a report may be, for a source that had no way to send it.
	ReportsWithin = 24 * time.Hour
	clocksDiffer  = 2 * time.Minute
	// quietAfter is when a source that says nothing no longer counts as reporting.
	quietAfter = 10 * time.Minute
)

// States of a finding.
const (
	Found     = "found"
	Nothing   = "nothing"
	NotLooked = "not_looked"
)

// Signal is the kind of finding that is about one frequency.
const Signal = "signal"

// Kind is a kind of finding: a new one is one more entry here, and in the contract.
type Kind struct {
	Name, Title string
	// Places says what the places where it was found have, and Empty what those have where it was not.
	Places, Empty string
	// may names the fields that it can have besides those of all.
	may []string
}

// Kinds lists all, in the order in which they are shown.
var Kinds = []Kind{
	{"connection", "Connection", "a connection", "none", []string{"via", "delay_ms", "speed_kbps"}},
	{"cellular", "Cell towers", "cell towers", "none", []string{"technology", "count", "level_dbm"}},
	{"wifi", "Wi-Fi networks", "Wi-Fi networks", "none", []string{"count", "level_dbm"}},
	{"bluetooth", "Bluetooth devices", "Bluetooth devices", "none", []string{"count", "level_dbm"}},
	{Signal, "Signals", "a signal", "none on the frequency", []string{"frequency_hz", "above_noise_db"}},
}

// The values that some fields can have.
var (
	SourceKinds  = []string{"phone", "computer", "receiver", "other"}
	states       = []string{Found, Nothing, NotLooked}
	bases        = []string{"measured", "device", "person"}
	ways         = []string{"cellular", "wifi", "wired", "other"}
	technologies = []string{"2g", "3g", "4g", "5g"}
)

// Finding is one thing that a source found, or did not. It has no text, on purpose.
type Finding struct {
	Kind         string   `json:"kind"`
	State        string   `json:"state"`
	Basis        string   `json:"basis"`
	Via          string   `json:"via,omitempty"`
	DelayMS      *int64   `json:"delay_ms,omitempty"`
	SpeedKbps    *int64   `json:"speed_kbps,omitempty"`
	Technology   string   `json:"technology,omitempty"`
	Count        *int64   `json:"count,omitempty"`
	LevelDBM     *float64 `json:"level_dbm,omitempty"`
	FrequencyHz  int64    `json:"frequency_hz,omitempty"`
	AboveNoiseDB *float64 `json:"above_noise_db,omitempty"`
}

func within[T int64 | float64](v *T, low, high T) bool { return v == nil || *v >= low && *v <= high }

// Check says what is wrong with a finding.
func (f Finding) Check() error {
	i := slices.IndexFunc(Kinds, func(k Kind) bool { return k.Name == f.Kind })
	switch {
	case i < 0:
		return errors.New("kind must be connection, cellular, wifi, bluetooth or signal")
	case !slices.Contains(states, f.State):
		return errors.New("state must be found, nothing or not_looked")
	case !slices.Contains(bases, f.Basis):
		return errors.New("basis must be measured, device or person")
	case f.Kind == Signal && f.FrequencyHz == 0:
		return errors.New("a signal needs frequency_hz")
	case f.Via != "" && !slices.Contains(ways, f.Via):
		return errors.New("via must be cellular, wifi, wired or other")
	case f.Technology != "" && !slices.Contains(technologies, f.Technology):
		return errors.New("technology must be 2g, 3g, 4g or 5g")
	case f.FrequencyHz != 0 && (f.FrequencyHz < 1_000_000 || f.FrequencyHz > 300_000_000_000):
		return errors.New("frequency_hz must be 1000000 to 300000000000")
	case !within(f.DelayMS, 0, 60_000), !within(f.SpeedKbps, 0, 100_000_000), !within(f.Count, 0, 10_000), !within(f.LevelDBM, -200, 50), !within(f.AboveNoiseDB, 0, 200):
		return errors.New("a number is out of its range")
	}
	for _, one := range []struct {
		name string
		set  bool
		// always is for what says what was looked for, and not what was found.
		always bool
	}{
		{"via", f.Via != "", false}, {"delay_ms", f.DelayMS != nil, false}, {"speed_kbps", f.SpeedKbps != nil, false},
		{"technology", f.Technology != "", true}, {"count", f.Count != nil, false}, {"level_dbm", f.LevelDBM != nil, false},
		{"frequency_hz", f.FrequencyHz != 0, true}, {"above_noise_db", f.AboveNoiseDB != nil, false},
	} {
		if one.set && !slices.Contains(Kinds[i].may, one.name) {
			return fmt.Errorf("%s does not belong to %s", one.name, f.Kind)
		}
		if one.set && !one.always && f.State != Found {
			return fmt.Errorf("%s is only for what was found", one.name)
		}
	}
	return nil
}

// Square moves a point to the middle of its square.
func Square(p whereabouts.Point) whereabouts.Point {
	to := func(v float64) float64 {
		n := math.Round(v / SquareDeg)
		if n == 0 {
			return 0 // And not minus zero.
		}
		return n / 100 // Exact to the last digit, which n * 0.01 is not.
	}
	return whereabouts.Point{Latitude: to(p.Latitude), Longitude: to(p.Longitude)}
}

// Kept is a finding with where and when. Place is nil if the source did not know where it was.
type Kept struct {
	Finding Finding            `json:"finding"`
	Place   *whereabouts.Point `json:"place,omitempty"`
	FoundAt time.Time          `json:"found_at"`
}

// same reports whether a newer finding takes the place of k.
func (k Kept) same(o Kept) bool {
	here := k.Place == nil && o.Place == nil || k.Place != nil && o.Place != nil && *k.Place == *o.Place
	return here && k.Finding.Kind == o.Finding.Kind && k.Finding.FrequencyHz == o.Finding.FrequencyHz && k.Finding.Technology == o.Finding.Technology
}

// Source is something that takes part.
type Source struct {
	ID           string                `json:"id"`
	Name         string                `json:"name"`
	Kind         string                `json:"kind"`
	Simulated    bool                  `json:"simulated"`
	Since        time.Time             `json:"since"`
	LastReportAt time.Time             `json:"last_report_at"`
	Owner        authority.Attribution `json:"owner"`
	Findings     []Kept                `json:"findings"` // Newest first.
}

// State is whether it still reports.
func (s Source) State(now time.Time) string {
	switch {
	case s.LastReportAt.IsZero():
		return "waiting"
	case now.Sub(s.LastReportAt) < quietAfter:
		return "reporting"
	}
	return "quiet"
}

// lastSign is when it was heard from, or began.
func (s Source) lastSign() time.Time {
	if s.LastReportAt.IsZero() {
		return s.Since
	}
	return s.LastReportAt
}

// fresh returns s without what is too old. Its own findings stay as they are.
func (s Source) fresh(now time.Time) Source {
	s.Findings = slices.DeleteFunc(slices.Clone(s.Findings), func(k Kept) bool { return now.Sub(k.FoundAt) >= Lifetime })
	return s
}

// with returns s with a report in it.
func (s Source) with(now, foundAt time.Time, place *whereabouts.Point, found []Finding) Source {
	if foundAt.After(now) {
		foundAt = now
	}
	s = s.fresh(now)
	s.LastReportAt = now
	for _, f := range found {
		k := Kept{Finding: f, FoundAt: foundAt}
		if place != nil {
			at := Square(*place)
			k.Place = &at
		}
		if i := slices.IndexFunc(s.Findings, k.same); i >= 0 {
			if s.Findings[i].FoundAt.After(foundAt) {
				continue // It was sent late, and something newer is known.
			}
			s.Findings = slices.Delete(s.Findings, i, i+1)
		}
		s.Findings = append(s.Findings, k)
	}
	slices.SortStableFunc(s.Findings, func(a, b Kept) int { return b.FoundAt.Compare(a.FoundAt) })
	s.Findings = s.Findings[:min(len(s.Findings), mostFindings)]
	return s
}

// OnTime reports whether something found then may still be reported.
func OnTime(now, foundAt time.Time) bool {
	return foundAt.Sub(now) <= clocksDiffer && now.Sub(foundAt) <= ReportsWithin
}
