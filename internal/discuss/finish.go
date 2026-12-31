package discuss

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/models"
)

// insist asks a model that said nothing for its answer: first as before, and then without tools
// and, where that can be asked for, without thinking. The reason is mostly in what it thought.
func (w *writer) insist(got models.Reply) {
	w.again++
	w.log.Write(logs.ModelAskedAgain, logs.Fields{
		Connection: w.one.model.Name, Reason: "no_text", Count: w.again,
		Detail: fmt.Sprintf("It thought %d characters. Cut off at its limit: %t.", len(got.Thought), got.Cut),
	})
	more := " If a source is still missing, use a tool."
	if w.again == mostAgain || got.Cut {
		w.again, w.tools, w.direct, more = mostAgain, nil, got.Thought != "", ""
	}
	if w.tools == nil {
		more = ""
	}
	w.talk = append(w.talk, models.Message{Role: "user", Content: "You ended without writing anything, so I see no answer. Write your answer to my question now, from the sources above." + more})
}

// silence says why there is no answer, as far as the server tells.
func silence(got models.Reply, most int) string {
	switch {
	case got.Cut && got.Thought != "":
		return fmt.Sprintf("The model spent all %d tokens of its answer on thinking, also when it was asked again.", most)
	case got.Thought != "":
		return "The model only thought and wrote no answer, also when it was asked again."
	}
	return "The model ended without writing anything, also when it was asked again."
}

// garbled is whether the server failed to read a tool call that the model wrote. Ollama says
// “XML syntax error” then. The model writes something else the next time.
func garbled(err error) bool {
	f := (*models.Failure)(nil)
	return errors.As(err, &f) && f.Reason == "server_error" && strings.Contains(strings.ToLower(f.Detail), "syntax error")
}

func (w *writer) finish(ctx context.Context, got models.Reply) error {
	w.cutShort(got)
	text := tidy(got.Text)
	if text == "" {
		return &models.Failure{Reason: "no_text", Detail: silence(got, w.one.limits.Count(limits.ReplyTokens))}
	}
	if w.offer != nil && len(w.one.doc.Turns[len(w.one.doc.Turns)-1].Proposals) == 0 {
		w.propose(w.offer)
	}
	if err := w.showWhatWasAsked(ctx); err != nil {
		return err
	}
	w.change(w.one, func(d *document, t *Turn) {
		t.Parts, t.Cut = parts(text, len(d.Sources), w.one.known()), got.Cut
	})
	return nil
}

// known are the figures that the model was given, also by the person.
func (a *answer) known() []float64 {
	all := append([]string{a.given}, a.doc.Texts...)
	for _, t := range a.doc.Turns {
		all = append(all, t.Question)
	}
	return figures(all...)
}
