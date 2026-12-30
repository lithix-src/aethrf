package toolservers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/models"
)

// callWeb carries out one operation of a program that speaks no MCP.
func (s Server) callWeb(ctx context.Context, way *models.Reach, tool Tool, arguments json.RawMessage) Outcome {
	i := slices.IndexFunc(s.Operations, func(o Operation) bool { return o.Name == tool.Name })
	if i < 0 {
		return Outcome{State: Failed, Detail: "The operation is gone, so nothing was sent."}
	}
	o := s.Operations[i]
	r, wrong := o.request(ctx, s.URL, arguments)
	if wrong != "" {
		return Outcome{State: Failed, Detail: wrong + " Nothing was sent."}
	}
	resp, err := way.HTTP.Do(r)
	if err != nil {
		return maybeSent(way.Failure(ctx, err, "the connection broke"))
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return maybeSent(way.Failure(ctx, err, "its answer broke off"))
	}
	text := way.Hide(strings.TrimSpace(string(body)))
	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
		text = "(It answered with something that is no text.)"
	}
	switch c := resp.StatusCode; {
	case c >= 500:
		return Outcome{State: Unknown, Reason: "server_error", Detail: fmt.Sprintf("It answers with status %d, so it is not known what was done.", c), Text: text}
	case c >= 400:
		return Outcome{State: Failed, Detail: fmt.Sprintf("It says no, with status %d.", c), Text: text}
	}
	if o.AnswerAt != "" {
		part, ok := at(body, o.AnswerAt)
		if ok {
			text = way.Hide(part)
		} else {
			text = "(The answer has no part " + o.AnswerAt + ". This is all of it.)\n" + text
		}
	}
	if text == "" {
		text = fmt.Sprintf("(It answered with status %d and without any text.)", resp.StatusCode)
	}
	return Outcome{State: Done, Text: text}
}

func (o Operation) request(ctx context.Context, address string, arguments json.RawMessage) (r *http.Request, wrong string) {
	var given map[string]json.RawMessage
	if json.Unmarshal(arguments, &given) != nil {
		return nil, "The arguments are no JSON object."
	}
	path, fixed, _ := strings.Cut(o.Path, "?")
	query, _ := url.ParseQuery(fixed)
	body := map[string]json.RawMessage{}
	_ = json.Unmarshal(o.Fixed, &body)
	for _, p := range o.Parameters {
		raw, there := given[p.Name]
		delete(given, p.Name)
		if !there || string(raw) == "null" {
			if p.Required {
				return nil, "It needs " + p.Name + "."
			}
			continue
		}
		plain, ok := p.plain(raw)
		if !ok {
			return nil, p.Name + " must be of the type " + p.Type + "."
		}
		switch p.In {
		case "path":
			if plain == "" || plain == "." || plain == ".." {
				return nil, p.Name + " cannot be this."
			}
			path = strings.ReplaceAll(path, "{"+p.Name+"}", url.PathEscape(plain))
		case "query":
			query.Set(p.Name, plain)
		case "body":
			body[p.Name] = raw
		}
	}
	for name := range given {
		return nil, "It has no parameter " + name + "."
	}
	to := address + path
	if len(query) > 0 {
		to += "?" + query.Encode()
	}
	var content io.Reader
	kind := ""
	switch {
	case o.Method == http.MethodGet || o.Method == http.MethodDelete:
	case o.SendAs == "form":
		values := url.Values{}
		for name, raw := range body {
			plain := string(raw)
			_ = json.Unmarshal(raw, &plain) // Only a text loses its quotes.
			values.Set(name, plain)
		}
		content, kind = strings.NewReader(values.Encode()), "application/x-www-form-urlencoded"
	default:
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, "The arguments cannot be sent."
		}
		content, kind = strings.NewReader(string(raw)), "application/json"
	}
	r, err := http.NewRequestWithContext(ctx, o.Method, to, content)
	if err != nil {
		return nil, "The address cannot be used."
	}
	r.Header.Set("Accept", "application/json, text/plain;q=0.9, */*;q=0.5")
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	return r, ""
}

// plain is a value as it stands in an address.
func (p Parameter) plain(raw json.RawMessage) (string, bool) {
	switch p.Type {
	case "string":
		var s string
		err := json.Unmarshal(raw, &s)
		return s, err == nil
	case "boolean":
		var b bool
		err := json.Unmarshal(raw, &b)
		return strconv.FormatBool(b), err == nil
	case "integer":
		var n int64
		err := json.Unmarshal(raw, &n)
		return strconv.FormatInt(n, 10), err == nil
	}
	var n json.Number
	return string(raw), raw[0] != '"' && json.Unmarshal(raw, &n) == nil
}

// at follows a JSON Pointer.
func at(body []byte, pointer string) (string, bool) {
	now := json.RawMessage(body)
	for _, step := range strings.Split(pointer, "/")[1:] {
		step = strings.ReplaceAll(strings.ReplaceAll(step, "~1", "/"), "~0", "~")
		var object map[string]json.RawMessage
		var list []json.RawMessage
		if json.Unmarshal(now, &object) == nil && object != nil {
			next, ok := object[step]
			if !ok {
				return "", false
			}
			now = next
			continue
		}
		n, err := strconv.Atoi(step)
		if err != nil || json.Unmarshal(now, &list) != nil || n < 0 || n >= len(list) {
			return "", false
		}
		now = list[n]
	}
	if text := ""; json.Unmarshal(now, &text) == nil {
		return text, true
	}
	return string(tidy(now)), true
}

// knock finds out whether anything answers. Any answer will do but a request for a token.
func (s Server) knock(ctx context.Context, way *models.Reach) error {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"/", nil)
	if err != nil {
		return err
	}
	resp, err := way.HTTP.Do(r)
	if f := (*models.Failure)(nil); errors.As(err, &f) && f.Status >= 300 && f.Status < 400 {
		return nil // Something is there. Its operations have addresses of their own.
	}
	if err != nil {
		return err
	}
	return resp.Body.Close()
}
