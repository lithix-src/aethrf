package discuss

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/toolservers"
)

const (
	mostProposed = 3
	mostAgain    = 2 // Times that a model which said nothing is asked once more.
)

// writer is the work on one answer.
type writer struct {
	*Engine
	one    *answer
	client *models.Client
	talk   []models.Message
	most   budget
	size   int
	fresh  int
	filled bool // What was looked up takes all the room there is for it.
	tools  []models.Tool
	agent  authority.Principal // Who it is while it scans. Without a grant until the first scan.
	scans  int
	looks  int // Those of the scans that the station made by itself.
	tried  int
	again  int
	able   able
	did    string          // What the model is told about the action that its question led to.
	offer  json.RawMessage // A look to propose, if the model proposes none.
	whole  string          // The last thing that was read, before it was shortened.
	// reminded is whether it was told that it may scan, after an answer without a scan.
	reminded bool
	repeated bool // A request was sent again, because the model wrote a broken tool call.
	direct   bool // It answers without thinking first.
	arranged bool // The dashboard was changed for this question.
	pictured bool // A visual was shown because its name was in the question.
	// searches are those that left the station for this answer.
	searches int
	own      map[string]toolservers.Offer // The owner's tools, by the names that the model knows.
	phones   []OwnPhone                   // Those that can be asked for this person.
	asked    int                          // How often one was.
}

// write asks the model, and gives it what it looks up, until it answers.
func (e *Engine) write(ctx context.Context, one *answer) (err error) {
	w := &writer{Engine: e, one: one, client: e.client(one.model), most: one.budget()}
	defer func() {
		if err != nil {
			e.leave(w.agent)
		}
	}()
	if err := w.begin(ctx); err != nil {
		return err
	}
	if w.itself() {
		return nil
	}
	if err := w.callPhones(ctx); err != nil {
		return err
	}
	w.equip()
	e.change(one, func(_ *document, t *Turn) { t.LookedUp = true })
	w.prepare(true)
	for request := 1; ; request++ {
		if err := e.allowed(ctx, one); err != nil {
			return err
		}
		if request >= w.mostRequests() || w.full() {
			w.enough(request)
		}
		got, err := w.request(ctx)
		if f := (*models.Failure)(nil); errors.As(err, &f) && request == 1 && f.Reason == "server_error" && f.Status >= 400 && f.Status < 500 {
			// It refuses tools altogether, so it gets a little more at the start instead.
			if err := w.without(ctx); err != nil {
				return err
			}
			got, err = w.request(ctx)
		}
		if garbled(err) && !w.repeated {
			w.repeated = true
			w.log.Write(logs.ModelAskedAgain, logs.Fields{Connection: w.one.model.Name, Reason: "not_readable"})
			continue
		}
		if err != nil {
			return err
		}
		if (len(got.Calls) == 0 || w.tools == nil) && tidy(got.Text) == "" && w.again < mostAgain {
			w.insist(got)
			continue
		}
		if len(got.Calls) == 0 && w.remind(got) {
			continue
		}
		if len(got.Calls) == 0 || w.tools == nil {
			return w.finish(ctx, got)
		}
		w.talk = append(w.talk, models.Message{Role: "assistant", Content: got.Text, Calls: got.Calls, Thought: got.Thought})
		for _, c := range got.Calls {
			text, err := w.use(ctx, c)
			if err != nil {
				return err
			}
			w.talk = append(w.talk, models.Message{Role: "tool", CallID: c.ID, Content: text})
		}
	}
}

// equip names the tools that the model can use from now on.
func (w *writer) equip() {
	w.tools = nil
	for _, t := range w.Engine.tools.Tools() {
		if !quiet[t.Name] {
			w.tools = append(w.tools, models.Tool{Name: t.Name, Description: t.Description, Parameters: t.Parameters})
		}
	}
	if w.mayScan() {
		w.tools = append(w.tools, w.scanTool())
	} else {
		w.tools = append(w.tools, proposeTool)
	}
	if done := w.one.doc.last().Action; w.one.act && done == nil && !w.one.doc.fromOutside() {
		w.tools = append(w.tools, doTool)
	} else if done != nil && w.brief() {
		w.tools = nil
		return
	}
	if (w.arranged || w.pictured) && w.brief() {
		w.tools = nil
		return
	}
	if w.mayArrange() {
		w.tools = append(w.tools, w.arrangingTool())
	}
	if w.mayAskPhones() {
		w.tools = append(w.tools, w.phoneTool())
	}
	if w.lost() == "" {
		w.tools = append(w.tools, w.guidingTool())
	}
	if on := w.station.On(); len(on) > 0 && !w.placed() {
		w.tools = append(w.tools, searchTool(on))
	}
	w.tools = append(w.tools, w.ownTools()...)
}

func (w *writer) lookUp(ctx context.Context, tool string, raw json.RawMessage) (string, bool, error) {
	text, ok, err := w.Engine.tools.Use(ctx, w.one.asker, tool, raw)
	return ranges(megahertz(local(text, w.one.zone))), ok, err
}

// add keeps a source and returns how the model is told about it.
func (w *writer) add(tool string, arguments json.RawMessage, text string) string {
	return w.keep(tool, arguments, text, w.most.text)
}

func (w *writer) keep(tool string, arguments json.RawMessage, text string, most int) string {
	return w.store(Source{Title: w.title(tool), Tool: tool, Arguments: arguments, Shows: showsOf(tool, arguments)}, text, most)
}

func (w *writer) store(s Source, text string, most int) string {
	text, s.Shortened = shorten(text, most)
	s.At = stamp(w.station.Now())
	w.change(w.one, func(d *document, _ *Turn) {
		s.Number = len(d.Sources) + 1
		d.Sources, d.Texts = append(d.Sources, s), append(d.Texts, text)
	})
	w.size += len(text)
	return s.introduce(text)
}

func (w *writer) title(tool string) string {
	if tool == liveView {
		return "Live view"
	}
	for _, t := range w.Engine.tools.Tools() {
		if t.Name == tool {
			return t.Title
		}
	}
	return tool
}

// prepare puts the conversation together: the rules, what it is about, what was said, and
// the question.
func (w *writer) prepare(lookUp bool) {
	d := w.one.doc
	last := d.Turns[len(d.Turns)-1]
	own := ""
	if lookUp && len(w.own) > 0 {
		own = ownRule(mostCalls)
	}
	w.talk = []models.Message{{Role: "system", Content: named(w.station.AgentName()) + rules(last.Depth, w.station.Now().In(w.one.zone), lookUp, w.mayScan(), last.Looked != nil, lookUp && len(w.station.On()) > 0 && !w.placed()) + own + spokenRule(last) + w.able.list(w.one.act) + w.one.page.inWords()}}
	var first strings.Builder
	for i, s := range d.Sources {
		if i < d.Opening && (len(d.Looks) == 0 || d.About != (About{})) || slices.Contains(d.Looks, i+1) || i+1 == d.Around {
			first.WriteString(given(s.Number, s.Title, d.Texts[i], s.Shortened) + "\n\n")
		}
	}
	first.WriteString(d.afterLook() + d.afterPress())
	if w.did != "" {
		first.WriteString(w.did + "\n\n")
	}
	if d.About.HighlightID != "" {
		fmt.Fprintf(&first, "The person asks about the highlight with highlight_id %q in source [1].\n\n", d.About.HighlightID)
	}
	// The newest of what was said matters most.
	from, size := len(d.Turns)-1, 0
	for from > 0 {
		before := d.Turns[from-1]
		if size += len(before.Question) + len(before.text()); size > w.most.history {
			break
		}
		from--
	}
	if from > 0 {
		first.WriteString("(The beginning of the conversation is left out here.)\n\n")
	}
	lead := first.String()
	for _, t := range d.Turns[from : len(d.Turns)-1] {
		if said := t.text(); said != "" {
			w.talk = append(w.talk, models.Message{Role: "user", Content: lead + t.Question}, models.Message{Role: "assistant", Content: said})
			lead = ""
		}
	}
	ask := last.Question
	if lookUp && w.mayScan() && last.Looked == nil && asksToScan.MatchString(ask) {
		ask += "\n\n(You may scan for this question. Start with " + scanName + ".)"
	}
	w.talk = append(w.talk, models.Message{Role: "user", Content: lead + ask})
}

// without is for a model that cannot use tools.
func (w *writer) without(ctx context.Context) error {
	w.tools = nil
	w.change(w.one, func(_ *document, t *Turn) { t.LookedUp = false })
	d := w.one.doc
	if tool, arguments := instead(d); tool != "" && len(d.Turns) == 1 {
		raw, _ := json.Marshal(arguments)
		text, ok, err := w.lookUp(ctx, tool, raw)
		if err != nil {
			return err
		}
		if ok {
			w.add(tool, raw, text)
			w.change(w.one, func(d *document, _ *Turn) { d.Opening = len(d.Sources) })
		}
	}
	w.prepare(false)
	return nil
}

// instead is what a model that cannot look things up gets as well.
func instead(d document) (string, map[string]any) {
	if d.About.ObservationID == "" || d.About.FrequencyHz > 0 {
		return "", nil
	}
	var record struct {
		Observations []struct {
			Signals []struct {
				Hz int64 `json:"frequency_hz"`
			} `json:"signals"`
		} `json:"observations"`
	}
	_ = json.Unmarshal([]byte(d.Texts[0]), &record)
	if len(record.Observations) > 0 && len(record.Observations[0].Signals) > 0 {
		return "aetherrf_explain_frequency", map[string]any{"frequency_hz": record.Observations[0].Signals[0].Hz}
	}
	return "aetherrf_get_status", map[string]any{}
}

// request sends the conversation once, and shows the answer as it comes in.
func (w *writer) request(ctx context.Context) (models.Reply, error) {
	w.change(w.one, func(_ *document, t *Turn) { t.Doing, t.Parts = "The model is reading and thinking", []Part{} })
	var sofar strings.Builder
	began := time.Now()
	got, err := w.client.Chat(ctx, models.Request{Messages: w.talk, Tools: w.tools, MaxTokens: w.one.limits.Count(limits.ReplyTokens), Direct: w.direct}, func(more string) {
		sofar.WriteString(more)
		if text := tidy(sofar.String()); text != "" {
			w.change(w.one, func(_ *document, t *Turn) {
				t.Doing, t.Parts = "The model is writing", []Part{{Text: text, Kind: "text"}}
			})
		}
	})
	if err != nil && ctx.Err() == nil {
		w.late(time.Since(began))
	}
	if got.Read > 0 {
		w.change(w.one, func(_ *document, t *Turn) {
			if t.Tokens == nil {
				t.Tokens = &Tokens{}
			}
			t.Tokens.In += got.Read
			t.Tokens.Out += got.Wrote
			t.Tokens.Used = got.Read + got.Wrote
			t.Tokens.Context = int64(w.one.serves())
		})
	}
	return got, err
}

// use does what the model asked for, or tells it why not.
func (w *writer) use(ctx context.Context, c models.Call) (string, error) {
	name, raw := c.Function.Name, json.RawMessage(c.Function.Arguments)
	if strings.TrimSpace(c.Function.Arguments) == "" {
		raw = json.RawMessage("{}")
	}
	if !json.Valid(raw) {
		return "The arguments of " + name + " are not valid JSON. Correct them.", nil
	}
	switch {
	case name == scanName && w.one.doc.fromOutside():
		return "After a search on the internet, or an answer of a tool of the owner's own, only the person can start a scan. " + proposeName + " proposes one.", nil
	case name == scanName && w.one.doc.Turns[len(w.one.doc.Turns)-1].Operate:
		return w.scan(ctx, raw)
	case name == proposeName:
		return w.propose(raw), nil
	case name == doName && w.one.act && !w.one.doc.fromOutside():
		return w.do(ctx, raw)
	case name == w.arrangingTool().Name && w.mayArrange():
		return w.arrange(ctx, raw)
	case name == phoneName && w.mayAskPhones():
		return w.askPhone(ctx, raw)
	case name == showName:
		return w.show(ctx, raw)
	}
	if w.full() {
		w.lookedEnough()
		return "You have looked up enough. Answer now with what you have.", nil
	}
	if name == w.guidingTool().Name {
		w.fresh++
		told, err := w.surroundings(ctx, raw)
		w.equip()
		return told, err
	}
	if o, ok := w.own[name]; ok {
		w.fresh++
		return w.callOwn(ctx, o, raw)
	}
	if name == searchName {
		w.fresh++
		return w.searchOutside(ctx, raw)
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Looking up: " + w.title(name) })
	text, ok, err := w.lookUp(ctx, name, raw)
	if err != nil || !ok {
		return text, err
	}
	w.fresh++
	return w.add(name, raw, text), nil
}

func (w *writer) propose(raw json.RawMessage) string {
	var a struct {
		ProfileID string         `json:"profile_id"`
		Why       string         `json:"why"`
		Range     *profile.Range `json:"range"`
	}
	if json.Unmarshal(raw, &a) != nil || strings.TrimSpace(a.Why) == "" {
		return "A proposal needs a profile_id and a why."
	}
	title, err := w.station.Recipe(a.ProfileID, a.Range)
	if err != nil {
		return "This cannot be proposed: " + err.Error() + ". Correct it."
	}
	why, _ := shorten(strings.Join(strings.Fields(a.Why), " "), 300)
	full := false
	w.change(w.one, func(_ *document, t *Turn) {
		for _, p := range t.Proposals {
			full = full || p.ProfileID == a.ProfileID && (a.Range == nil || *p.Range == *a.Range)
		}
		if full = full || len(t.Proposals) >= mostProposed; !full {
			may := w.one.asker.May(authority.SubmitJob) && w.one.asker.MayUse(a.ProfileID)
			t.Proposals = append(t.Proposals, Proposal{a.ProfileID, title, a.Range, why, may})
		}
	})
	if full {
		return "It was proposed already, or there are enough proposals. Answer now."
	}
	return "The person sees the proposal and decides. Nothing was started. Answer now."
}

// finish checks the answer.
