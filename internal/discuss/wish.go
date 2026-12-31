package discuss

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/page"
)

// What someone wants done on the page is found by the words, like a question about now: a small
// model takes a minute for it, and may refuse. A question about playing, such as “what can I
// listen to?”, is none. What is not recognized is left to the model, which has a tool for it.
var (
	aQuestion = regexp.MustCompile(`(?i)^\s*(what|which|who|whose|why|how|when|where|is|are|was|were|did|do|does|has|have)\b`)
	declined  = regexp.MustCompile(`(?i)\b(don'?t|don’t|do not|never|not|without)\b`)

	toStop = regexp.MustCompile(`(?i)^\s*(please\s+)?((can|could|would) you\s+)?(please\s+)?(stop|end|turn off|silence|mute)(\s+(it|this|that|the|playing|listening|looking|refresh|refreshing|live|music|sound|radio|audio|station|view|session|receiver|please|now))*\W*$`)
	toOpen = regexp.MustCompile(`(?i)^\s*(please\s+)?((can|could|would) you\s+)?(please\s+)?(open|go to|take me to|switch to)\s+(the\s+|my\s+)?(\w+)(\s+(page|screen|tab))?(\s+please)?\W*$`)
	// Only what is about everything that arrives here, and not “refresh the page”.
	toRefresh = regexp.MustCompile(`(?i)^\s*(please\s+)?((can|could|would) you\s+)?(please\s+)?(` +
		`refresh(\s+(it all|(all\s+)?(of\s+)?(the\s+)?(everything|all|signals?|channels?|stations?|lists?|bands?|what(ever)?( signals?)? (arrives|is|we have|we get|can be received))))?|` +
		`(look|check)( again)?( at| for)? everything again|(look|check) again (at |for )?everything` +
		`)([\s,]+(available|that|arrives|around|near|here|us|me|now|again|please))*\W*$`)
	toPlay = regexp.MustCompile(`(?i)\bplay\b|\blisten to\b|\btune (in )?to\b|\bput on\b|\blet (me|us) (hear|listen)\b|\b(can|could) (i|we) (please )?(hear|listen)\b|\b(want|like|love) to (hear|listen)\b`)
	toKeep = regexp.MustCompile(`(?i)^\s*(please\s+)?((can|could|would) you\s+)?(please\s+)?record\b`)
	saved  = regexp.MustCompile(`(?i)\b(recordings?|recorded|play ?back)\b`)
	toLive = regexp.MustCompile(`(?i)\bgo live\b|\b(show|watch|see|read|follow|start|open)\b.*\blive\b|\blive view\b`)

	// On a boat, channel 16 is a call to others. So “play channel 16” alone is not taken for television.
	television  = regexp.MustCompile(`(?i)\b(tv|television)\b`)
	toWatch     = regexp.MustCompile(`(?i)\b(watch|see|show|put on|turn on|switch to)\b`)
	aChannel    = regexp.MustCompile(`(?i)\bchannel\s+(\d+(?:\.\d+)?)\b`)
	otherwise   = regexp.MustCompile(`(?i)\b(wi-?fi|bluetooth|marine|vhf|ais|ham|cb|weather)\b`)
	aboutTheAir = regexp.MustCompile(`(?i)\b(bands?|signals?|stations|channels|spectrum|levels?)\b`)

	fromSpace = regexp.MustCompile(`(?i)\b(iss|space station|sstv)\b`)
	toLook    = regexp.MustCompile(`(?i)\b(look for|receive|get)\b`)

	thatOne  = regexp.MustCompile(`(?i)\b(that|this|it|same|again)\b`)
	weather  = regexp.MustCompile(`(?i)\b(weather|noaa)\b`)
	anyRadio = regexp.MustCompile(`(?i)\b(fm|radio|music|stations?|broadcast|strongest)\b`)
	sensors  = regexp.MustCompile(`(?i)\b(sensors?|remotes?|devices?)\b`)
	aRange   = regexp.MustCompile(`(?i)\d+(\.\d+)?( [mk]?hz)?\s*(to|and|-|–)\s*\d+(\.\d+)?\s*[mk]?hz`)
	figureIn = regexp.MustCompile(`(?i)\b(\d{2,4}(?:\.\d{1,3})?)(\s*am\b)?`)
)

// screens are the pages that the agent can lead to, by the words for them.
var screens = func() map[string]string {
	out := map[string]string{"models": "settings/models"}
	for _, s := range page.Screens {
		if s.Of == "" && s.Name != "look" {
			out[s.Name] = s.Name
		}
		for _, word := range s.Words {
			out[word] = s.Name
		}
	}
	return out
}()

// wish is what a question asks the page to do. Hz is 0 if it names no frequency.
type wish struct {
	do   string // One of the actions, or empty.
	hz   int64
	kind string // Whose messages.
	page string
	any  bands.Type // The strongest station of this kind.
	last bool       // The one that was talked about.
	why  string     // Why it is not possible, if the words already say so.

	name    string // What the station is called, if it was found by that.
	program int    // Of a television channel.
	control string // One of page.Controls.
	volume  *int
}

func wished(q string) wish {
	if aQuestion.MatchString(q) || declined.MatchString(q) {
		return wish{}
	}
	if toStop.MatchString(q) {
		return wish{do: actStop}
	}
	if m := toOpen.FindStringSubmatch(q); m != nil {
		word := strings.ToLower(m[7])
		// A map is a visual, which leaves the person where they are.
		if page := screens[word]; page != "" && word != "map" && word != "live" {
			return wish{do: actOpen, page: page}
		}
	}
	if toRefresh.MatchString(q) {
		return wish{do: actRefresh}
	}
	hz, why, screen := channelIn(q)
	if !screen {
		hz = tuned(q)
	}
	switch {
	case fromSpace.MatchString(q) && (toLook.MatchString(q) || toLive.MatchString(q)):
		return wish{do: actLive, hz: hz, kind: picturesKind}
	case why != "":
		return wish{do: actListen, why: why}
	case toKeep.MatchString(q) && (channel(hz) > 0 || thatOne.MatchString(q)):
		return wish{do: keepSound, hz: hz, last: hz == 0}
	case (toPlay.MatchString(q) || toWatch.MatchString(q)) && saved.MatchString(q):
		w := wish{do: actRecording, hz: hz}
		if television.MatchString(q) {
			w.any = bands.TVBroadcast
		}
		return w
	case hz > 0 && player(hz) == "video" && (screen || toWatch.MatchString(q)):
		return wish{do: actListen, hz: hz}
	case television.MatchString(q) && (toWatch.MatchString(q) || toPlay.MatchString(q)) && !aboutTheAir.MatchString(q):
		return wish{do: actListen, any: bands.TVBroadcast}
	case toPlay.MatchString(q):
		w := wish{do: actListen, hz: hz}
		switch {
		case hz > 0:
		case thatOne.MatchString(q):
			w.last = true
		case weather.MatchString(q):
			w.any = bands.WeatherRadio
		case anyRadio.MatchString(q):
			w.any = bands.FMBroadcast
		default: // “Play a game”, or something that only the model understands.
			return wish{}
		}
		return w
	case toLive.MatchString(q):
		return wish{do: actLive, hz: hz, kind: whose(q, hz)}
	}
	return wish{}
}

// whose is the kind of message that a question or a frequency is about.
func whose(q string, hz int64) string {
	for i, kind := range []string{bands.ReadAircraft, bands.ReadShips} {
		if byWord[i].words.MatchString(q) {
			return kind
		}
	}
	if sensors.MatchString(q) {
		return bands.ReadDevices
	}
	for _, r := range bands.Readings {
		if hz > 0 && r.Near(hz) {
			return r.Kind
		}
	}
	return ""
}

// tuned finds a frequency in the words of a person, who says “90.3” and rarely “90.3 MHz”.
func tuned(q string) int64 {
	if m := at.FindStringSubmatch(q); m != nil {
		return hertz(m[1], strings.ToLower(m[2]))
	}
	first := int64(0)
	for _, m := range figureIn.FindAllStringSubmatch(q, -1) {
		if m[2] != "" {
			return hertz(m[1], "khz")
		}
		hz := hertz(m[1], "mhz")
		if sounds(hz) > 0 {
			return hz
		}
		if first == 0 && strings.Contains(m[1], ".") {
			first = hz
		}
	}
	return first
}

func hertz(digits, unit string) int64 {
	n, _ := strconv.ParseFloat(digits, 64)
	return int64(n*map[string]float64{"khz": 1e3, "mhz": 1e6, "ghz": 1e9}[unit] + 0.5)
}

// channelIn finds the number of a television channel. Why says what is wrong with the number.
func channelIn(q string) (hz int64, why string, ok bool) {
	m := aChannel.FindStringSubmatch(q)
	if m == nil || !television.MatchString(q) && (otherwise.MatchString(q) || !toWatch.MatchString(q) && !toKeep.MatchString(q)) {
		return 0, "", false
	}
	if strings.Contains(m[1], ".") {
		return 0, "Channel " + m[1] + " is the number that a television shows. " + theOtherNumber, true
	}
	n, _ := strconv.Atoi(m[1])
	c, ok := bands.TelevisionChannel(n)
	if !ok {
		return 0, "There is no television channel " + m[1] + " on the air. They go from " + airChannels + ".", true
	}
	return c.MiddleHz, "", true
}

const airChannels = "2 to 36"

const theOtherNumber = "The station needs the number on the air, " + airChannels + ", which is often another one. " +
	"The page Find shows the channels that arrive here, and the player shows both numbers."

// sounds is the channel to play for a frequency, or 0. It decides together with player.
func sounds(hz int64) int64 {
	if bands.Playable(hz) {
		return hz
	}
	channel, _ := bands.Channel(hz)
	return channel
}

// channel is what to tune to for the sound or the picture at a frequency, or 0.
func channel(hz int64) int64 {
	if playing := sounds(hz); playing > 0 {
		return playing
	}
	c, _ := bands.TelevisionAt(hz)
	return c.MiddleHz
}

// player is what plays the content of a frequency, or nothing. The page has one for each name.
func player(hz int64) string {
	switch {
	case sounds(hz) > 0:
		return "audio"
	case channel(hz) > 0:
		return "video"
	}
	return ""
}

// station names what is played at a frequency.
func station(hz int64) string {
	if c, ok := bands.TelevisionAt(hz); ok && player(hz) == "video" {
		return "television channel " + strconv.Itoa(c.Number)
	}
	return mhz(hz)
}

// named is the last station of this discussion that can be played, or 0.
func (d document) named() int64 {
	for _, t := range slices.Backward(d.Turns) {
		if t.Action != nil && player(t.Action.FrequencyHz) != "" {
			return t.Action.FrequencyHz
		}
		for _, said := range []string{t.Question, t.text()} {
			for _, m := range figureIn.FindAllStringSubmatch(aRange.ReplaceAllString(said, " "), -1) {
				if hz := sounds(hertz(m[1], "mhz")); hz > 0 && strings.Contains(m[1], ".") {
					return hz
				}
			}
		}
	}
	return channel(d.About.FrequencyHz)
}
