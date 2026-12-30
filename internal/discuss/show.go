package discuss

import (
	"context"
	"encoding/json"
	"strings"
)

const showName = "aetherrf_show_visual"

const showRule = "- If seeing it helps more than words, call " + showName + " once with the frequency or the record. The station chooses what fits. You do not see the picture, so describe only what the sources say.\n"

// Shows is what a source is about, so that the page can show it. It comes from arguments
// that the station accepted, never from the model's words.
type Shows struct {
	Visual        string `json:"visual,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
	ProfileID     string `json:"profile_id,omitempty"`
	FrequencyHz   int64  `json:"frequency_hz,omitempty"`
}

func showsOf(tool string, arguments json.RawMessage) *Shows {
	var s Shows
	if tool == elsewhereName || json.Unmarshal(arguments, &s) != nil || s.ObservationID == "" && s.ProfileID == "" && s.FrequencyHz == 0 {
		return nil
	}
	s.Visual = ""
	if tool == "aetherrf_read_history" {
		s.Visual = "level"
	}
	return &s
}

// show puts a visual in front of the person. It is no source: the model has not seen what is
// in it. What cannot be shown leaves what the person sees as it is.
func (w *writer) show(ctx context.Context, raw json.RawMessage) (string, error) {
	w.change(w.one, func(_ *document, t *Turn) { t.Doing = "Choosing a visual" })
	// Not lookUp: the page gets this as the station said it, without the additions for the model.
	text, ok, err := w.Engine.tools.Use(ctx, w.one.asker, showName, raw)
	if err != nil || !ok {
		return text, err
	}
	var v struct {
		Title    string   `json:"title"`
		Ready    bool     `json:"ready"`
		Missing  string   `json:"missing"`
		Read     string   `json:"read"`
		AlsoFits []string `json:"also_fits"`
	}
	fields := map[string]any{}
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return "", err
	}
	if err := json.Unmarshal([]byte(text), &fields); err != nil {
		return "", err
	}
	if !v.Ready {
		return "Nothing was shown, because there is nothing to see. " + v.Missing + " Tell the person, or propose a scan.", nil
	}
	delete(fields, "also_fits")
	shown, err := json.Marshal(fields)
	if err != nil {
		return "", err
	}
	w.change(w.one, func(_ *document, t *Turn) { t.Show = shown })
	told := "The person sees a visual above the chat now: " + v.Title + ". " + v.Read
	if fields["simulated"] == true {
		told += " It is made up by the simulated receiver, so say that."
	}
	if len(v.AlsoFits) > 0 {
		told += " They can switch to: " + strings.Join(v.AlsoFits, ", ") + "."
	}
	return told + " Answer now, from the sources.", nil
}
