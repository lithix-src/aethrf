package discuss

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/research"
)

// Only the words of the person write into the memory, and the station carries them out by itself. The model
// has no tool for it: what strangers wrote on the internet, or a ship sent as its name, could otherwise
// become a lasting instruction.
var (
	toRemember = regexp.MustCompile(politely + `(?:(?:remember|don'?t forget|don’t forget|do not forget|keep in mind|make a note|note)\s+(?:that|this)\b|(?:remember|note|make a note)\s*:)\s*[:,]?\s*(.*)$`)
	// Without “that”, only what begins like something about the person or the station.
	toRememberMine = regexp.MustCompile(politely + `(?:remember|don'?t forget|don’t forget|keep in mind)\s+((?:my|our|i|i'm|i’m|we|we're|we’re|the)\s.*[^?\s])\s*$`)
	rememberThat   = regexp.MustCompile(`(?i)^\s*(.{3,}?)\s*[,.;:!]\s*(?:and\s+|so\s+)?(?:please\s+)?(?:remember|don'?t forget|don’t forget|keep in mind)\s+(?:that|this|it)(?:[\s,]+please)?\W*$`)
	toForget       = regexp.MustCompile(politely + `(?:forget|(?:delete|remove)\s+(?:the\s+|your\s+|my\s+)?notes?)\b\s*(.*)$`)
	toTell         = regexp.MustCompile(politely + `(?:what\s+(?:do|can)\s+you\s+remember(?:\s+about\s+(?:me|us))?|what\s+(?:did|have)\s+i\s+(?:ask|asked|tell|told)\s+you\s+to\s+remember|` +
		`(?:show|list|read|tell)\s+(?:me\s+)?(?:(?:all\s+)?(?:your|the|my)\s+notes|your\s+memory|(?:all|everything|what)\s+(?:that\s+)?you\s+remember))` + theEnd)
	courtesy = regexp.MustCompile(`(?i)[\s,]+please\W*$`)
)

// longestNote is in characters.
const longestNote = 300

// What the station did with the memory for a question.
const (
	didKeep    = "kept"
	didForget  = "forgot"
	didNothing = "nothing"
	didTell    = "told"
)

// Recalled is what of the memory belongs to an answer.
type Recalled struct {
	Notes       int      `json:"notes"`
	Lately      int      `json:"lately"`
	Discussions []string `json:"discussions"`
	Did         string   `json:"did,omitempty"`
	NoteID      string   `json:"note_id,omitempty"`
}

// TidyNote makes one line of a text, and says why it cannot be kept, if it cannot.
func TidyNote(text string) (tidy, refusal string) {
	tidy = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)), " ")
	switch {
	case tidy == "":
		return "", "There is nothing to remember in it."
	case utf8.RuneCountInString(tidy) > longestNote:
		return "", fmt.Sprintf("It is longer than %d characters. Make two of it.", longestNote)
	case research.Place(tidy):
		return "", "It looks like a position, which is not kept here. Behind a frequency write its unit, such as 131.55 MHz."
	case research.Private(tidy, nil) != research.None:
		return "", "It looks like a code or a serial number, which is not kept here."
	}
	return tidy, ""
}

// asksToRemember is what a question asks to keep. Its text is empty if the words leave that out.
func asksToRemember(q string) (text string, ok bool) {
	open := strings.HasSuffix(strings.TrimSpace(q), "?") && !politeAsk.MatchString(q)
	switch {
	case open || aQuestion.MatchString(q):
		return "", false
	case toRemember.MatchString(q):
		text = toRemember.FindStringSubmatch(q)[5]
	case toRememberMine.MatchString(q):
		text = toRememberMine.FindStringSubmatch(q)[5]
	case rememberThat.MatchString(q):
		text = rememberThat.FindStringSubmatch(q)[1]
	default:
		return "", false
	}
	return strings.TrimRight(courtesy.ReplaceAllString(text, ""), " .?!,;:"), true
}

var politeAsk = regexp.MustCompile(`(?i)^\s*(please\s+)?(can|could|would) you\b`)

// remember carries out what the words ask of the memory, and answers by itself. done is false if they ask nothing of it.
func (w *writer) remember(ctx context.Context) (done bool, err error) {
	if !w.one.memory {
		return false, nil
	}
	q := w.wanted()
	if text, ok := asksToRemember(q); ok {
		return true, w.keepNote(ctx, text)
	}
	if m := toForget.FindStringSubmatch(q); m != nil {
		return true, w.forgetNote(ctx, m[5])
	}
	if !toTell.MatchString(q) {
		return false, nil
	}
	notes, err := w.reader.Notes(ctx, journal.Holder(w.one.asker))
	if err != nil {
		return true, err
	}
	text := "I remember nothing for you yet. Say “remember that …”, and it is there in every new discussion."
	if len(notes) > 0 {
		text = "You asked me to remember this:\n" + listed(notes)
	}
	w.says(text, Recalled{Did: didTell})
	return true, nil
}

// says makes the station's own words the answer.
func (w *writer) says(text string, r Recalled) {
	r.Discussions = []string{}
	w.change(w.one, func(_ *document, t *Turn) {
		t.ByStation, t.Memory, t.Parts = true, &r, []Part{{Text: text, Kind: "text"}}
	})
}

func (w *writer) keepNote(ctx context.Context, text string) error {
	if text == "" {
		w.says("What should I remember? Say it in one sentence, such as “remember that the antenna is on the balcony”.", Recalled{Did: didNothing})
		return nil
	}
	text, refusal := TidyNote(text)
	if refusal != "" {
		w.says("I did not keep that. "+refusal, Recalled{Did: didNothing})
		return nil
	}
	n, added, err := w.station.KeepNote(ctx, w.one.asker, text)
	if no := (*authority.Refusal)(nil); errors.As(err, &no) && no.Code == "invalid_state" {
		w.says("I did not keep that, because "+no.Detail+".", Recalled{Did: didNothing})
		return nil
	}
	if err != nil {
		return err
	}
	said := "I will remember: “" + n.Text + "”. It is there in every new discussion, until you say “forget that”, with what it is about."
	if !added {
		said = "I remember that already: “" + n.Text + "”."
	}
	w.says(said, Recalled{Did: didKeep, NoteID: n.ID})
	return nil
}

// forgetNote deletes the note that fits, if there is exactly one. A person cannot get back what is gone.
func (w *writer) forgetNote(ctx context.Context, about string) error {
	notes, err := w.reader.Notes(ctx, journal.Holder(w.one.asker))
	if err != nil {
		return err
	}
	fit, all := fitting(notes, about)
	switch {
	case len(notes) == 0:
		w.says("There is nothing to forget. I remember nothing for you.", Recalled{Did: didNothing})
	case all:
		w.says("I deleted nothing, because that cannot be undone. The page has a button that deletes all of them.", Recalled{Did: didNothing})
	case len(fit) == 0:
		w.says("I deleted nothing, because no note is about that. I remember this:\n"+listed(notes), Recalled{Did: didNothing})
	case len(fit) > 1:
		w.says("I deleted nothing, because several notes fit. Which one?\n"+listed(fit), Recalled{Did: didNothing})
	default:
		if err := w.station.ForgetNote(ctx, w.one.asker, fit[0].ID); err != nil && !errors.Is(err, journal.ErrNotFound) {
			return err
		}
		w.says("I forgot this note, and it is deleted. Discussions in which it came up are still there until you delete them.", Recalled{Did: didForget})
	}
	return nil
}

// fitting are the notes that have every word that matters of what someone wants forgotten.
func fitting(notes []journal.Note, about string) (fit []journal.Note, all bool) {
	about = strings.Trim(courtesy.ReplaceAllString(about, ""), " .?!,;:“”\"")
	for _, n := range notes {
		if text := strings.ToLower(strings.TrimRight(n.Text, ".")); text != "" && strings.HasSuffix(strings.ToLower(about), text) {
			return []journal.Note{n}, false
		}
	}
	wanted := significant(about)
	if slices.Contains(wanted, "everything") || slices.Contains(strings.Fields(strings.ToLower(about)), "all") {
		return nil, true
	}
	if len(wanted) == 0 {
		return nil, false
	}
	for _, n := range notes {
		if has := significant(n.Text); !slices.ContainsFunc(wanted, func(one string) bool { return !slices.Contains(has, one) }) {
			fit = append(fit, n)
		}
	}
	return fit, false
}

func listed(notes []journal.Note) string {
	lines := make([]string, 0, len(notes))
	for _, n := range notes {
		lines = append(lines, "- "+n.Text)
	}
	return strings.Join(lines, "\n")
}

// smallWords are words that say nothing about what a sentence is about.
var smallWords = func() map[string]bool {
	out := map[string]bool{}
	for _, one := range strings.Fields(`a an the and or but if so that this these those it its is are was were be been am i you we he she they me my mine your our us them his her their
		of on in at to for from with about by as not no do does did done has have had can could would should will shall may might please what which who whom whose why how when where
		say said tell told ask asked talk talked discuss discussed mention mentioned remember remembered forget note notes earlier before yesterday last time ago discussion discussions
		any some all there here again also just now then than too very im ive`) {
		out[one] = true
	}
	return out
}()

// words are those of a text in small letters. A frequency stays one word.
func words(text string) []string {
	text = strings.NewReplacer("'", "", "’", "").Replace(strings.ToLower(text))
	all := strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' })
	out := all[:0]
	for _, one := range all {
		if one = strings.Trim(one, "."); one != "" {
			out = append(out, one)
		}
	}
	return out
}

// significant are the words that a text is about, without a plural s.
func significant(text string) (out []string) {
	for _, one := range words(text) {
		if smallWords[one] {
			continue
		}
		if len(one) > 3 && !strings.HasSuffix(one, "ss") {
			one = strings.TrimSuffix(one, "s")
		}
		if !slices.Contains(out, one) {
			out = append(out, one)
		}
	}
	return out
}
