package discuss

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

const (
	mostTalks  = 5  // Earlier discussions whose first question the model is told.
	searchedIn = 20 // Those in which an earlier answer is looked for.
)

// Earlier is a discussion that has ended, as the memory has it.
type Earlier struct {
	ID, Question string
	At           int64
	turns        []Turn // Without answers if something from outside the station is in it.
	outside      bool
}

// talked are the earlier turns of a discussion but those that were about the memory itself. A note that was
// deleted must not come back with them.
func (d document) talked() (out []Turn) {
	for _, t := range d.Turns[:len(d.Turns)-1] {
		if t.Memory == nil || t.Memory.Did == "" {
			out = append(out, t)
		}
	}
	return out
}

// earlier reads the newest discussions of p but one. Those that know where people are stay out of it.
func (e *Engine) earlier(ctx context.Context, p authority.Principal, except string) ([]Earlier, error) {
	rows, err := e.reader.Earlier(ctx, journal.Holder(p), except, searchedIn)
	if err != nil {
		return nil, err
	}
	out := []Earlier{}
	for _, row := range rows {
		var d document
		if err := json.Unmarshal(row.Body, &d); err != nil {
			return nil, err
		}
		if d.placed(e.tools.GuidingTool().Name) {
			continue
		}
		d.Turns = append(d.Turns, Turn{})
		if turns := d.talked(); len(turns) > 0 {
			out = append(out, Earlier{ID: row.ID, Question: turns[0].Question, At: row.UpdatedAt, turns: turns, outside: d.fromOutside()})
		}
	}
	return out, nil
}

// aboutEarlier are the words of a question about what was said before.
var aboutEarlier = regexp.MustCompile(`(?i)\b(did|have|had) (you|we|i) (just )?(say|said|tell|told|talk|talked|discuss|discussed|ask|asked|mention|mentioned|find|found)\b|` +
	`\b(you|we|i) (said|told|talked|discussed|asked|mentioned|spoke)\b|\b(do you|you) remember\b|^\s*remember when\b|` +
	`\b(earlier|last|previous|other) (discussion|conversation|chat|talk|question|answer)\b|\blast time\b`)

var sourceMark = regexp.MustCompile(`\s?\[\d{1,3}\]`)

// quoted is what was said in the earlier discussion that a question is about, or nothing if it is about none.
func (w *writer) quoted(talks []Earlier) (text, id string) {
	q := w.wanted()
	if !aboutEarlier.MatchString(q) {
		return "", ""
	}
	about := significant(q)
	best, most := -1, 0
	for i, one := range talks {
		if one.outside {
			continue
		}
		n := 0
		for _, t := range one.turns {
			n = max(n, 2*shared(about, t.Question)+shared(about, t.text()))
		}
		if n > most || best < 0 && len(about) == 0 {
			best, most = i, n
		}
	}
	if best < 0 {
		return "No answer that you can read again here fits this question. Say so if they ask what was said.\n", ""
	}
	one := talks[best]
	var out strings.Builder
	fmt.Fprintf(&out, "The question may be about the discussion of %s. This was said there. It may be wrong or out of date, so look it up again before you rely on it, and call it something said earlier:\n", w.on(one.At, aTime))
	size := 0
	for _, t := range one.turns {
		said := sourceMark.ReplaceAllString(t.text(), "")
		if said == "" || len(about) > 0 && shared(about, t.Question)+shared(about, said) == 0 {
			continue
		}
		said, _ = shorten(said, w.most.memory/2)
		if size += len(said) + len(t.Question); size > w.most.memory && size > len(said)+len(t.Question) {
			break
		}
		fmt.Fprintf(&out, "The person: “%s”\nYou: “%s”\n", t.Question, said)
	}
	return out.String(), one.ID
}
