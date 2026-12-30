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

	after func(text string) int // Where a text goes on after it, or -1 if it does not begin with it.
}

// wakeWords are the name of the agent, and words that the program understood every time when they
// were tried: see docs/plans/WP20.md.
func wakeWords(name string) []WakeWord {
	return []WakeWord{
		{Named, name, func(text string) int { return called(name, text) }},
		{"okay_radio", "Okay radio", okayRadio},
		{"computer", "Computer", computer},
	}
}

var okayRadio, computer = waking(`(?:okay|ok|o\.? ?k\.?)[\s,.!-]+radio`), waking(`computer`)

// Something may be before it that is no word.
func waking(word string) func(string) int {
	is := regexp.MustCompile(`(?i)^[\s,.]*(?:(?:um|uh|oh|ah|hey|and)[\s,.]+)?` + word + `(?:[\s,.!?:;-]+|$)`)
	return func(text string) int {
		if at := is.FindStringIndex(text); at != nil {
			return at[1]
		}
		return -1
	}
}

// Wakes says whether there is such a wake word.
func Wakes(id string) bool {
	return slices.ContainsFunc(wakeWords(""), func(w WakeWord) bool { return w.ID == id })
}

// after returns what follows the wake word in a text, and whether the text begins with it.
func after(id, name, text string) (string, bool) {
	words := wakeWords(name)
	i := slices.IndexFunc(words, func(w WakeWord) bool { return w.ID == id })
	if i < 0 {
		return "", false
	}
	word := words[i].after
	at := word(text)
	if at < 0 {
		return "", false
	}
	text = text[at:]
	// The program sometimes writes a short sentence twice.
	for from := range text {
		if from == 0 || text[from-1] != ' ' {
			continue
		}
		if again := word(text[from:]); again >= 0 {
			first, second := strings.Trim(text[:from], " ,.?!"), strings.Trim(text[from+again:], " ,.?!")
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
