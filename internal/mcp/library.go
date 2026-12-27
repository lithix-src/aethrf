package mcp

import (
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
	}](c)
	if err != nil {
		return nil, err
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
	return object{"methods": items}, nil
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
