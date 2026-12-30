package research

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

const mostQuery = 120 // Characters. A search needs a few words, and a record does not fit.

var (
	frequency = regexp.MustCompile(`(?i)\d+(\.\d+)?\s*[kmg]?hz\b`)
	place     = regexp.MustCompile(`°|\d\.\d{3,}|\d\.\d+\s*,\s*-?\d+\.\d`)
	code      = regexp.MustCompile(`(?i)\b[0-9a-f]{12,}\b`)
	word      = regexp.MustCompile(`[\p{L}\p{N}]{8,}`)
)

// Problem is why a text must not leave the station.
type Problem string

// What a text can hold that must not leave.
const (
	None     Problem = ""
	Position Problem = "position"
	Code     Problem = "code"
	Station  Problem = "station"
	Serial   Problem = "serial"
)

// Private finds what never leaves the station, whoever asks. secret are names and numbers that say
// whose station this is.
func Private(text string, secret []string) Problem {
	small := strings.ToLower(text)
	if code.MatchString(text) {
		return Code
	}
	for _, s := range secret {
		s = strings.ToLower(s)
		if s != "" && strings.Contains(small, s) {
			return Station
		}
		for _, w := range word.FindAllString(small, -1) {
			if len(s) >= 16 && strings.Contains(s, w) {
				return Serial
			}
		}
	}
	return None
}

// Place is whether a text looks like a position.
func Place(text string) bool { return place.MatchString(frequency.ReplaceAllString(text, "")) }

// Allowed tidies a search and says why it must not leave the station, if it must not.
func Allowed(query string, secret []string) (tidy, refusal string) {
	tidy = strings.Join(strings.Fields(query), " ")
	switch {
	case tidy == "":
		return "", "The search is empty."
	case utf8.RuneCountInString(tidy) > mostQuery:
		return "", "The search is too long. Use a few general words."
	case strings.Contains(tidy, "://"):
		return "", "Search for words, not for an address."
	case Place(tidy):
		return "", "It looks like a position, which never leaves the station. Behind a frequency write its unit, such as 131.55 MHz."
	}
	switch Private(tidy, secret) {
	case Code:
		return "", "It looks like a code or a serial number, which never leaves the station."
	case Station:
		return "", "It names this station, and that never leaves it."
	case Serial:
		return "", "It has a part of a serial number, which never leaves the station."
	}
	return tidy, ""
}
