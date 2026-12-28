package discuss

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// What a question is about is found by its words, and not by the model: a small one does not
// decide that reliably, and asking it takes as long as an answer. A wrong guess costs a scan, or
// leaves the model with the records and its tools.
var (
	past = regexp.MustCompile(`(?i)\b(yesterday|ago|last (night|week|month|hour|time|scan|record)|(newest|latest|this|that) (scan|record|observation|recording)|earlier|recorded|history|was|were|did|have you|has been|how (does|do|did|is|was|can|could|should|would))\b`)
	now  = regexp.MustCompile(`(?i)\b(now|currently|at the moment|at present|live|on the air|near (me|us|by)|nearby)\b`)
	here = regexp.MustCompile(`(?i)\b(do|can|could) (you|we|i) (currently )?(see|hear|receive|find|pick up|get)\b|\bstrongest\b|\bare there\b|\bwhat signals\b|` +
		`\b(local|surrounding|nearby|broader|wider|all|any|other) (signals?|bands?|frequencies|sources|transmissions)\b|\b(around|close to) (me|us|here)\b|` +
		`\bvarious (sources|signals|bands)\b|\bout there\b|\bon the airwaves\b|\bfind (me )?(\w+ ){0,2}signals?\b|\bin (range|my area|the area)\b`)
	strength = regexp.MustCompile(`(?i)\b(strong|stronger|strongest|loud|loudest|unknown|unnamed|unidentified|name)\b`)
	but      = regexp.MustCompile(`(?i)\b(besides|except|excluding|other than|apart from|not|without|but|ignore|ignoring)\b`)
	at       = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?)\s*(khz|mhz|ghz)\b`)
)

// aboutNow reports whether a question is about what is on the air. An explicit wish for a new
// scan wins over words of the past, as in “it was gone yesterday, scan again”.
func aboutNow(q string) bool {
	return asksToScan.MatchString(q) && !strings.Contains(strings.ToLower(q), "newest scan") ||
		!past.MatchString(q) && (now.MatchString(q) || here.MatchString(q))
}

// place is a scan that fits a question.
type place struct {
	id    string
	at    *profile.Range
	why   string
	reads bool // Its result is a list of senders.
	// around is whether it is about what there is, and not about the strongest.
	around bool
}

var byWord = []struct {
	words *regexp.Regexp
	place place
}{
	{regexp.MustCompile(`(?i)\b(aircraft|(air)?planes?|flights?|ads-?b)\b`), place{id: "find-aircraft-messages", why: "The question is about aircraft.", reads: true}},
	{regexp.MustCompile(`(?i)\b(ships?|vessels?|boats?|ais|at sea)\b`), place{id: "find-ship-messages", why: "The question is about ships.", reads: true}},
	{regexp.MustCompile(`(?i)\b(sensors?|remotes?|thermometers?|weather stations?)\b`), place{id: "find-devices-433", why: "The question is about sensors and remotes.", reads: true}},
	{regexp.MustCompile(`(?i)\b(weather radio|noaa)( (weather|radio))*( stations?)?\b`), place{id: "find-weather-radio", why: "The question is about weather radio."}},
	{regexp.MustCompile(`(?i)\b(fm|fm radio|radio stations?)\b`), place{id: "find-fm-radio", why: "The question is about FM radio."}},
	{regexp.MustCompile(`(?i)\b(wi-?fi|bluetooth)\b`), place{id: "find-wifi-24", why: "The question is about Wi-Fi or Bluetooth."}},
}

// fits chooses the scan for a question. What it does not name, or names to leave it out, is
// everything.
func fits(q string, about About) place {
	if !but.MatchString(q) {
		hz := about.FrequencyHz
		if m := at.FindStringSubmatch(q); m != nil {
			n, _ := strconv.ParseFloat(m[1], 64)
			hz = int64(n * map[string]float64{"khz": 1e3, "mhz": 1e6, "ghz": 1e9}[strings.ToLower(m[2])])
		}
		if hz >= 1_000_000 && hz < 6_000_000_000 {
			around := profile.Around(hz)
			return place{id: profile.LookCloser, at: &around, why: "The question is about this frequency."}
		}
		var named []place
		rest := q // Without the words that are used up: a weather radio station is not one for FM.
		for _, one := range byWord {
			if one.words.MatchString(rest) {
				rest = one.words.ReplaceAllString(rest, " ")
				named = append(named, one.place)
			}
		}
		if len(named) == 1 {
			return named[0]
		}
	}
	return place{id: finder.Check, why: "The question is about everything on the air.", around: !strength.MatchString(q)}
}
