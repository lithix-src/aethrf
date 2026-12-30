package speech

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The program writes “ninety point three” in words at times, and everything that looks for a
// frequency looks for figures. Only what is surely a frequency or a channel is changed, so “two
// planes” stays as it was said.
var (
	numeral  = `(?:zero|oh|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|forty|fifty|sixty|seventy|eighty|ninety|hundred)`
	numerals = numeral + `(?:(?:[\s,-]+|\s+and\s+)` + numeral + `)*`
	pointed  = regexp.MustCompile(`(?i)\b(` + numerals + `),?\s+point\s+(` + numerals + `)\b`)
	halfway  = regexp.MustCompile(`(?i)\b(\d+)\s+point\s+(\d+|` + numerals + `)\b`)
	withUnit = regexp.MustCompile(`(?i)\b(` + numerals + `)(\s+(?:mega|kilo)hertz)\b`)
	numbered = regexp.MustCompile(`(?i)\b(channel\s+)(` + numerals + `)\b`)
	spoken   = regexp.MustCompile(`(?i)(\d)\s*mega\s?hertz\b`)
)

// Figures writes frequencies and channels that were spoken as figures.
func Figures(s string) string {
	s = pointed.ReplaceAllStringFunc(s, func(m string) string {
		p := pointed.FindStringSubmatch(m)
		return digits(p[1]) + "." + digits(p[2])
	})
	s = halfway.ReplaceAllStringFunc(s, func(m string) string {
		p := halfway.FindStringSubmatch(m)
		if p[2][0] < '0' || p[2][0] > '9' {
			p[2] = digits(p[2])
		}
		return p[1] + "." + p[2]
	})
	s = withUnit.ReplaceAllStringFunc(s, func(m string) string {
		p := withUnit.FindStringSubmatch(m)
		return digits(p[1]) + p[2]
	})
	s = numbered.ReplaceAllStringFunc(s, func(m string) string {
		p := numbered.FindStringSubmatch(m)
		return p[1] + digits(p[2])
	})
	return spoken.ReplaceAllString(s, "$1 MHz")
}

// digits joins number words as people say frequencies: “one sixty two” is 162, and “one hundred
// sixty two” too.
func digits(s string) string {
	out, group := "", 0 // group is a number that may still grow.
	open := false
	flush := func() {
		if open {
			out += strconv.Itoa(group)
		}
		group, open = 0, false
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return r < 'a' || r > 'z' }) {
		if w == "and" {
			continue
		}
		if w == "oh" {
			w = "zero"
		}
		n := slices.Index(low, w)
		if t := slices.Index(tens, w); t > 0 {
			n = t * 10
		}
		switch {
		case w == "hundred":
			group, open = max(group, 1)*100, true
			continue
		case open && group >= 100 && group%100 == 0 && n > 0,
			open && group >= 20 && group%10 == 0 && n > 0 && n < 10:
			group += n
		default:
			flush()
			group, open = n, true
		}
	}
	flush()
	return out
}
