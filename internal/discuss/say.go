package discuss

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

const (
	mostSaid     = 3   // Sentences of the answer. What the station adds comes on top.
	longSentence = 280 // In characters. A longer one ends early, and the page has the rest.

	// heard goes to the model with its rules.
	heard = "- This question was spoken, and your answer is read aloud. Answer in one or two short sentences, without lists. The page shows the sources and the details.\n"
)

var (
	fenced     = regexp.MustCompile("(?s)```.*?(```|$)")
	linked     = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	address    = regexp.MustCompile(`(https?://|www\.)\S*[^\s.,;:!?)]`)
	decoration = regexp.MustCompile("[*`#>_|]+")
	bullet     = regexp.MustCompile(`^\s*([-•*+]|\d{1,2}[.)])\s+`)
	ending     = regexp.MustCompile(`[.!?]["”')]*(\s+|$)`)
	loose      = regexp.MustCompile(`\s+([.,;:!?])`)
	shortForm  = regexp.MustCompile(`(?i)\b(e\.g|i\.e|approx|vs|no|dr|mr|mrs|st|etc)\.$`)
)

// sentences are the first ones of an answer, without marks, tables, links and source numbers.
func sentences(t Turn) []string {
	var text strings.Builder
	for _, p := range t.Parts {
		if p.Kind == "source" || p.Kind == "unknown_source" {
			continue
		}
		text.WriteString(p.Text)
	}
	var out []string
	for line := range strings.Lines(linked.ReplaceAllString(fenced.ReplaceAllString(text.String(), " "), "$1")) {
		if strings.HasPrefix(strings.TrimSpace(line), "|") || strings.Count(line, "|") > 1 && len(out) > 0 {
			line, _, _ = strings.Cut(line, "|") // A row of a table, maybe after a sentence.
		}
		line = bullet.ReplaceAllString(line, "")
		line = decoration.ReplaceAllString(address.ReplaceAllString(line, ""), "")
		line = loose.ReplaceAllString(strings.Join(strings.Fields(line), " "), "$1")
		begin := 0
		for _, at := range ending.FindAllStringIndex(line, -1) {
			if one := line[begin : at[0]+1]; !shortForm.MatchString(one) {
				out, begin = append(out, strings.TrimSpace(one)), at[1]
			}
		}
		if rest := strings.TrimSpace(line[begin:]); rest != "" {
			out = append(out, strings.TrimRight(rest, ":;, ")+".")
		}
	}
	out = slices.DeleteFunc(out, func(s string) bool {
		return !strings.ContainsFunc(s, func(r rune) bool { return r > '.' && r != '?' && r != ':' })
	})
	out = out[:min(len(out), mostSaid)]
	for i, s := range out {
		if all := []rune(s); len(all) > longSentence {
			s = string(all[:longSentence])
			if at := strings.LastIndexAny(s, ",;"); at > longSentence/2 {
				s = s[:at]
			} else if at := strings.LastIndex(s, " "); at > 0 {
				s = s[:at]
			}
			out[i] = s + "."
		}
	}
	return out
}

func spokenRule(t Turn) string {
	if t.Spoken {
		return heard
	}
	return ""
}

// aloud is what is heard of an answer that has ended. The page has the whole.
func aloud(t Turn) []string {
	switch t.State {
	case Failed:
		return []string{"There is no answer. The page says why."}
	case Answered:
	default:
		return nil // Whoever stopped it wants silence.
	}
	out := sentences(t)
	if len(out) == 0 {
		return []string{"The answer is on the page."}
	}
	// On the page such a figure is marked. Nobody can hear that.
	all := strings.Join(out, " ")
	if slices.ContainsFunc(t.Parts, func(p Part) bool { return p.Kind == "not_found" && strings.Contains(all, strings.TrimSpace(p.Text)) }) {
		out = append(out, "One figure in this is not from the station. The page marks it.")
	}
	if len(t.Proposals) > 0 {
		out = append(out, "The page has a scan for this that you can start.")
	}
	return out
}

// coming is how the station itself announces an action. It says what it asks the page to do,
// and not that it worked, because only the page finds out.
func (a Action) coming() string {
	switch {
	case !a.Starts:
		return "Press " + a.Title + " on the page."
	case a.Action == actStop:
		return "Stopping."
	case a.Action == actControl:
		return map[string]string{
			"play": "Going on.", "pause": "Paused.", "mute": "The sound is off. The station goes on receiving.", "unmute": "The sound is on.", "louder": "Louder.", "quieter": "Quieter.",
			"full_screen": "Full screen.", "start_recording": "Recording.", "stop_recording": "The recording has stopped. It is kept when the live session ends.",
		}[a.Control] + volumeIn(a)
	case a.Action == actRefresh:
		return "Looking again at everything that can be received here. It takes about 3 minutes, and longer if someone uses the radio. “Here now” on the first page shows how far it is and what is new."
	case a.Action == actListen:
		name := a.called()
		return strings.ToUpper(name[:1]) + name[1:] + ", coming up."
	case a.Action == actLive:
		return "The live view is opening."
	}
	return "Here is the recording."
}

func volumeIn(a Action) string {
	if a.Volume == nil {
		return ""
	}
	return "The volume is " + strconv.Itoa(*a.Volume) + " percent."
}

// itself answers what is only about the sound of the page, a refresh, and a spoken request, if they asked for an action and nothing else. A model would take
// many seconds to say the same.
func (w *writer) itself() bool {
	t := w.one.doc.last()
	if t.ByStation {
		return true
	}
	if t.Action == nil || !w.plain() && (!t.Spoken || !w.brief()) {
		return false
	}
	w.change(w.one, func(_ *document, t *Turn) {
		t.ByStation, t.Parts = true, []Part{{Text: t.Action.coming(), Kind: "text"}}
	})
	return true
}

// plain is whether the station has done all that was asked, and there is nothing to look up for it.
func (w *writer) plain() bool {
	a := w.one.doc.last().Action
	return a != nil && (a.Action == actControl || a.Action == actRefresh && w.brief())
}

// Sentence is one of those that are heard of an answer in a discussion of p. All counts from 1.
func (e *Engine) Sentence(ctx context.Context, p authority.Principal, id string, question, sentence int) (string, error) {
	_, d, err := e.find(ctx, p, id)
	if err != nil {
		return "", err
	}
	if question < 1 || question > len(d.Turns) || sentence < 1 || sentence > len(d.Turns[question-1].Say) {
		return "", journal.ErrNotFound
	}
	return d.Turns[question-1].Say[sentence-1], nil
}
