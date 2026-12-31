package mcp

import (
	"context"
	"encoding/json"
	"math"
	"net/url"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/authority"
)

const readSurroundings = "aetherrf_read_surroundings"

// surroundings leaves out every coordinate: names, distances and directions answer the questions.
func surroundings(c *call) (object, error) {
	a, err := args[struct {
		Kind, Name   string
		Hours, Limit int
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	for name, v := range map[string]string{"kind": a.Kind, "name": a.Name} {
		if v != "" {
			q.Set(name, v)
		}
	}
	for name, v := range map[string]int{"hours": a.Hours, "limit": a.Limit} {
		if v != 0 {
			q.Set(name, strconv.Itoa(v))
		}
	}
	var got struct {
		Known     bool            `json:"known"`
		SharedAt  string          `json:"shared_at"`
		AccuracyM float64         `json:"accuracy_m"`
		Around    []object        `json:"around"`
		Looked    json.RawMessage `json:"looked"`
	}
	if err := c.get("/v1/place/around", q, &got); err != nil {
		return nil, err
	}
	if !got.Known {
		return object{"known": false}, nil
	}
	tenth := func(v float64) float64 { return math.Round(v*10) / 10 }
	for _, one := range got.Around {
		meters, _ := one["distance_m"].(float64)
		one["distance_km"], one["distance_miles"] = tenth(meters/1000), tenth(meters/1609.344)
		delete(one, "distance_m")
		delete(one, "latitude")
		delete(one, "longitude")
	}
	if len(got.Around) == 0 && a.Name != "" {
		c.suggest(readSurroundings, object{}, "Nothing has that in its name. See what is near.")
	}
	return object{"known": true, "shared_at": got.SharedAt, "accuracy_km": tenth(got.AccuracyM/1000 + 0.05), "around": got.Around, "records_looked_in": got.Looked}, nil
}

// GuidingTool describes the tool for what is around us to a model.
func (b *Toolbox) GuidingTool() ReadingTool {
	raw, _ := b.guide.def.InputSchema.(json.RawMessage)
	return ReadingTool{b.guide.def.Name, b.guide.def.Title, b.guide.def.Description, raw}
}

// Surroundings reads what is around us for p, who has to have the right to. If it is refused, ok is
// false and the text says why, in words for a model.
func (b *Toolbox) Surroundings(ctx context.Context, p authority.Principal, arguments json.RawMessage) (text string, ok bool, err error) {
	return b.apart(ctx, p.Locating(), b.guide, arguments)
}
