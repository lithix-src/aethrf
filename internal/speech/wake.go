package speech

import (
	"regexp"
	"slices"
	"strings"
)

// WakeWord is what someone says first when nobody holds a button.
type WakeWord struct {
	ID    string `json:"id"`
	Title string `json:"title"`

	sounds *regexp.Regexp
}

// Only words that the program understood every time when they were tried are here: see
// docs/plans/WP20.md. Something may be before them that is no word.
var wakeWords = []WakeWord{
	{"okay_radio", "Okay radio", waking(`(?:okay|ok|o\.? ?k\.?)[\s,.!-]+radio`)},
	{"computer", "Computer", waking(`computer`)},
}

func waking(word string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)^[\s,.]*(?:(?:um|uh|oh|ah|hey|and)[\s,.]+)?` + word + `(?:[\s,.!?:;-]+|$)`)
}

// Wakes says whether there is such a wake word.
func Wakes(id string) bool {
	return slices.ContainsFunc(wakeWords, func(w WakeWord) bool { return w.ID == id })
}

// after returns what follows the wake word in a text, and whether the text begins with it.
func after(id, text string) (string, bool) {
	i := slices.IndexFunc(wakeWords, func(w WakeWord) bool { return w.ID == id })
	if i < 0 {
		return "", false
	}
	word := wakeWords[i].sounds
	at := word.FindStringIndex(text)
	if at == nil {
		return "", false
	}
	text = text[at[1]:]
	// The program sometimes writes a short sentence twice.
	for from := range text {
		if again := word.FindStringIndex(text[from:]); again != nil && from > 0 {
			first, second := strings.Trim(text[:from], " ,.?!"), strings.Trim(text[from+again[1]:], " ,.?!")
			if strings.EqualFold(first, second) {
				return first, true
			}
		}
	}
	return text, true
}

var stops = regexp.MustCompile(`[.!?]\s+`)

// Sentences divides a text that the station wrote.
func Sentences(text string) []string {
	var out []string
	begin := 0
	for _, at := range stops.FindAllStringIndex(text, -1) {
		out, begin = append(out, text[begin:at[0]+1]), at[1]
	}
	if rest := strings.TrimSpace(text[begin:]); rest != "" {
		out = append(out, rest)
	}
	return out
}
