package discuss

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/visual"
)

// A visual that is asked for by its name opens at once, from the records. Whatever needs more is left to
// the model, which has a tool for it.
var (
	toShow     = regexp.MustCompile(`(?i)\b(?:show|open|give me|bring up|pull up|put up|display|draw|let (?:me|us) see|i(?:'d| would) like to see|i want to see)\b(.*)$`)
	otherView  = regexp.MustCompile(`(?i)\b(next to|beside|side by side|compare|comparison|dashboard|panels?|layout|live|between|since|yesterday|table|instead of|together with)\b`)
	sentenceIn = regexp.MustCompile(`[.!?;]\s+`)
	howLong    = regexp.MustCompile(`(?i)\b(?:last|past)\s+(?:(\d{1,3}|two|three|six|twelve)\s+)?(hours?|days?|week)\b`)
	visualBy   = []struct {
		name  visual.Name
		words *regexp.Regexp
	}{
		{visual.Waterfall, regexp.MustCompile(`(?i)\bwaterfall\b`)},
		{visual.Activity, regexp.MustCompile(`(?i)\b(on[\s-](and|or|/)[\s-]off|on/off|activity)\b`)},
		{visual.Level, regexp.MustCompile(`(?i)\b(levels?|strength)\b`)},
		{visual.Spectrum, regexp.MustCompile(`(?i)\bspectrum\b`)},
	}
	inWordsOf = map[string]int{"two": 2, "three": 3, "six": 6, "twelve": 12}
)

// pictured are the arguments for showing the visual that a question names, or nil. One that needs more
// than a visual and a frequency is left to the model.
func pictured(q string, p *OnPage) json.RawMessage {
	if declined.MatchString(q) || otherView.MatchString(q) || aRange.MatchString(q) {
		return nil
	}
	all := sentenceIn.Split(q, -1)
	m := toShow.FindStringSubmatch(all[len(all)-1])
	if m == nil || len(all) == 1 && aQuestion.MatchString(q) {
		return nil
	}
	found := []visual.Name{}
	for _, v := range visualBy {
		if v.words.MatchString(m[1]) {
			found = append(found, v.name)
		}
	}
	if slices.Contains(found, visual.Activity) { // “On and off” says it better than “levels”.
		found = []visual.Name{visual.Activity}
	}
	if len(found) != 1 {
		return nil
	}
	a := map[string]any{"visual": found[0]}
	hz := tuned(q)
	if hz == 0 && thisOne.MatchString(m[1]) {
		hz = p.at()
		if hz == 0 && p != nil && p.ObservationID != "" {
			a["observation_id"] = p.ObservationID
		}
	}
	if hz > 0 {
		a["frequency_hz"] = hz
	}
	if len(a) == 1 || hz > 0 && hz < 1_000_000 {
		return nil
	}
	if m := howLong.FindStringSubmatch(q); m != nil {
		n, _ := strconv.Atoi(m[1])
		n = max(inWordsOf[strings.ToLower(m[1])], n, 1)
		switch {
		case strings.HasPrefix(strings.ToLower(m[2]), "day"):
			n *= 24
		case strings.EqualFold(m[2], "week"):
			n = 168
		}
		a["hours"] = min(n, 168)
	}
	raw, _ := json.Marshal(a)
	return raw
}
