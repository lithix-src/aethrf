package channels

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Reading is how the words of a person are understood.
type Reading string

// The readings.
const (
	AsChannel   Reading = "channel"           // The number of a television channel on the air.
	AsNumber    Reading = "television_number" // What a television shows, such as 9.1.
	AsFrequency Reading = "frequency"
	AsName      Reading = "name"
	Unclear     Reading = "unclear"
)

// Asked is one entry, understood. Which of its fields are set depends on As.
type Asked struct {
	As     Reading
	Number int    // Of AsChannel. It may be one that does not exist.
	Shown  string // Of AsNumber.
	Hz     int64  // Of AsFrequency.
	Name   string // Of AsName, in small letters.
}

var (
	aNumber    = regexp.MustCompile(`^(\d{1,12}(?:\.\d{1,6})?) ?(hz|khz|mhz|ghz)?$`)
	aShown     = regexp.MustCompile(`^(\d{1,2})[.-](\d{1,3})$`)
	television = regexp.MustCompile(`^(?:(?:tv|television|channel|ch\.?)\s*)+`)
	radio      = regexp.MustCompile(`^(?:fm|radio|noaa|wx)\s+|\s+(?:fm|radio)$`)
	units      = map[string]float64{"hz": 1, "khz": 1e3, "mhz": 1e6, "ghz": 1e9}
)

// The lowest television channel is at 54 MHz. A number with a point below it is one that a television shows.
const lowestTelevisionMHz = 54

// Televisions once had channels up to this one. Whoever types such a number means a channel.
const oldTelevisionChannel = 69

// Understand reads what someone typed. known says whether a television shows a number for a channel in the list.
func Understand(q string, known func(shown string) bool) Asked {
	q = strings.Join(strings.Fields(strings.ToLower(q)), " ")
	text := television.ReplaceAllString(q, "")
	tv := text != q
	text = radio.ReplaceAllString(text, "")
	digits := strings.Replace(text, ",", ".", 1)
	if m := aShown.FindStringSubmatch(digits); m != nil {
		shown, major := m[1]+"."+m[2], number(m[1])
		if tv || strings.Contains(digits, "-") || major < lowestTelevisionMHz || known(shown) {
			return Asked{As: AsNumber, Shown: shown}
		}
	}
	m := aNumber.FindStringSubmatch(digits)
	if m == nil {
		if text == "" || !strings.ContainsFunc(text, func(r rune) bool { return r < '0' || r > '9' && r != '.' }) {
			return Asked{As: Unclear}
		}
		return Asked{As: AsName, Name: text}
	}
	value := number(m[1])
	switch whole := value == math.Trunc(value) && m[2] == ""; {
	case whole && (tv || value <= oldTelevisionChannel) && value < 1000:
		return Asked{As: AsChannel, Number: int(value)}
	case m[2] != "":
		return frequency(value * units[m[2]])
	case value >= 1e6:
		return frequency(value)
	case value >= 1e4: // Nothing up there can be received, so nobody means MHz.
		return frequency(value * 1e3)
	}
	return frequency(value * 1e6)
}

func number(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func frequency(hz float64) Asked {
	if hz < 1 || hz > 1e12 {
		return Asked{As: Unclear}
	}
	return Asked{As: AsFrequency, Hz: int64(math.Round(hz))}
}
