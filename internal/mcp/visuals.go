package mcp

import (
	"net/url"
	"strconv"
	"strings"
)

// showVisual finds the visual that fits, and says where a person can see it. The page draws it.
func showVisual(c *call) (object, error) {
	a, err := args[struct {
		Visual string `json:"visual"`
		Record string `json:"observation_id"`
		Hz     int64  `json:"frequency_hz"`
		Kind   string `json:"kind"`
		Hours  int    `json:"hours"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	for name, v := range map[string]string{"observation_id": a.Record, "kind": a.Kind, "frequency_hz": number(a.Hz), "hours": number(int64(a.Hours))} {
		if v != "" {
			q.Set(name, v)
		}
	}
	about := url.Values{}
	for name, v := range q {
		about[name] = v
	}
	if a.Visual != "" {
		q.Set("visual", a.Visual)
	}
	var chosen, all struct {
		Visuals []object `json:"visuals"`
	}
	if err := c.get("/v1/visuals", q, &chosen); err != nil {
		return nil, err
	}
	if len(chosen.Visuals) == 0 {
		return nil, &refusal{Code: "not_found", Detail: "nothing was recorded yet, so there is nothing to show"}
	}
	out := chosen.Visuals[0]
	for _, one := range chosen.Visuals {
		if one["ready"] == true { // The best one that has something in it.
			out = one
			break
		}
	}
	if a.Visual == "" {
		all = chosen
	} else if len(about) > 0 {
		if err := c.get("/v1/visuals", about, &all); err != nil {
			return nil, err
		}
	}
	fits := []string{}
	for _, one := range all.Visuals {
		if name, _ := one["visual"].(string); name != out["visual"] {
			fits = append(fits, name)
		}
	}
	out["also_fits"] = fits
	page, _ := out["page"].(string)
	if c.address != "" {
		out["link"] = strings.TrimSuffix(c.address, "/") + "/" + page
	}
	if out["ready"] != true {
		c.suggest("aetherrf_read_library", nil, "Find a way to record what is missing.")
	}
	if hz, ok := out["frequency_hz"].(float64); ok {
		c.suggest("aetherrf_explain_frequency", object{"frequency_hz": int64(hz)}, "See what is known about this frequency.")
	} else if id, ok := out["observation_id"].(string); ok {
		c.suggest("aetherrf_read_observations", object{"observation_id": id}, "Read the record that is shown.")
	}
	return out, nil
}

func number(n int64) string {
	if n == 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}
