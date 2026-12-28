package mcp

import (
	"cmp"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strconv"
)

const (
	pointsOfSpectrum = 50
	pointsOfHistory  = 48
	mostJumps        = 20
	strongestShown   = 10
	looksShown       = 20
)

func explainFrequency(c *call) (object, error) {
	a, err := args[struct {
		Hz int64 `json:"frequency_hz"`
	}](c)
	if err != nil {
		return nil, err
	}
	var found struct {
		Case       string   `json:"case"`
		Processing []string `json:"processing"`
		Entries    []object `json:"entries"`
		Records    []object `json:"records"`
		Abilities  []object `json:"abilities"`
	}
	var raw json.RawMessage
	if err := c.get(in("/v1/frequencies", strconv.FormatInt(a.Hz, 10)), nil, &raw); err != nil {
		return nil, err
	}
	all := object{}
	if err := errors.Join(json.Unmarshal(raw, &all), json.Unmarshal(raw, &found)); err != nil {
		return nil, err
	}
	for _, e := range found.Entries {
		e["entry_id"] = e["id"]
		delete(e, "id")
	}
	if len(found.Records) > 0 {
		c.suggest("aetherrf_read_history", object{"frequency_hz": a.Hz}, "See how strong it was over time.")
		c.suggest("aetherrf_read_observations", object{"observation_id": found.Records[0]["observation_id"]}, "Read the newest record of it.")
	} else if found.Case != "out_of_range" {
		c.suggest("aetherrf_read_history", object{"frequency_hz": a.Hz}, "Nobody looked in the last 7 days. An older window may have scans.")
	}
	if found.Case != "out_of_range" {
		c.suggest("aetherrf_read_library", object{"query": megahertz(a.Hz)}, "See how to receive it well, and what an empty result means.")
	}
	if n := len(found.Processing); n > 0 {
		c.suggest("aetherrf_read_processing", object{"id": found.Processing[n-1]}, "See how the values come about, and what cannot be known.")
	}
	for _, able := range found.Abilities {
		profile, _ := able["profile_id"].(string)
		if profile == "" {
			continue
		}
		able["usable"] = c.mayScan(profile)
		if able["usable"] == true && able["what"] != "listen" {
			scan := newScan(profile)
			if able["range"] != nil {
				scan["range"] = able["range"]
			}
			c.suggest("aetherrf_submit_scan", scan, "Look now, if the records are too old for the question.")
		}
	}
	all["entries"], all["abilities"] = found.Entries, found.Abilities
	return all, nil
}

func readSpectrum(c *call) (object, error) {
	a, err := args[struct {
		ID     string `json:"observation_id"`
		From   *int64 `json:"from_hz"`
		To     *int64 `json:"to_hz"`
		Points int    `json:"points"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{"points": {strconv.Itoa(cmp.Or(a.Points, pointsOfSpectrum))}}
	for name, hz := range map[string]*int64{"from_hz": a.From, "to_hz": a.To} {
		if hz != nil {
			q.Set(name, strconv.FormatInt(*hz, 10))
		}
	}
	out := object{}
	if err := c.get(in("/v1/observations", a.ID)+"/spectrum/outline", q, &out); err != nil {
		return nil, err
	}
	c.suggest("aetherrf_read_observations", object{"observation_id": a.ID}, "See which signals stood out in it.")
	c.suggest("aetherrf_read_processing", object{"id": "spectrum_sweep"}, "See how the levels were measured, and what they cannot show.")
	return out, nil
}

func readHistory(c *call) (object, error) {
	a, err := args[struct {
		Hz      int64  `json:"frequency_hz"`
		From    string `json:"from"`
		To      string `json:"to"`
		Profile string `json:"profile_id"`
		Points  int    `json:"points"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{"points": {strconv.Itoa(cmp.Or(a.Points, pointsOfHistory))}}
	for name, v := range map[string]string{"from": a.From, "to": a.To, "profile_id": a.Profile} {
		if v != "" {
			q.Set(name, v)
		}
	}
	out := object{}
	if err := c.get(in("/v1/frequencies", strconv.FormatInt(a.Hz, 10))+"/levels", q, &out); err != nil {
		return nil, err
	}
	jumps, gaps := newest(out, "jumps", mostJumps), newest(out, "gaps", mostGaps)
	if len(jumps) > 0 {
		if last, ok := jumps[len(jumps)-1].(object); ok {
			c.suggest("aetherrf_read_changes", object{"observation_id": last["observation_id"]}, "See what else changed at the newest jump.")
		}
	}
	if len(gaps) > 0 {
		c.suggest("aetherrf_read_coverage", object{"from": out["from"], "to": out["to"]}, "See the whole time, with the reasons for the gaps.")
	}
	c.suggest("aetherrf_explain_frequency", object{"frequency_hz": a.Hz}, "See what is normally on this frequency.")
	return out, nil
}

// newest shortens a list whose newest entries are last, and says how long it was.
func newest(out object, name string, most int) []any {
	all, _ := out[name].([]any)
	out[name+"_total"] = len(all)
	all = all[max(0, len(all)-most):]
	out[name] = all
	return all
}

func readProcessing(c *call) (object, error) {
	a, err := args[struct {
		ID string `json:"id"`
	}](c)
	if err != nil {
		return nil, err
	}
	var found struct {
		Processes []object `json:"processes"`
	}
	if err := c.get("/v1/processing", url.Values{"id": {a.ID}}, &found); err != nil {
		return nil, err
	}
	i := slices.IndexFunc(found.Processes, func(p object) bool { return p["id"] == a.ID })
	if i < 0 {
		return nil, &refusal{Code: "not_found", Detail: "no process " + a.ID}
	}
	return found.Processes[i], nil
}

// readSignals is for “what is on the air”, which no single record answers.
func readSignals(c *call) (object, error) {
	a, err := args[struct {
		From  string `json:"from"`
		To    string `json:"to"`
		Limit int    `json:"limit"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{"limit": {strconv.Itoa(cmp.Or(a.Limit, strongestShown))}}
	for name, v := range map[string]string{"from": a.From, "to": a.To} {
		if v != "" {
			q.Set(name, v)
		}
	}
	var found struct {
		From    string   `json:"from"`
		To      string   `json:"to"`
		Summary string   `json:"summary"`
		Kinds   []object `json:"kinds"`
		Read    []object `json:"messages"`
		Signals []object `json:"signals"`
		Total   int      `json:"signals_total"`
		Looked  []object `json:"looked"`
	}
	if err := c.get("/v1/signals", q, &found); err != nil {
		return nil, err
	}
	for _, o := range slices.Concat(found.Signals, found.Looked) {
		if id, _ := o["receiver_id"].(string); unlessMain(id) == "" {
			delete(o, "receiver_id")
		}
	}
	if len(found.Signals) > 0 {
		c.suggest("aetherrf_read_observations", object{"observation_id": found.Signals[0]["observation_id"]}, "Open the record with the strongest one.")
		c.suggest("aetherrf_explain_frequency", object{"frequency_hz": found.Signals[0]["frequency_hz"]}, "See what is known about that frequency.")
	}
	const wide = "reception-check"
	if c.mayScan(wide) {
		c.suggest("aetherrf_submit_scan", newScan(wide), "Look at everything once, now, if these looks are too old for the question.")
	}
	return object{
		"from": found.From, "to": found.To, "summary": found.Summary, "kinds": found.Kinds, "messages": found.Read, "signals": found.Signals, "signals_total": found.Total,
		"looked": found.Looked[:min(len(found.Looked), looksShown)], "looked_total": len(found.Looked),
	}, nil
}
