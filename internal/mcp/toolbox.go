package mcp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/logs"
)

// Toolbox gives the station's own model the tools that agents have, without a network. It
// also only calls the API, and only what reads.
type Toolbox struct {
	tools   []*tool
	arrange *tool // Not among the others, because it changes something.
	guide   *tool // Not among the others, because reading alone is not enough for it.
	as      func(authority.Principal) http.Handler
	log     *logs.Log
	limits  *limiter
}

// ReadingTool describes one tool to a model.
type ReadingTool struct {
	Name, Title, Description string
	Parameters               json.RawMessage
}

// NewToolbox needs the API as a certain caller sees it.
func NewToolbox(as func(authority.Principal) http.Handler, log *logs.Log) *Toolbox {
	tools, err := catalog()
	if err != nil {
		panic("api/mcp: " + err.Error()) // The files are part of the binary.
	}
	b := &Toolbox{as: as, log: log, limits: newLimiter()}
	for _, t := range tools {
		// Opinions, also its own from before, are no source for an answer.
		if t.needs == authority.Read && t.def.Name != "aetherrf_read_interpretations" {
			b.tools = append(b.tools, t)
		}
		if t.def.Name == setDashboardView {
			b.arrange = t
		}
		if t.def.Name == readSurroundings {
			b.guide = t
		}
	}
	return b
}

// Tools lists them in the contract's order.
func (b *Toolbox) Tools() []ReadingTool {
	var out []ReadingTool
	for _, t := range b.tools {
		raw, _ := t.def.InputSchema.(json.RawMessage)
		out = append(out, ReadingTool{t.def.Name, t.def.Title, t.def.Description, withProperties(raw)})
	}
	return out
}

// withProperties names the arguments also of a tool that has none. Otherwise Ollama refuses
// the request, and with it every tool.
func withProperties(schema json.RawMessage) json.RawMessage {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(schema, &fields); err != nil || fields["properties"] != nil {
		return schema
	}
	fields["properties"] = json.RawMessage("{}")
	raw, err := json.Marshal(fields)
	if err != nil {
		return schema
	}
	return raw
}

// Use calls a tool as p, who gets no more than reading. If it is refused, ok is false and
// the text says why, in words for a model.
func (b *Toolbox) Use(ctx context.Context, p authority.Principal, name string, arguments json.RawMessage) (text string, ok bool, err error) {
	// What it calls can only read. What it is told is what the person may do: a model that read
	// “usable: false” everywhere said that scans were restricted.
	reads := p.Reading()
	for _, t := range b.tools {
		if t.def.Name != name {
			continue
		}
		c := &call{ctx: ctx, server: &server{tools: b.tools, api: b.as(reads), log: b.log, limits: b.limits}, who: p, raw: arguments}
		out, err := c.do(t)
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		if err != nil {
			r := asRefusal(err)
			c.server.note(p, t, r, err)
			r.advise()
			return "The arguments or the request were refused: " + r.Detail + " " + r.Advice, false, nil
		}
		// What agents may do next, and what this caller may do, is not for this model: it has rules of
		// its own. Neither are the jobs
		// behind records: they explain nothing, and may be someone else's.
		delete(out, "next_actions")
		delete(out, "you")
		if records, ok := out["observations"].([]object); ok {
			for _, one := range records {
				delete(one, "job_id")
			}
		}
		raw, err := json.Marshal(out)
		return string(raw), err == nil, err
	}
	return "There is no tool " + name + " here. You can only read, with the tools that you were given.", false, nil
}
