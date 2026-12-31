package mesh

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// mostSignals is how many frequencies the newest findings of a source have.
const mostSignals = 5

var throughWords = map[string]string{"cellular": "over mobile data", "wifi": "over Wi-Fi", "wired": "over a cable", "other": "over something else"}

var basisWords = map[string]string{"device": ", as the device says", "person": ", as a person said"}

// After returns what was found after a time, newest first.
func (s Source) After(from time.Time) []Kept {
	return slices.DeleteFunc(slices.Clone(s.Findings), func(k Kept) bool { return !k.FoundAt.After(from) })
}

// Newest returns the first of each kind, and for signals the first of a few frequencies. found is newest first.
func Newest(found []Kept) []Kept {
	var out []Kept
	signals := 0
	for _, k := range found {
		if slices.ContainsFunc(out, func(o Kept) bool {
			return o.Finding.Kind == k.Finding.Kind && o.Finding.FrequencyHz == k.Finding.FrequencyHz
		}) {
			continue
		}
		if k.Finding.Kind == Signal {
			if signals++; signals > mostSignals {
				continue
			}
		}
		out = append(out, k)
	}
	return out
}

// InWords says a finding so that nobody can take “could not look” for “nothing”.
func (f Finding) InWords() string {
	title := Kinds[slices.IndexFunc(Kinds, func(k Kind) bool { return k.Name == f.Kind })].Title
	if f.Kind == Signal {
		title = "Signal at " + strconv.FormatFloat(float64(f.FrequencyHz)/1e6, 'f', -1, 64) + " MHz"
	}
	said := []string{}
	add := func(format string, v any) { said = append(said, fmt.Sprintf(format, v)) }
	switch f.State {
	case NotLooked:
		add("%s", "it could not look, so nobody knows")
	case Nothing:
		add("%s", "none")
	default:
		if f.Count != nil {
			add("%d", *f.Count)
		} else {
			add("%s", "yes")
		}
	}
	if f.Via != "" {
		add("%s", throughWords[f.Via])
	}
	if f.Technology != "" {
		add("%s", strings.ToUpper(f.Technology))
	}
	if f.DelayMS != nil {
		add("the station answered in %d ms", *f.DelayMS)
	}
	if f.SpeedKbps != nil {
		add("about %d kbit/s", *f.SpeedKbps)
	}
	if f.LevelDBM != nil {
		add("the strongest %g dBm", *f.LevelDBM)
	}
	if f.AboveNoiseDB != nil {
		add("%g dB above the noise", *f.AboveNoiseDB)
	}
	return title + ": " + strings.Join(said, ", ") + basisWords[f.Basis] + "."
}
