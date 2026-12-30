package discuss

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/lithix-src/aetherrf/internal/bands"
)

// known is a station that the list of channels has: under the name that an owner gave it, or under what it
// says about itself. There is no other list of names, so nobody can be led to a wrong place by one.
type known struct {
	hz      int64
	kind    bands.Type
	name    string
	sent    string // What it calls itself, if an owner calls it something else.
	number  string // What a television shows, such as 9.1.
	program int    // Of a television channel. 0 is the first.
	arrives bool
}

// title is how a person is told about it.
func (k known) title() string {
	name := strings.TrimSpace(k.number + " " + k.name)
	if name == "" {
		return station(k.hz)
	}
	return name + ", " + station(k.hz)
}

func (w *writer) stations(ctx context.Context) ([]known, error) {
	text, ok, err := w.lookUp(ctx, "aetherrf_list_channels", arguments("limit", 50))
	if err != nil || !ok {
		return nil, err
	}
	type channel struct {
		Hz       int64  `json:"frequency_hz"`
		Name     string `json:"name"`
		SentName string `json:"sent_name"`
		State    string `json:"state"`
		Programs []struct {
			Number  int    `json:"number"`
			Channel string `json:"channel"`
			Name    string `json:"name"`
		} `json:"programs"`
	}
	var list struct {
		Kinds []struct {
			Type       bands.Type `json:"type"`
			Channels   []channel  `json:"channels"`
			Unreadable []channel  `json:"unreadable"`
		} `json:"kinds"`
	}
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		return nil, err
	}
	var out []known
	for _, k := range list.Kinds {
		for _, c := range slices.Concat(k.Channels, k.Unreadable) {
			one := known{hz: c.Hz, kind: k.Type, name: c.Name, arrives: slices.Contains([]string{"here", "missed", "old"}, c.State)}
			for _, p := range c.Programs {
				two := one
				two.name, two.number, two.program = p.Name, p.Channel, p.Number
				out = append(out, two)
			}
			switch {
			case len(c.Programs) == 0:
				one.sent = c.SentName
			case c.Name == c.SentName: // It is that of the first program, which is there already.
				one.name = ""
			}
			out = append(out, one)
		}
	}
	return out, nil
}

// calling is how someone calls a station.
type calling struct {
	words string
	sure  bool   // They mean a station, so it is said if none is called so.
	with  string // The player that they want, or empty.
}

const anEnd = `(?:\s+(?:please|now|again|for me|for us|here|live|on the (?:radio|tv|television)))*\W*$`

var (
	toConnect = regexp.MustCompile(politely + `(?:(?:connect|hook|tune|patch)\s+(?:us|me)\s+(?:(?:up|in|through|over)\s+)?(?:to|on|onto|with)|put\s+(?:us|me)\s+(?:through\s+to|on\s+to|onto|on)|(?:connect|tune in)\s+(?:to|with))\s+(.+?)` + anEnd)
	toCall    = regexp.MustCompile(`(?i)\b(play|listen to|hear|tune (?:in )?to|put on|watch|switch to|turn on|record)\s+(.+?)` + anEnd)
	fillers   = regexp.MustCompile(`(?i)^(?:the|a|an|our|my|target|station|channel|radio|called|named|on|to|tv|television|program)\s+`)
	trailing  = regexp.MustCompile(`(?i)\s+(?:station|channel|radio|program|tv|television|fm)$`)
	forTV     = regexp.MustCompile(`(?i)\b(tv|television|watch|see)\b`)
	forSound  = regexp.MustCompile(`(?i)\b(fm|radio|listen|hear)\b`)
	onlyDigit = regexp.MustCompile(`(?i)^\s*[\d.,\s]+(?:[mk]?hz|fm|am)?\s*$`)
	inDigits  = regexp.MustCompile(`^(\d{1,2})\s*(?:[.-]|dash|point)\s*(\d{1,2})$`)
	weatherNo = regexp.MustCompile(`(?i)\b(?:wx|(?:weather|noaa)(?:\s+radio)?\s+channel)\s*([1-7])\b`)
	forCalls  = regexp.MustCompile(`(?i)\b(marine|vhf|ham|cb|two-?way|walkie|frs|gmrs|airband|police|fire)\b`)
)

// wx are the channels of weather radio, by the numbers on such radios.
var wx = []int64{162_550_000, 162_400_000, 162_475_000, 162_425_000, 162_450_000, 162_500_000, 162_525_000}

// common are words that people use for any station. Alone they name none.
var common = map[string]bool{
	"music": true, "radio": true, "station": true, "stations": true, "channel": true, "something": true, "anything": true, "news": true, "tv": true, "television": true,
	"weather": true, "noaa": true, "fm": true, "live": true, "it": true, "this": true, "that": true, "one": true, "the": true, "a": true, "some": true, "again": true, "strongest": true,
	"broadcast": true, "sound": true, "recording": true, "recordings": true, "last": true, "newest": true, "latest": true, "my": true, "on": true, "of": true, "ones": true, "same": true, "back": true, "game": true,
}

// called finds how a question calls a station, and what is left of “connect us to” for the rest.
func called(q string) (c calling, rest string) {
	switch {
	case forTV.MatchString(q) && !forSound.MatchString(q):
		c.with = "video"
	case forSound.MatchString(q) && !forTV.MatchString(q):
		c.with = "audio"
	}
	if m := toConnect.FindStringSubmatch(q); m != nil {
		c.words, c.sure = m[len(m)-1], true
		rest = "play " + c.words
		if aChannel.MatchString(q) && !otherwise.MatchString(q) {
			rest = "watch " + c.words
		}
	} else if m := toCall.FindStringSubmatch(q); m != nil && !saved.MatchString(q) {
		c.words = m[2]
	}
	for before := ""; before != c.words; {
		before = c.words
		c.words = strings.TrimSpace(fillers.ReplaceAllString(c.words+" ", ""))
	}
	for trailing.MatchString(c.words) && onlyCommon(trailing.FindString(c.words)) && !onlyCommon(trailing.ReplaceAllString(c.words, "")) {
		c.words = trailing.ReplaceAllString(c.words, "")
	}
	if onlyCommon(c.words) || onlyDigit.MatchString(c.words) && onScreen(c.words) == "" || len(strings.Fields(c.words)) > 6 {
		c.words = ""
	}
	return c, rest
}

// onScreen is the number that a television shows for a program, such as 9.1. From 70 on it is FM radio.
func onScreen(words string) string {
	m := inDigits.FindStringSubmatch(words)
	if m == nil {
		return ""
	}
	if major, _ := strconv.Atoi(m[1]); major >= 70 {
		return ""
	}
	return m[1] + "." + m[2]
}

func onlyCommon(words string) bool {
	return !slices.ContainsFunc(strings.Fields(strings.ToLower(words)), func(s string) bool { return !common[strings.Trim(s, ".,!?")] })
}

// plain leaves only letters and digits, so that “K-Rock”, “k rock” and “K R O C K” are the same.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

// call is a name without what tells a sender from its sisters: KQED, KQED TV and KQED-FM are one call.
func call(name string) string {
	name = strings.ReplaceAll(name, "-", " ")
	for trailing.MatchString(name) {
		name = trailing.ReplaceAllString(name, "")
	}
	return plain(name)
}

// matching are the stations that fit best: called so, else beginning so, else with it in their name.
func matching(all []known, c calling) []known {
	if number := onScreen(c.words); number != "" {
		return slices.DeleteFunc(slices.Clone(all), func(k known) bool { return k.number != number })
	}
	want, loose := call(c.words), plain(c.words)
	if want == "" {
		return nil
	}
	for _, fits := range []func(k known) bool{
		func(k known) bool {
			return plain(k.name) == loose || plain(k.number+k.name) == loose || plain(k.sent) == loose
		},
		func(k known) bool { return call(k.name) == want || call(k.sent) == want },
		func(k known) bool { return len(want) > 2 && strings.HasPrefix(call(k.name), want) },
		func(k known) bool { return len(want) > 2 && strings.Contains(call(k.name), want) },
	} {
		var found []known
		for _, k := range all {
			if k.name != "" && fits(k) { // Without a name there is nothing that could fit.
				found = append(found, k)
			}
		}
		if len(found) > 0 {
			return alike(all, found)
		}
	}
	return nil
}

// alike adds the sisters of an only match, such as the television of a radio station with the same call.
func alike(all, found []known) []known {
	for _, k := range all {
		if k.name != "" && call(k.name) == call(found[0].name) && !slices.Contains(found, k) {
			found = append(found, k)
		}
	}
	return found
}

// byName finds the stations that are called so. Only if fits is 1 there is one, and otherwise why says that
// there is none or that there are several, and which. Nobody guesses.
func (w *writer) byName(ctx context.Context, c calling) (one known, fits int, why string, err error) {
	all, err := w.stations(ctx)
	if err != nil {
		return known{}, 0, "", err
	}
	found := matching(all, c)
	only := func(fit func(k known) bool) {
		if some := slices.DeleteFunc(slices.Clone(found), func(k known) bool { return !fit(k) }); len(some) > 0 {
			found = some
		}
	}
	if c.with != "" {
		only(func(k known) bool { return player(k.hz) == c.with })
	}
	if len(found) > 1 && !slices.ContainsFunc(found, func(k known) bool { return k.hz != found[0].hz }) {
		only(func(k known) bool { return strings.EqualFold(k.name, c.words) }) // KQED and KQED+ on one channel.
	}
	switch {
	case len(found) == 1:
		return found[0], 1, "", nil
	case len(found) > 1:
		return known{}, len(found), fmt.Sprintf("Several stations fit “%s”: %s. Ask which one they mean.", c.words, titles(found)), nil
	case onScreen(c.words) != "":
		return known{}, 0, "Channel " + c.words + " is the number that a television shows, and no channel with it was received here in the last days. " + theOtherNumber, nil
	}
	why = "No station called “" + c.words + "” is known here."
	if forCalls.MatchString(c.words) {
		why += " If it is a channel on which people call each other, it is not for the public, and the station never plays it."
	}
	if named := slices.DeleteFunc(slices.Clone(all), func(k known) bool { return k.name == "" }); len(named) > 0 {
		why += " Known by name are: " + titles(named) + "."
	} else {
		why += " No station has a name here yet."
	}
	return known{}, 0, why + " A station gets its name when it is received and says it, or from the owner on the page Find. Its frequency works without a name.", nil
}

func titles(some []known) string {
	var out []string
	for _, k := range some[:min(len(some), 8)] {
		out = append(out, k.title())
	}
	return strings.Join(out, "; ")
}

// nameOf is what the station at a frequency is called, or nothing.
func (w *writer) nameOf(ctx context.Context, hz int64) (string, error) {
	all, err := w.stations(ctx)
	for _, k := range slices.Backward(all) { // That of an owner comes after those of the programs.
		if k.hz == hz && k.name != "" && k.program == 0 {
			return k.name, err
		}
	}
	return "", err
}

func (w *wish) of(k known) {
	w.do, w.hz, w.program = cmp.Or(w.do, actListen), k.hz, k.program
	w.name = strings.TrimSpace(k.number + " " + k.name)
}

var toNext = regexp.MustCompile(politely + `(?:(?:play|go to|switch to|tune to|skip to|try|give me|put on|connect (?:us|me) to)\s+)?(?:the\s+)?(next|previous|prior)\s+(?:station|channel|one)` + theEnd)

// next is the station beside the one that plays, among those of its kind that arrive.
func (w *writer) next(ctx context.Context, back bool) (known, string, error) {
	from := w.playing()
	if from == 0 {
		return known{}, "No station plays here now, so there is no next one. Ask which station they want.", nil
	}
	all, err := w.stations(ctx)
	if err != nil {
		return known{}, "", err
	}
	here := map[int64]known{}
	for _, k := range slices.Backward(all) {
		if k.arrives && player(k.hz) == player(from) && bands.At(k.hz).Type == bands.At(from).Type {
			here[k.hz] = known{hz: k.hz, kind: k.kind}
		}
	}
	var order []int64
	for hz := range here {
		if hz != from {
			order = append(order, hz)
		}
	}
	if len(order) == 0 {
		return known{}, "No other station of this kind arrives here, as far as the newest look shows. A new look is on the page Find.", nil
	}
	slices.Sort(order)
	at, _ := slices.BinarySearch(order, from)
	if back {
		at += len(order) - 1
	}
	return here[order[at%len(order)]], "", nil
}

// weatherChannel is the frequency of a numbered channel of weather radio, or 0.
func weatherChannel(q string) int64 {
	m := weatherNo.FindStringSubmatch(q)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return wx[n-1]
}
