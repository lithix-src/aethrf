package discuss

import (
	"context"
	"encoding/json"
	"regexp"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/models"
)

const (
	politely = `(?i)^\s*(please\s+)?((can|could|would) you\s+)?(please\s+)?`
	thePage  = `(view|page|dashboard|layout|panels|screen)`
	theEnd   = `(\s+(now|again|please))*\W*$`
)

// The words that everyone needs work without a model. Other wishes are left to it.
var (
	toReset = regexp.MustCompile(politely + `(((reset|restore|clear)\s+(the\s+|my\s+|this\s+)?` + thePage + `)|` +
		`((bring|get|give|show|put|restore|go|switch|return)\s+(me\s+)?(back\s+)?(to\s+)?(the\s+|my\s+)?(usual|normal|default|standard|baseline)\s+` + thePage + `(\s+back)?))` + theEnd)
	toBack  = regexp.MustCompile(politely + `((go|switch|bring|get|show|return)\s+(me\s+)?(back\s+)?(to\s+)?|back\s+to\s+)(the\s+|my\s+)?(previous|last|earlier)\s+` + thePage + `(\s+back)?` + theEnd)
	toBoard = regexp.MustCompile(politely + `((show|open|give|bring up|put up|display|switch to|go to)\s+(me\s+)?)?(the\s+|a\s+)?situation\s+board` + theEnd)
)

// arranging is what the words of a question ask of the dashboard, as arguments of the tool for it, or nil.
func arranging(q string) json.RawMessage {
	switch {
	case aQuestion.MatchString(q) || declined.MatchString(q):
	case toReset.MatchString(q):
		return arguments("action", "reset")
	case toBack.MatchString(q):
		return arguments("action", "previous")
	case toBoard.MatchString(q):
		return arguments("panels", []map[string]any{{"panel": dashboard.Situation}})
	}
	return nil
}

const mayNotArrange = "This person's login may not arrange the dashboard. The owner can give it the permission “arrange”."

// mayArrange is whether the model can change the first page. Nothing from the internet may bring that about.
func (w *writer) mayArrange() bool {
	return w.one.act && w.one.asker.May(authority.ArrangePage) && !w.one.doc.fromOutside()
}

func (w *writer) arrangingTool() models.Tool {
	t := w.Engine.tools.ArrangingTool()
	return models.Tool{Name: t.Name, Description: t.Description, Parameters: t.Parameters}
}

// arrange changes the first page as the local agent of the person who asks, and returns what the model
// is told about it.
func (w *writer) arrange(ctx context.Context, raw json.RawMessage) (told string, err error) {
	if !w.one.asker.May(authority.ArrangePage) {
		return "The dashboard was not changed. " + mayNotArrange + " Tell the person this reason, and no other.", nil
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Arranging the dashboard" })
	text, ok, err := w.Engine.tools.Arrange(ctx, w.one.asker.Arranging(LocalAgent, w.one.row.ID), raw)
	if err != nil {
		return "", err
	}
	if !ok {
		return "The dashboard was not changed: " + text + ".", nil
	}
	var now struct {
		View *struct {
			Summary string `json:"summary"`
			Panels  []struct {
				Title   string `json:"title"`
				Missing string `json:"missing"`
			} `json:"panels"`
		} `json:"view"`
	}
	if err := json.Unmarshal([]byte(text), &now); err != nil {
		return "", err
	}
	w.arranged = true
	if now.View == nil {
		return "The dashboard shows the usual page again, as the person asked. Say so in one short sentence.", nil
	}
	told = "The dashboard was changed, as the person asked. It shows this now: " + now.View.Summary
	for _, p := range now.View.Panels {
		if p.Missing != "" {
			told += " “" + p.Title + "” has nothing to show yet: " + p.Missing
		}
	}
	return told + " Tell the person briefly what is there. They can bring back what was shown before with the button Previous view, or with the words “reset the view”.", nil
}
