package mcp

import "strings"

// describePage says what the page can show and do. Whoever asks for one part gets only that one, because
// the whole takes much of what a small model can read.
func describePage(c *call) (object, error) {
	a, err := args[struct {
		Part string `json:"part"`
	}](c)
	if err != nil {
		return nil, err
	}
	all := object{}
	if err := c.get("/v1/page", nil, &all); err != nil {
		return nil, err
	}
	out := object{}
	parts := map[string][]string{"now": {"now"}, "actions": {"actions"}, "panels": {"panels", "layouts", "free_layout", "visuals"}, "screens": {"screens"}}[a.Part]
	if a.Part == "" {
		parts = []string{"screens", "visuals", "panels", "layouts", "free_layout", "actions", "now"}
	}
	for _, name := range parts {
		out[name] = all[name]
	}
	if c.address != "" {
		out["link"] = strings.TrimSuffix(c.address, "/") + "/"
	}
	c.suggest("aetherrf_show_visual", nil, "Get a link to one visual for the person.")
	return out, nil
}
