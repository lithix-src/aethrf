package mcp

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// short are the parts of an output that a list of all has. The rest comes with its name.
var short = []string{"name", "title", "form", "shows", "available", "reason"}

// full are the parts of one output.
var full = append(slices.Clone(short), "how", "when", "signals", "page", "data")

func listOutputs(c *call) (object, error) {
	a, err := args[struct {
		Name  string `json:"name"`
		After *int   `json:"after"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if a.After != nil {
		q.Set("after", strconv.Itoa(*a.After))
	}
	var list struct {
		Version  string   `json:"version"`
		Revision int      `json:"revision"`
		Outputs  []object `json:"outputs"`
		Changes  []object `json:"changes"`
	}
	if err := c.get("/v1/outputs", q, &list); err != nil {
		return nil, err
	}
	keys, items, names := short, []object{}, []string{}
	if a.Name != "" {
		keys = full
	}
	for _, o := range list.Outputs {
		name, _ := o["name"].(string)
		names = append(names, name)
		if a.Name != "" && a.Name != name {
			continue
		}
		one := object{}
		for _, k := range keys {
			if v, ok := o[k]; ok {
				one[k] = v
			}
		}
		items = append(items, one)
	}
	if len(items) == 0 {
		return nil, &refusal{Code: "not_found", Detail: "there is no output " + a.Name + ". There are: " + strings.Join(names, ", ")}
	}
	out := object{"version": list.Version, "revision": list.Revision, "outputs": items}
	if a.After != nil {
		out["changes"] = list.Changes
	}
	if a.Name == "" {
		c.suggest("aetherrf_list_outputs", object{"name": names[0]}, "See where the data of one is and how to show it, with its name.")
	}
	c.suggest("aetherrf_show_visual", nil, "Give the person a link to the picture that fits the newest record.")
	return out, nil
}
