package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/lithix-src/aetherrf/internal/authority"
)

type object = map[string]any

// call is one use of a tool.
type call struct {
	ctx        context.Context
	server     *server
	who        authority.Principal
	credential string
	address    string // Of the page, as this caller reaches the station. Empty for the local model.
	raw        json.RawMessage
	next       []action
}

// action is a suggestion.
type action struct {
	Tool      string `json:"tool"`
	Arguments object `json:"arguments,omitempty"`
	Why       string `json:"why"`
}

func (c *call) suggest(tool string, args object, why string) {
	c.next = append(c.next, action{tool, args, why})
}

// usable leaves out what this caller may not use.
func (c *call) usable(all []action) []action {
	out := []action{}
	for _, a := range all {
		for _, t := range c.server.tools {
			if t.def.Name == a.Tool && c.who.May(t.needs) {
				out = append(out, a)
			}
		}
	}
	return out
}

func (c *call) do(t *tool) (object, error) {
	if !c.server.limits.allow(c.who.ID()) {
		return nil, &refusal{Code: "rate_limited", Detail: fmt.Sprintf("more than %d calls a minute", perMinute)}
	}
	if len(c.raw) == 0 || string(c.raw) == "null" {
		c.raw = json.RawMessage("{}")
	}
	var args any
	if err := json.Unmarshal(c.raw, &args); err != nil {
		return nil, badArgument("arguments: %v", err)
	}
	if err := t.input.Validate(args); err != nil {
		return nil, badArgument("%v", err)
	}
	return t.run(c)
}

// args decodes the arguments, which have been validated.
func args[T any](c *call) (T, error) {
	var out T
	if err := json.Unmarshal(c.raw, &out); err != nil {
		return out, badArgument("%v", err)
	}
	return out, nil
}

// recorder keeps the API's answer in memory.
type recorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *recorder) Header() http.Header { return r.header }

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	r.WriteHeader(http.StatusOK)
	return r.body.Write(b)
}

// request sends one request to the station's API as the caller, and decodes the answer
// into out unless that is nil. An answer that is not a success becomes a refusal.
func (c *call) request(method, path string, query url.Values, key string, body, out any) (status int, err error) {
	var sent []byte
	if body != nil {
		if sent, err = json.Marshal(body); err != nil {
			return 0, err
		}
	}
	target := "http://localhost" + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	r, err := http.NewRequestWithContext(c.ctx, method, target, bytes.NewReader(sent))
	if err != nil {
		return 0, err
	}
	r.Header.Set("Authorization", c.credential)
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	rec := &recorder{header: http.Header{}}
	c.server.api.ServeHTTP(rec, r)
	if rec.status >= http.StatusMultipleChoices && rec.status < http.StatusBadRequest {
		// An ID such as ".." names another path, and the API answers with a redirect.
		return rec.status, &refusal{Code: "not_found", Detail: "not a valid ID"}
	}
	if rec.status >= http.StatusBadRequest {
		p := &refusal{}
		if err := json.Unmarshal(rec.body.Bytes(), p); err != nil || p.Code == "" {
			return rec.status, fmt.Errorf("%s %s answered %d", method, path, rec.status)
		}
		return rec.status, p
	}
	if out == nil || rec.body.Len() == 0 {
		return rec.status, nil
	}
	return rec.status, json.Unmarshal(rec.body.Bytes(), out)
}

func (c *call) get(path string, query url.Values, out any) error {
	_, err := c.request(http.MethodGet, path, query, "", nil, out)
	return err
}

// in joins an API path and an ID that came from a model.
func in(path, id string) string { return path + "/" + url.PathEscape(id) }
