package speech

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Words writes a sentence as it is spoken: figures, units and abbreviations as words. The
// voices know neither “98.5 MHz” nor “ADS-B”, and leave out what they do not know.
func Words(s string) string {
	s = strings.NewReplacer("−", "-", "’", "'", "“", "", "”", "", "\"", "", "…", ".", "&", " and ", "≈", "about ", "~", "about ", "/s", " per second").Replace(s)
	s = clock.ReplaceAllStringFunc(s, func(m string) string {
		p := clock.FindStringSubmatch(m)
		return hour(p[1], p[2]) + spelled(p[3])
	})
	s = date.ReplaceAllStringFunc(s, func(m string) string {
		p := date.FindStringSubmatch(m)
		month, _ := strconv.Atoi(p[2])
		if month < 1 || month > 12 {
			return m
		}
		return months[month-1] + " " + count(p[3])
	})
	s = between.ReplaceAllString(s, "$1 to $2")
	s = measured.ReplaceAllStringFunc(s, func(m string) string {
		p := measured.FindStringSubmatch(m)
		unit := units[p[2]][1]
		if p[1] == "1" {
			unit = units[p[2]][0]
		}
		return Number(p[1]) + " " + unit + p[3]
	})
	s = mixed.ReplaceAllStringFunc(s, spelled)
	s = plain.ReplaceAllStringFunc(s, Number)
	s = capitals.ReplaceAllStringFunc(s, func(m string) string {
		if asWord[m] {
			return m
		}
		return strings.TrimSpace(spelled(m))
	})
	s = signs.ReplaceAllString(s, " ")
	return beforeStop.ReplaceAllString(strings.Join(strings.Fields(s), " "), "$1")
}

var (
	between  = regexp.MustCompile(`(\d)\s*[–-]\s*(\d+(?:\.\d+)?\s*[A-Za-z%]|\d+\.\d)`)
	clock    = regexp.MustCompile(`\b(\d{1,2}):(\d{2})(?::\d{2})?(\s*[AaPp]\.?[Mm]\b)?`)
	date     = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	measured = regexp.MustCompile(`(-?\d[\d,]*(?:\.\d+)?)\s*(MHz|kHz|GHz|Hz|dBm|dB|km/h|km|kn|kt|ft|nm|NM|mph|hPa|°C|°F|°|%|min|m|s|h|GB|MB)(\b|$|[^\w])`)
	mixed    = regexp.MustCompile(`\b(?:[A-Za-z]+\d[A-Za-z\d-]*|\d+[A-Za-z]{1,3}\d[A-Za-z\d]*)\b`)
	plain    = regexp.MustCompile(`-?\d[\d,]*(?:\.\d+)?`)
	capitals = regexp.MustCompile(`\b[A-Z]{2,6}(?:-[A-Z]+)*\b`)
	signs    = regexp.MustCompile(`[^\p{L}\p{N}\s.,;:!?'-]`)

	beforeStop = regexp.MustCompile(`\s+([.,;:!?])`)

	months = strings.Fields("January February March April May June July August September October November December")
	// asWord are abbreviations that people speak as a word, or that the voices know.
	asWord = map[string]bool{"NOAA": true, "NASA": true, "FM": true, "AM": true, "TV": true, "OK": true, "UTC": false, "NOT": true, "NO": true, "AND": true, "ON": true, "OFF": true}
	units  = map[string][2]string{
		"MHz": {"megahertz", "megahertz"}, "kHz": {"kilohertz", "kilohertz"}, "GHz": {"gigahertz", "gigahertz"}, "Hz": {"hertz", "hertz"},
		"dB": {"decibel", "decibels"}, "dBm": {"D B M", "D B M"}, "km": {"kilometer", "kilometers"}, "km/h": {"kilometer per hour", "kilometers per hour"},
		"kn": {"knot", "knots"}, "kt": {"knot", "knots"}, "ft": {"foot", "feet"}, "nm": {"nautical mile", "nautical miles"}, "NM": {"nautical mile", "nautical miles"},
		"mph": {"mile per hour", "miles per hour"}, "hPa": {"hectopascal", "hectopascals"}, "°C": {"degree Celsius", "degrees Celsius"}, "°F": {"degree Fahrenheit", "degrees Fahrenheit"},
		"°": {"degree", "degrees"}, "%": {"percent", "percent"}, "min": {"minute", "minutes"}, "m": {"meter", "meters"}, "s": {"second", "seconds"}, "h": {"hour", "hours"},
		"GB": {"gigabyte", "gigabytes"}, "MB": {"megabyte", "megabytes"},
	}
	low  = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen")
	tens = strings.Fields("_ _ twenty thirty forty fifty sixty seventy eighty ninety")
)

// spelled says letters and digits one after the other, such as a call sign.
func spelled(s string) string {
	var out strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			out.WriteString(" " + low[r-'0'])
		case unicode.IsLetter(r):
			out.WriteString(" " + string(unicode.ToUpper(r)))
		}
	}
	return out.String()
}

func hour(h, m string) string {
	switch {
	case m == "00":
		return count(h) + " o'clock"
	case m[0] == '0':
		return count(h) + " oh " + low[m[1]-'0']
	}
	return count(h) + " " + count(m)
}

// Number says a figure such as -1,090.25. What is longer than a person follows is said digit by digit.
func Number(s string) string {
	s, minus := strings.CutPrefix(strings.TrimRight(s, ","), "-")
	whole, part, _ := strings.Cut(strings.ReplaceAll(s, ",", ""), ".")
	out := count(whole)
	if part != "" {
		out += " point" + spelled(part)
	}
	if minus {
		out = "minus " + out
	}
	return out
}

func count(s string) string {
	n, err := strconv.Atoi(s)
	if err != nil || n >= 1_000_000_000 || len(s) > 1 && s[0] == '0' && len(s) != 2 {
		return strings.TrimSpace(spelled(s))
	}
	return whole(n)
}

func whole(n int) string {
	join := func(big, rest int, name string) string {
		out := whole(big) + " " + name
		if rest > 0 {
			out += " " + whole(rest)
		}
		return out
	}
	switch {
	case n < 20:
		return low[n]
	case n < 100 && n%10 == 0:
		return tens[n/10]
	case n < 100:
		return tens[n/10] + " " + low[n%10]
	case n < 1000:
		return join(n/100, n%100, "hundred")
	case n < 1_000_000:
		return join(n/1000, n%1000, "thousand")
	}
	return join(n/1_000_000, n%1_000_000, "million")
}
