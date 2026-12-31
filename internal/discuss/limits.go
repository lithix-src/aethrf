package discuss

import (
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/models"
)

// leastRequests is how often a model is asked for one answer at least, however few lookups it
// has: scans and proposals take requests too.
const leastRequests = 10

// budget is how many characters go into the context of a model.
type budget struct {
	text    int // Of one source.
	heard   int // The same, for each of up to three records that a general question starts with.
	fresh   int // That are looked up for one answer.
	history int // Of earlier questions and answers.
	memory  int // Of the notes, and the same for each other part of what it remembers.
}

const (
	usualContext = 16384
	usualReply   = 3000
	// overhead is about what the rules and the descriptions of the tools take, in tokens.
	overhead = 5000
)

// budgetOf divides what the rules, the tools and the reply leave of a context.
func budgetOf(context, reply int) budget {
	part := max(0.3, float64(context-overhead-reply)/(usualContext-overhead-usualReply))
	of := func(usual int) int { return int(float64(usual) * part) }
	return budget{text: of(8000), heard: of(5000), fresh: of(28000), history: of(8000), memory: of(1600)}
}

// serves is how many tokens the server gives the model, or 0 if no test found out.
func (a *answer) serves() int {
	if t := a.model.Test; t != nil && t.About != nil {
		return int(t.About.Context)
	}
	return 0
}

// ownContext is whether the owner's limit decides how much the model can keep in mind. If its
// server gives it less, another value here would not help.
func (a *answer) ownContext() bool {
	serves := a.serves()
	return serves == 0 || serves >= a.limits.Count(limits.Context)
}

func (a *answer) budget() budget {
	context := a.limits.Count(limits.Context)
	if !a.ownContext() {
		context = a.serves()
	}
	return budgetOf(context, a.limits.Count(limits.ReplyTokens))
}

func (w *writer) mostRequests() int { return max(leastRequests, w.one.limits.Count(limits.Lookups)) }

// full is whether there is room for one more source, and says why if there is none.
func (w *writer) full() bool {
	switch {
	case w.size >= w.most.fresh:
		w.filled = true
	case w.fresh < w.one.limits.Count(limits.Lookups):
		return false
	}
	return true
}

// lookedEnough notes which limit ended the lookups.
func (w *writer) lookedEnough() {
	if !w.filled {
		w.reached(limits.Lookups, "Lookups for one answer are limited to %d. The model answered with what it had.")
	} else if w.one.ownContext() {
		w.reached(limits.Context, "The model can keep %d tokens in mind, and what was looked up took its share of them. It answered with that.")
	}
}

// scansAllowed is how many scans the model may start.
func (w *writer) scansAllowed() int { return w.one.limits.Count(limits.Scans) }

// scanTime is how long to wait for the end of a scan. Half of it is for its start.
func (w *writer) scanTime() time.Duration { return w.one.limits.Time(limits.ScanWait) }

func (w *writer) reached(name limits.Name, text string) {
	w.change(w.one, func(_ *document, t *Turn) { t.reach(w.one.limits, name, text) })
}

// reach notes a limit once.
func (t *Turn) reach(s limits.Settings, name limits.Name, text string) {
	if !slices.ContainsFunc(t.Limits, func(r limits.Reached) bool { return r.Name == name }) {
		t.Limits = append(t.Limits, s.Reach(name, text))
	}
}

// cutShort says which limit ended a reply too early.
func (w *writer) cutShort(got models.Reply) {
	if !got.Cut {
		return
	}
	if serves := w.one.serves(); serves > 0 && got.Read+got.Wrote >= serves && got.Wrote < w.one.limits.Count(limits.ReplyTokens) {
		if w.one.ownContext() {
			w.reached(limits.Context, "The model can keep %d tokens in mind, and the answer ended where they were used up.")
		}
		return
	}
	w.reached(limits.ReplyTokens, "A reply is limited to %d tokens, and this one was cut off there.")
}

// late says that a reply took too long, if the owner's limit decided that and not a timeout
// of the connection.
func (w *writer) late(took time.Duration) {
	if m := w.one.model; m.UsualTimeout && took >= m.Timeout {
		w.reached(limits.ReplySeconds, "The station waits %d seconds for one reply of the model, and none was complete by then.")
	}
}
