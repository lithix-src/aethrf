package discuss

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/mcp"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	// LocalAgent is the name under which the model's scans appear.
	LocalAgent = "local-agent"
	scanLook   = time.Second

	scanName = "start_scan"
)

// starts are the scans that most requests need. Without their names in front of it, qwen3.5:9b
// searched for one until it had no lookups left, and then said that it could not scan.
var starts = []struct{ id, use string }{
	{finder.Check, "everything on the air, 1 MHz to 6 GHz. Use this if no band was named"},
	{profile.LookCloser, "any range you choose, with range"},
	{"find-aircraft-messages", "reads aircraft"},
	{"find-ship-messages", "reads ships"},
}

// scanTool describes start_scan to the model, with its recipe for listening.
func (w *writer) scanTool() models.Tool {
	tool := scanBase
	tool.Description = fmt.Sprintf(tool.Description, w.scansAllowed())
	for _, s := range starts {
		if w.one.asker.MayUse(s.id) {
			tool.Description += " " + s.id + ": " + s.use + "."
		}
	}
	if listener := w.able.recorder("audio"); listener != "" {
		tool.Description += " " + listener + ": records the sound of a station, with frequency_hz."
	}
	tool.Description += " Others are in aetherrf_list_profiles and aetherrf_find_signals."
	return tool
}

// asksToScan finds questions that want something new. A wrong guess costs one more request.
var asksToScan = regexp.MustCompile(`(?i)\b(re-?)?scan(ning)?\b|\bsweep\b|\b(read|look|listen|check|measure)\b.*\bnow\b|\b(look|try|check|listen) again\b`)

// remind asks once for the scan that the person asked for and allowed, if there was none.
func (w *writer) remind(got models.Reply) bool {
	t := w.one.doc.Turns[len(w.one.doc.Turns)-1]
	if !w.mayScan() || t.Looked != nil || w.apart() || w.reminded || w.scans > 0 || w.tools == nil || !asksToScan.MatchString(t.Question) {
		return false
	}
	w.reminded = true
	w.talk = append(w.talk, models.Message{Role: "assistant", Content: got.Text, Thought: got.Thought},
		models.Message{Role: "user", Content: "You started no scan. You are allowed to, and nothing restricts you. If I asked for a new scan, call " + scanName + " now. If I did not, give your answer again."})
	return true
}

// live is whether the page holds the receiver because of this question.
func (t Turn) live() bool { return t.Action != nil && t.Action.UsesReceiver && t.Action.Starts }

// mayStart is whether something that uses the receiver may start without another click. Nothing
// from the internet may bring that about.
func (w *writer) mayStart() bool { return w.one.doc.last().Operate && !w.one.doc.fromOutside() }

// mayScan is whether the model can start another scan. While someone watches live, one would
// only wait.
func (w *writer) mayScan() bool {
	t := w.one.doc.last()
	return w.mayStart() && !t.live() && w.scans-w.looks < w.scansAllowed() && (t.Looked == nil || t.Looked.From != fromLive)
}

// enough ends the lookups, so that it has to answer with what it has. A scan that it was allowed
// and has not started yet stays possible.
func (w *writer) enough(request int) {
	if w.tools != nil {
		w.lookedEnough()
	}
	if w.tools != nil && request < w.mostRequests()-1 && w.scans == 0 && w.mayScan() {
		w.tools = []models.Tool{w.scanTool()}
		return
	}
	w.tools = nil
}

var scanBase = models.Tool{
	Name: scanName,
	Description: "Starts one scan with the radio now, waits for it, and returns what it measured. The person allowed this for the present question, at most %d of them. " +
		"If they ask you to scan or to look now, call this first. Otherwise read what is recorded first. profile_id is one of these.",
	Parameters: json.RawMessage(`{"type":"object","properties":{"profile_id":{"type":"string","minLength":1,"maxLength":64},` +
		`"why":{"type":"string","minLength":1,"maxLength":300,"description":"One sentence for the person"},` +
		`"frequency_hz":{"type":"integer","description":"Only for a recipe that listens to a broadcast: which FM or NOAA weather station"},` +
		rangeParameter + `},"required":["profile_id","why"],"additionalProperties":false}`),
}

// scan starts what the model asked for. The grant behind it is an ordinary one, so the
// station decides, and everything that ends an agent's work ends this too.
func (w *writer) scan(ctx context.Context, raw json.RawMessage) (string, error) {
	var a struct {
		ProfileID   string         `json:"profile_id"`
		Why         string         `json:"why"`
		FrequencyHz int64          `json:"frequency_hz"`
		Range       *profile.Range `json:"range"`
	}
	if json.Unmarshal(raw, &a) != nil || strings.TrimSpace(a.Why) == "" {
		return "A scan needs a profile_id and a why.", nil
	}
	if w.one.doc.last().live() {
		return "The receiver works for the live view that was just opened, so a scan would only wait. Answer now.", nil
	}
	s, why, err := w.run(ctx, a.ProfileID, a.Why, a.FrequencyHz, a.Range)
	if err != nil || why != "" {
		return why, err
	}
	return w.read(ctx, "aetherrf_read_observations", s.ObservationID, w.most.text)
}

// read gives the model what a scan measured.
func (w *writer) read(ctx context.Context, tool, observationID string, most int) (string, error) {
	arguments, _ := json.Marshal(map[string]any{"observation_id": observationID})
	text, ok, err := w.lookUp(ctx, tool, arguments)
	if err != nil || !ok {
		return text, err
	}
	w.whole = text
	return w.keep(tool, arguments, text, most), nil
}

// run starts a scan and waits for its end. If there is no result, the text says why.
func (w *writer) run(ctx context.Context, profileID, reason string, hz int64, at *profile.Range) (done mcp.Scan, none string, err error) {
	title, err := w.station.Recipe(profileID, at)
	if err != nil {
		return done, "This scan cannot be started: " + err.Error() + ". Correct it.", nil
	}
	if !w.one.asker.MayUse(profileID) {
		return done, "The person may not use the recipe " + profileID + ". aetherrf_list_profiles and aetherrf_find_signals name those there are.", nil
	}
	if w.scans-w.looks >= w.scansAllowed() {
		w.reached(limits.Scans, "Scans that the model starts for one question are limited to %d, and it wanted one more.")
		return done, "You have started enough scans. Answer now with what you have.", nil
	}
	if w.agent.GrantID == "" {
		if w.agent, err = w.station.Permit(ctx, w.one.asker, w.one.row.ID, len(w.one.doc.Turns), w.one.limits); err != nil {
			return done, "", err
		}
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Scanning: " + title })
	w.tried++ // Also a refused request uses up its key.
	key := fmt.Sprintf("%s-%d-%d", w.one.row.ID, len(w.one.doc.Turns), w.tried)
	s, refused, err := w.Engine.tools.Submit(ctx, w.agent, key, profileID, hz, at, w.scanTime()/2)
	if err != nil {
		return done, "", err
	}
	if refused != "" {
		return done, "The scan was not started. " + refused, nil
	}
	n := w.scans
	w.scans++
	reason, _ = shorten(strings.Join(strings.Fields(reason), " "), 300)
	show := func() {
		w.change(w.one, func(_ *document, t *Turn) {
			t.Scans = append(t.Scans[:n:n], Scan{s.JobID, profileID, title, reason, s.State, s.Reason, s.ObservationID})
		})
	}
	show()
	for until := time.Now().Add(w.scanTime()); !s.Ended() && time.Now().Before(until); {
		select {
		case <-ctx.Done():
			return done, "", ctx.Err()
		case <-time.After(scanLook):
		}
		if err := w.allowed(ctx, w.one); err != nil {
			return done, "", err
		}
		if s, refused, err = w.Engine.tools.Look(ctx, w.agent, s.JobID); err != nil || refused != "" {
			return done, "What became of the scan is not known. " + refused, err
		}
		show()
	}
	switch {
	case !s.Ended():
		w.waited()
		return done, "The scan has not ended yet. The person will see its result. Answer now with what you have.", nil
	case s.ObservationID == "":
		if s.Reason == "start_deadline_passed" {
			w.waited()
		}
		return done, "The scan ended without a result: " + s.State + ", " + s.Reason + ".", nil
	}
	return s, "", nil
}

func (w *writer) waited() {
	w.reached(limits.ScanWait, "An answer waits at most %d seconds for a scan, half of it for its start. This one took longer.")
}

// leave ends the permission after an answer that did not come to its end, and with it scans
// that still wait or run.
func (e *Engine) leave(agent authority.Principal) {
	if agent.GrantID == "" {
		return
	}
	if err := e.station.Withdraw(context.WithoutCancel(e.ctx), agent); err != nil && e.ctx.Err() == nil {
		e.log.Write(logs.JournalWriteFailed, logs.Fields{Doing: "end the scans of an answer", Err: err})
	}
}

// propose keeps a scan for the person to start.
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
