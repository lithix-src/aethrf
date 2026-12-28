package discuss

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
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

var scanTool = models.Tool{
	Name: scanName,
	Description: "Starts one scan with the radio now, waits for it, and returns what it measured. The person allowed this for the present question, up to 3 times. " +
		"Read what is recorded first: it may already answer the question. profile_id is one of aetherrf_list_profiles or aetherrf_find_signals, or look-closer with a range to look anywhere.",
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
	key := fmt.Sprintf("%s-%d-%d", w.one.row.ID, len(w.one.doc.Turns), w.scans+1)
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
