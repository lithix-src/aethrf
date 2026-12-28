package mcp

import (
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// megahertz writes a frequency as people do, which the library understands.
func megahertz(hz int64) string { return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64) + " MHz" }

func readLibrary(c *call) (object, error) {
	a, err := args[struct {
		Query string `json:"query"`
		ID    string `json:"method_id"`
		Kind  string `json:"kind_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	if a.Kind != "" {
		if a.Query+a.ID != "" {
			return nil, badArgument("kind_id names one kind of signal, so give nothing else with it")
		}
		return c.oneKind(a.Kind)
	}
	if a.ID != "" {
		if a.Query != "" {
			return nil, badArgument("method_id names one method, so give no query with it")
		}
		return c.oneMethod(a.ID)
	}
	q := url.Values{}
	if a.Query != "" {
		q.Set("q", a.Query)
	}
	var found struct {
		Methods []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			UseWhen string `json:"use_when"`
		} `json:"methods"`
	}
	if err := c.get("/v1/library", q, &found); err != nil {
		return nil, err
	}
	items := []object{}
	for _, m := range found.Methods {
		items = append(items, object{"method_id": m.ID, "title": m.Title, "use_when": m.UseWhen})
	}
	if len(items) == 0 {
		c.suggest("aetherrf_read_library", nil, "No method fits these words. See all of them.")
		c.suggest("aetherrf_find_signals", object{"query": a.Query}, "See whether it is a known kind of signal.")
	} else {
		c.suggest("aetherrf_read_library", object{"method_id": found.Methods[0].ID}, "Read this one, or another that fits the task better.")
	}
	out := object{"methods": items}
	if a.Query == "" {
		return out, nil
	}
	var known struct {
		Kinds []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"kinds"`
	}
	if err := c.get("/v1/kinds", q, &known); err != nil {
		return nil, err
	}
	fitting := []object{}
	for _, k := range known.Kinds {
		fitting = append(fitting, object{"kind_id": k.ID, "title": k.Title})
	}
	out["kinds"] = fitting
	if len(fitting) > 0 {
		c.suggest("aetherrf_read_library", object{"kind_id": known.Kinds[0].ID}, "See what to check first in this kind of signal.")
	}
	return out, nil
}

// oneKind leaves out what only programs need.
func (c *call) oneKind(id string) (object, error) {
	k := object{}
	if err := c.get(in("/v1/kinds", id), nil, &k); err != nil {
		return nil, err
	}
	k["kind_id"] = k["id"]
	for _, name := range []string{"id", "types", "from_hz", "to_hz"} {
		delete(k, name)
	}
	return object{"kind": k}, nil
}

// readSnapshot hands the answer on as it is, because its order matters.
func readSnapshot(c *call) (object, error) {
	a, err := args[struct {
		ID string `json:"observation_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	var raw json.RawMessage
	if err := c.get(in("/v1/observations", a.ID)+"/snapshot", nil, &raw); err != nil {
		return nil, err
	}
	var s struct {
		Closer []struct {
			Hz        int64  `json:"frequency_hz"`
			ProfileID string `json:"profile_id"`
			Why       string `json:"why"`
			Range     object `json:"range"`
		} `json:"look_closer"`
		Check []struct {
			KindID string `json:"kind_id"`
		} `json:"check"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	for _, p := range s.Closer {
		if p.ProfileID == "" || !c.mayScan(p.ProfileID) {
			continue
		}
		scan := newScan(p.ProfileID)
		if p.Range != nil {
			scan["range"] = p.Range
		}
		c.suggest("aetherrf_submit_scan", scan, megahertz(p.Hz)+": "+p.Why)
		break // One after the other. The list has the rest.
	}
	if len(s.Check) > 0 {
		c.suggest("aetherrf_read_library", object{"kind_id": s.Check[0].KindID}, "See all that there is to check in this kind.")
	}
	return object{"snapshot": raw}, nil
}

// oneMethod adds to a method what depends on the caller: which steps it may do, and a key for
// each scan.
func (c *call) oneMethod(id string) (object, error) {
	var m object
	if err := c.get(in("/v1/library", id), nil, &m); err != nil {
		return nil, err
	}
	m["method_id"] = m["id"]
	delete(m, "id")
	delete(m, "signals")
	recipes, _ := m["recipes"].([]any)
	for _, r := range recipes {
		if r, ok := r.(object); ok {
			name, _ := r["profile_id"].(string)
			r["usable"] = r["available"] == true && c.mayScan(name)
		}
	}
	steps, _ := m["steps"].([]any)
	for _, s := range steps {
		if s, ok := s.(object); ok {
			c.prepare(s)
		}
	}
	if len(steps) > 0 {
		if first, ok := steps[0].(object); ok && first["fill_in"] == nil && first["usable"] == true {
			with, _ := first["arguments"].(object)
			name, _ := first["tool"].(string)
			c.suggest(name, with, "The first step.")
		}
	}
	return object{"method": m}, nil
}

func (c *call) prepare(step object) {
	name, _ := step["tool"].(string)
	if name == "" {
		return
	}
	with, _ := step["arguments"].(object)
	fill, _ := step["fill_in"].(object)
	step["usable"] = len(c.usable([]action{{Tool: name}})) > 0
	if name != "aetherrf_submit_scan" {
		return
	}
	recipe, named := with["profile_id"].(string)
	manual := false
	for _, k := range []string{"gain_overrides", "bin_width_hz"} {
		manual = manual || with[k] != nil || fill[k] != nil
	}
	step["usable"] = step["usable"] == true && (!named || c.mayScan(recipe)) && (!manual || c.who.Has(authority.OverrideRFParams))
	ready := newScan(recipe)
	if !named {
		delete(ready, "profile_id")
	}
	for k, v := range with {
		ready[k] = v
	}
	step["arguments"] = ready
}
