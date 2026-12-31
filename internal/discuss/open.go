package discuss

import (
	"context"
	"encoding/json"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/models"
)

// begin collects what the question is about. A look at what is on the air takes the place of the
// newest records.
func (w *writer) begin(ctx context.Context) error {
	fresh := len(w.one.doc.Sources) == 0
	if fresh && w.one.doc.About != (About{}) {
		if err := w.open(ctx); err != nil {
			return err
		}
	}
	now, err := w.Engine.tools.Now(ctx, w.one.asker)
	if err != nil {
		return err
	}
	w.able = able{Now: now, asker: w.one.asker, lost: w.lost()}
	if err := w.callPhones(ctx); err != nil {
		return err
	}
	w.meant = w.devices()
	if err := w.act(ctx); err != nil {
		return err
	}
	if w.plain() {
		return nil // The station answers that by itself.
	}
	if err := w.device(ctx); err != nil {
		return err
	}
	if err := w.guide(ctx); err != nil {
		return err
	}
	if err := w.look(ctx); err != nil {
		return err
	}
	if err := w.see(ctx); err != nil {
		return err
	}
	if len(w.one.doc.Sources) == 0 {
		return w.open(ctx)
	}
	return nil
}

// open gives the model what the first question is about.
func (w *writer) open(ctx context.Context) error {
	about := w.one.doc.About
	add := func(tool string, arguments map[string]any) error {
		raw, _ := json.Marshal(arguments)
		text, ok, err := w.lookUp(ctx, tool, raw)
		if err != nil {
			return err
		}
		if !ok {
			return &models.Failure{Reason: "internal", Detail: "What the question is about could not be read."}
		}
		w.add(tool, raw, text)
		return nil
	}
	var err error
	if about.ObservationID != "" {
		err = add("aetherrf_read_observations", map[string]any{"observation_id": about.ObservationID})
		if err == nil && w.one.look {
			err = w.judged(ctx, about.ObservationID)
		}
	}
	if about.FrequencyHz > 0 && err == nil {
		err = add("aetherrf_explain_frequency", map[string]any{"frequency_hz": about.FrequencyHz})
	}
	if about == (About{}) {
		// Small models rarely look up even the newest records, which most questions are about.
		if err = add("aetherrf_get_status", map[string]any{}); err == nil {
			err = add("aetherrf_read_observations", map[string]any{"limit": 2})
		}
		if err == nil {
			err = w.heard(ctx)
		}
		if err == nil {
			// Their two records can both be of a band in which there is nothing.
			err = add("aetherrf_read_signals", map[string]any{"limit": 5})
		}
	}
	w.change(w.one, func(d *document, _ *Turn) { d.Opening = len(d.Sources) })
	return err
}

// judged adds what stands out in a record, ranked, and where to look closer. A record of which
// there is no spectrum left has none.
func (w *writer) judged(ctx context.Context, id string) error {
	const tool = "aetherrf_read_snapshot"
	raw, _ := json.Marshal(map[string]any{"observation_id": id})
	text, ok, err := w.lookUp(ctx, tool, raw)
	if ok && err == nil {
		w.keep(tool, raw, text, w.most.heard)
	}
	return err
}

// heard opens the newest record of each kind of sender. Without it a model takes the newest
// records for all there are, and says that nobody was heard. A list of records only counts the
// senders: who they were, and where, is in the record itself.
func (w *writer) heard(ctx context.Context) error {
	const tool = "aetherrf_read_observations"
	for _, r := range bands.Readings {
		raw, _ := json.Marshal(map[string]any{"holds": r.Kind, "limit": 1})
		text, ok, err := w.lookUp(ctx, tool, raw)
		if err != nil {
			return err
		}
		newest := recorded(text)
		if !ok || newest == "" {
			continue
		}
		raw, _ = json.Marshal(map[string]any{"observation_id": newest})
		if text, ok, err = w.lookUp(ctx, tool, raw); err != nil {
			return err
		}
		if ok {
			w.keep(tool, raw, text, w.most.heard)
		}
	}
	return nil
}

// recorded returns the first record in an answer of aetherrf_read_observations.
func recorded(text string) string {
	var got struct {
		Observations []struct {
			ID string `json:"observation_id"`
		} `json:"observations"`
	}
	if json.Unmarshal([]byte(text), &got) != nil || len(got.Observations) == 0 {
		return ""
	}
	return got.Observations[0].ID
}
