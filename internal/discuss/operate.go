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
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	// LocalAgent is the name under which the model's scans appear.
	LocalAgent = "local-agent"
	// MostScans is how many one answer may start.
	MostScans = 3
	// PermitTime is how long they stay allowed: as long as an answer can take.
	PermitTime = answerTime

	scanWithin = 5 * time.Minute  // Of its start.
	scanWait   = 10 * time.Minute // Of its end.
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

// scanTool describes start_scan to a model that works for p.
func scanTool(p authority.Principal) models.Tool {
	tool := scanBase
	for _, s := range starts {
		if p.MayUse(s.id) {
			tool.Description += " " + s.id + ": " + s.use + "."
		}
	}
	tool.Description += " Others are in aetherrf_list_profiles and aetherrf_find_signals."
	return tool
}

// asksToScan finds questions that want something new. A wrong guess costs one more request.
var asksToScan = regexp.MustCompile(`(?i)\b(re-?)?scan(ning)?\b|\bsweep\b|\b(read|look|listen|check|measure)\b.*\bnow\b|\b(look|try|check|listen) again\b`)

// remind asks once for the scan that the person asked for and allowed, if there was none.
func (w *writer) remind(got models.Reply) bool {
	t := w.one.doc.Turns[len(w.one.doc.Turns)-1]
	if !t.Operate || w.reminded || w.scans > 0 || w.tools == nil || !asksToScan.MatchString(t.Question) {
		return false
	}
	w.reminded = true
	w.talk = append(w.talk, models.Message{Role: "assistant", Content: got.Text, Thought: got.Thought},
		models.Message{Role: "user", Content: "You started no scan. You are allowed to, and nothing restricts you. If I asked for a new scan, call " + scanName + " now. If I did not, give your answer again."})
	return true
}

// enough ends the lookups, so that it has to answer with what it has. A scan that it was allowed
// and has not started yet stays possible.
func (w *writer) enough(request int) {
	if w.tools != nil && request < mostRequests-1 && w.scans == 0 && w.one.doc.Turns[len(w.one.doc.Turns)-1].Operate {
		w.tools = []models.Tool{scanTool(w.one.asker)}
		return
	}
	w.tools = nil
}

var scanBase = models.Tool{
	Name: scanName,
	Description: "Starts one scan with the radio now, waits for it, and returns what it measured. The person allowed this for the present question, up to 3 times. " +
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
	title, err := w.station.Recipe(a.ProfileID, a.Range)
	if err != nil {
		return "This scan cannot be started: " + err.Error() + ". Correct it.", nil
	}
	if !w.one.asker.MayUse(a.ProfileID) {
		return "The person may not use the recipe " + a.ProfileID + ". aetherrf_list_profiles and aetherrf_find_signals name those there are.", nil
	}
	if w.scans >= MostScans {
		return "You have started enough scans. Answer now with what you have.", nil
	}
	if w.agent.GrantID == "" {
		if w.agent, err = w.station.Permit(ctx, w.one.asker, w.one.row.ID, len(w.one.doc.Turns)); err != nil {
			return "", err
		}
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Scanning: " + title })
	w.tried++ // Also a refused request uses up its key.
	key := fmt.Sprintf("%s-%d-%d", w.one.row.ID, len(w.one.doc.Turns), w.tried)
	s, refused, err := w.Engine.tools.Submit(ctx, w.agent, key, a.ProfileID, a.FrequencyHz, a.Range, scanWithin)
	if err != nil {
		return "", err
	}
	if refused != "" {
		return "The scan was not started. " + refused, nil
	}
	at := w.scans
	w.scans++
	why, _ := shorten(strings.Join(strings.Fields(a.Why), " "), 300)
	show := func() {
		w.change(w.one, func(_ *document, t *Turn) {
			t.Scans = append(t.Scans[:at:at], Scan{s.JobID, a.ProfileID, title, why, s.State, s.Reason, s.ObservationID})
		})
	}
	show()
	for until := time.Now().Add(scanWait); !s.Ended() && time.Now().Before(until); {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(scanLook):
		}
		if err := w.allowed(ctx, w.one); err != nil {
			return "", err
		}
		if s, refused, err = w.Engine.tools.Look(ctx, w.agent, s.JobID); err != nil || refused != "" {
			return "What became of the scan is not known. " + refused, err
		}
		show()
	}
	switch {
	case !s.Ended():
		return "The scan has not ended yet. The person will see its result. Answer now with what you have.", nil
	case s.ObservationID == "":
		return "The scan ended without a result: " + s.State + ", " + s.Reason + ".", nil
	}
	const tool = "aetherrf_read_observations"
	arguments, _ := json.Marshal(map[string]any{"observation_id": s.ObservationID})
	text, ok, err := w.lookUp(ctx, tool, arguments)
	if err != nil || !ok {
		return text, err
	}
	return w.add(tool, arguments, text), nil
}

// leave ends the permission after an answer that did not come to its end, and with it scans
// that still wait or run.
func (e *Engine) leave(agent authority.Principal) {
	if agent.GrantID == "" {
		return
	}
	if err := e.station.Withdraw(context.WithoutCancel(e.ctx), agent); err != nil && e.ctx.Err() == nil {
		e.log.Error("could not end the scans of an answer", "err", err)
	}
}
