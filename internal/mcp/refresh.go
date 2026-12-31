package mcp

import (
	"net/http"

	"github.com/lithix-src/aetherrf/internal/refresh"
)

func readRefresh(c *call) (object, error) {
	out := object{}
	if err := c.get("/v1/refresh", nil, &out); err != nil {
		return nil, err
	}
	return c.refreshed(out), nil
}

// startRefresh can be repeated: while a round runs, the station answers with that one.
func startRefresh(c *call) (object, error) {
	body, err := args[object](c)
	if err != nil {
		return nil, err
	}
	out := object{}
	if _, err := c.request(http.MethodPost, "/v1/refresh", nil, "", body, &out); err != nil {
		return nil, err
	}
	return c.refreshed(out), nil
}

func (c *call) refreshed(out object) object {
	round, _ := out["round"].(map[string]any)
	switch {
	case round != nil && round["ended_at"] == nil:
		c.suggest("aetherrf_read_refresh", nil, "See how far it is. The other steps follow by themselves.")
	case out["looked_at"] == nil && c.mayScan(refresh.Kinds[0].Recipes[0]):
		c.suggest("aetherrf_refresh", nil, "Not everything was looked at here yet. This takes about 3 minutes.")
	}
	news, _ := out["news"].([]any)
	for i, one := range news {
		if n, ok := one.(map[string]any); ok && i < 2 {
			c.suggest("aetherrf_read_observations", object{"observation_id": n["observation_id"]}, "See the record behind this news.")
		}
	}
	return out
}
