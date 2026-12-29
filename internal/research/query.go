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

// Allowed tidies a search and says why it must not leave the station, if it must not.
// secret are names and numbers that say whose station this is.
func Allowed(query string, secret []string) (tidy, refusal string) {
	tidy = strings.Join(strings.Fields(query), " ")
	small := strings.ToLower(tidy)
	switch {
	case tidy == "":
		return "", "The search is empty."
	case utf8.RuneCountInString(tidy) > mostQuery:
		return "", "The search is too long. Use a few general words."
	case strings.Contains(small, "://"):
		return "", "Search for words, not for an address."
	case place.MatchString(frequency.ReplaceAllString(tidy, "")):
		return "", "It looks like a position, which never leaves the station. Behind a frequency write its unit, such as 131.55 MHz."
	case code.MatchString(tidy):
		return "", "It looks like a code or a serial number, which never leaves the station."
	}
	for _, s := range secret {
		s = strings.ToLower(s)
		if s != "" && strings.Contains(small, s) {
			return "", "It names this station, and that never leaves it."
		}
		for _, w := range word.FindAllString(small, -1) {
			if len(s) >= 16 && strings.Contains(s, w) {
				return "", "It has a part of a serial number, which never leaves the station."
			}
		}
	}
	return tidy, ""
}
