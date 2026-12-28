package same

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// MostAreas is how many areas one message can name.
const MostAreas = 31

var form = regexp.MustCompile(`^ZCZC-([A-Z]{3})-([A-Z0-9]{3})((?:-[0-9]{6}){1,31})\+([0-9]{2})([0-5][0-9])-([0-9]{3})([01][0-9]|2[0-3])([0-5][0-9])-([ -,./0-9A-Za-z]{8})-$`)

// stamp is how the API writes times.
const stamp = "2006-01-02T15:04:05.000Z"

// Read takes a header apart. It does not name the year, so now decides it: the message was
// issued at the fitting time that is nearest to it. ok is false if anything in it cannot be.
func Read(header string, now time.Time) (a evidence.Alert, ok bool) {
	f := form.FindStringSubmatch(header)
	if f == nil {
		return a, false
	}
	issued, ok := nearest(number(f[6]), number(f[7]), number(f[8]), now)
	if !ok {
		return a, false
	}
	e := eventOf(f[2])
	a = evidence.Alert{
		Header: header, Event: f[2], Title: e.title, Kind: string(e.kind), SentBy: f[1], Sender: senders[f[1]],
		Station: strings.TrimSpace(f[9]), IssuedAt: issued.Format(stamp),
		Until: issued.Add(time.Duration(number(f[4]))*time.Hour + time.Duration(number(f[5]))*time.Minute).Format(stamp),
	}
	for code := range strings.SplitSeq(f[3][1:], "-") {
		a.Areas = append(a.Areas, areaOf(code))
	}
	return a, true
}

// valid reports whether a header has the right form.
func valid(header string) bool {
	_, ok := Read(header, time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC)) // Near a leap year's every day.
	return ok
}

func nearest(day, hour, minute int, now time.Time) (best time.Time, ok bool) {
	for year := now.UTC().Year() - 1; year <= now.UTC().Year()+1; year++ {
		t := time.Date(year, 1, day, hour, minute, 0, 0, time.UTC)
		if day < 1 || t.Year() != year {
			continue // The last day of a leap year, in another one.
		}
		if !ok || t.Sub(now).Abs() < best.Sub(now).Abs() {
			best, ok = t, true
		}
	}
	return best, ok && best.Sub(now).Abs() < 190*24*time.Hour
}

// number reads digits that the form already checked.
func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
