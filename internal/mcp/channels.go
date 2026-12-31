package mcp

import (
	"cmp"
	"net/url"
	"slices"
	"strconv"
)

// listChannels is for “what can I watch here”, which a list of signals does not answer.
func listChannels(c *call) (object, error) {
	a, err := args[struct {
		Type  string `json:"type"`
		Limit int    `json:"limit"`
		Q     string `json:"q"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if a.Type != "" {
		q.Set("type", a.Type)
	}
	if a.Limit != 0 {
		q.Set("limit", strconv.Itoa(a.Limit))
	}
	if a.Q != "" {
		q.Set("q", a.Q)
	}
	var found struct {
		Asked object `json:"asked"`
		AsOf  string `json:"as_of"`
		Kinds []struct {
			Type       string   `json:"type"`
			Title      string   `json:"title"`
			Summary    string   `json:"summary"`
			CanPlay    bool     `json:"can_play"`
			PlayedBy   []object `json:"played_by"`
			LookedAt   string   `json:"looked_at,omitempty"`
			Every      float64  `json:"looks_every_seconds,omitempty"`
			LookWith   []string `json:"look_with"`
			Channels   []object `json:"channels"`
			More       int      `json:"more"`
			Unreadable []object `json:"unreadable"`
		} `json:"kinds"`
	}
	if err := c.get("/v1/channels", q, &found); err != nil {
		return nil, err
	}
	for _, k := range found.Kinds {
		for _, one := range slices.Concat(k.Channels, k.Unreadable) {
			if id, _ := one["receiver_id"].(string); unlessMain(id) == "" {
				delete(one, "receiver_id")
			}
		}
		if len(k.Channels) == 0 && c.mayScan(k.LookWith[0]) {
			c.suggest("aetherrf_submit_scan", newScan(k.LookWith[0]), "Look for "+cmp.Or(map[string]string{"tv_broadcast": "television channels", "fm_broadcast": "FM stations"}[k.Type], "weather channels")+" now.")
		}
	}
	out := object{"as_of": found.AsOf, "kinds": found.Kinds}
	if found.Asked != nil {
		out["asked"] = found.Asked
	}
	return out, nil
}
