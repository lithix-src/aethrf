package mcp

import (
	"net/url"
	"strconv"
)

// readMesh leaves out every place: what is there and who says so answers the questions.
func readMesh(c *call) (object, error) {
	a, err := args[struct {
		Hours    int
		SourceID string `json:"source_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if a.Hours != 0 {
		q.Set("hours", strconv.Itoa(a.Hours))
	}
	if a.SourceID != "" {
		q.Set("source_id", a.SourceID)
	}
	out := object{}
	if err := c.get("/v1/mesh", q, &out); err != nil {
		return nil, err
	}
	delete(out, "places")
	compared, _ := out["signals"].([]any)
	for _, one := range compared {
		signal, _ := one.(map[string]any)
		if hz, ok := signal["frequency_hz"].(float64); ok {
			c.suggest("aetherrf_explain_frequency", object{"frequency_hz": int64(hz)}, "See what is known about the frequency that a source reported last.")
			break
		}
	}
	return out, nil
}
