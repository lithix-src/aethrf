// Package toolservers lets the owner's local agent use programs of the owner's own: MCP servers, and
// others that answer web requests. The owner registers each and chooses its tools.
package toolservers

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Kinds of servers.
const (
	MCP    = "mcp"
	MCPSSE = "mcp_sse"
	HTTP   = "http"
)

// What a server may get.
const (
	Words   = "words"
	Records = "records"
)

// How a tool can be used.
const (
	Off    = "off"
	Ask    = "ask"
	Itself = "itself"
)

// These protect a small model and the owner's overview, so they are no settings.
const (
	MostServers = 10
	MostOn      = 16 // Tools that are turned on, of all servers.
	mostTools   = 100
	mostSchema  = 6000 // Bytes of one description of arguments.
	mostText    = 2000 // Characters of one description.
	CallTime    = 25 * time.Second
)

// Server is one that an owner registered. It never holds the token.
type Server struct {
	Name        string      `json:"name"`
	Title       string      `json:"title"`
	Kind        string      `json:"kind"`
	URL         string      `json:"url"`
	HasToken    bool        `json:"has_token"`
	TokenHeader string      `json:"token_header,omitempty"`
	AllowPublic bool        `json:"allow_public"`
	Shares      string      `json:"shares"`
	Everyone    bool        `json:"everyone"`
	Operations  []Operation `json:"operations,omitempty"`
	LookedAt    string      `json:"looked_at,omitempty"`
	Problem     *Problem    `json:"problem,omitempty"`
	LeftOut     int         `json:"left_out,omitempty"`
	Tools       []Tool      `json:"tools"`
}

// Problem is why the newest look did not work.
type Problem struct {
	Reason string `json:"reason"`
	Detail string `json:"detail"`
	Advice string `json:"advice,omitempty"`
}

// Tool is one of a server, as the owner saw it.
type Tool struct {
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
	Use         string          `json:"use"`
	Changed     bool            `json:"changed,omitempty"`
	OnlyReads   bool            `json:"says_it_only_reads"`
}

// print tells one definition from another.
func (t Tool) print() string {
	sum := sha256.Sum256([]byte(t.Name + "\x00" + t.Description + "\x00" + string(t.Parameters)))
	return hex.EncodeToString(sum[:])
}

// Operation is one request that a program understands.
type Operation struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Method      string          `json:"method"`
	Path        string          `json:"path"`
	SendAs      string          `json:"send_as,omitempty"`
	Fixed       json.RawMessage `json:"fixed,omitempty"`
	AnswerAt    string          `json:"answer_at,omitempty"`
	Parameters  []Parameter     `json:"parameters,omitempty"`
}

// Parameter is one value of an operation.
type Parameter struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

var (
	inBraces      = regexp.MustCompile(`\{([^{}]*)\}`)
	operationName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,39}$`)
	parameterName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,59}$`)
	headerName    = regexp.MustCompile(`^[A-Za-z0-9-]{1,60}$`)
)

// reserved are headers that say something else than who is calling.
var reserved = []string{"host", "content-length", "content-type", "transfer-encoding", "connection", "accept", "user-agent", "cookie", "te", "trailer", "upgrade"}

// Check says what is wrong with a server that someone typed.
func (s Server) Check() error {
	switch {
	case s.Title == "" || utf8.RuneCountInString(s.Title) > 60:
		return errors.New("title must have 1 to 60 characters")
	case s.Kind != MCP && s.Kind != MCPSSE && s.Kind != HTTP:
		return errors.New("kind must be mcp, mcp_sse or http. A program without an address needs a bridge, which docs/TOOL_SERVERS.md explains")
	case s.Shares != Words && s.Shares != Records:
		return errors.New("shares must be words or records")
	case s.TokenHeader != "" && (!headerName.MatchString(s.TokenHeader) || slices.Contains(reserved, strings.ToLower(s.TokenHeader))):
		return errors.New("token_header cannot be this one")
	case s.Kind == HTTP && (len(s.Operations) == 0 || len(s.Operations) > 20):
		return errors.New("the kind http needs 1 to 20 operations")
	case s.Kind != HTTP && s.Operations != nil:
		return errors.New("operations are only for the kind http. An MCP server says itself what it can do")
	}
	names := map[string]bool{}
	for _, o := range s.Operations {
		if names[o.Name] {
			return fmt.Errorf("the operation %q is there twice", o.Name)
		}
		names[o.Name] = true
		if err := o.check(); err != nil {
			return fmt.Errorf("the operation %q: %w", o.Name, err)
		}
	}
	return nil
}

func (o Operation) check() error {
	path, fixed, _ := strings.Cut(o.Path, "?")
	_, badQuery := url.ParseQuery(fixed)
	noBody := o.Method == "GET" || o.Method == "DELETE"
	switch {
	case !operationName.MatchString(o.Name):
		return errors.New("its name must have lowercase letters, digits, _ and -, at most 40")
	case strings.TrimSpace(o.Description) == "" || utf8.RuneCountInString(o.Description) > 1000:
		return errors.New("description must have 1 to 1000 characters")
	case !slices.Contains([]string{"GET", "POST", "PUT", "PATCH", "DELETE"}, o.Method):
		return errors.New("method must be GET, POST, PUT, PATCH or DELETE")
	case !strings.HasPrefix(o.Path, "/") || strings.HasPrefix(o.Path, "//") || len(o.Path) > 300 || strings.ContainsAny(o.Path, "#\\ ") || slices.Contains(strings.Split(path, "/"), ".."):
		return errors.New("the path must begin with / and have no spaces, # or .. in it")
	case badQuery != nil || strings.ContainsAny(fixed, "{}"):
		return errors.New("what follows ? in path must be fixed values. Others are parameters in query")
	case o.SendAs != "" && o.SendAs != "json" && o.SendAs != "form":
		return errors.New("send_as must be json or form")
	case noBody && (o.SendAs != "" || o.Fixed != nil):
		return errors.New("GET and DELETE have no body, so send_as and fixed do not fit")
	case o.AnswerAt != "" && (!strings.HasPrefix(o.AnswerAt, "/") || len(o.AnswerAt) > 200):
		return errors.New("answer_at must be a JSON Pointer such as /data/items")
	case len(o.Parameters) > 12:
		return errors.New("it can have 12 parameters")
	}
	if o.Fixed != nil && (json.Unmarshal(o.Fixed, &map[string]any{}) != nil || len(o.Fixed) > 2000) {
		return errors.New("fixed must be a JSON object")
	}
	in := map[string]bool{}
	for _, m := range inBraces.FindAllStringSubmatch(path, -1) {
		in[m[1]] = true
	}
	seen := map[string]bool{}
	for _, p := range o.Parameters {
		switch {
		case !parameterName.MatchString(p.Name) || seen[p.Name]:
			return fmt.Errorf("the parameter %q has no name that works, or is there twice", p.Name)
		case p.In != "path" && p.In != "query" && p.In != "body":
			return fmt.Errorf("the parameter %s must be in path, query or body", p.Name)
		case p.In == "body" && noBody:
			return fmt.Errorf("GET and DELETE have no body for the parameter %s", p.Name)
		case !slices.Contains([]string{"string", "number", "integer", "boolean"}, p.Type):
			return fmt.Errorf("the type of %s must be string, number, integer or boolean", p.Name)
		case (p.In == "path") != in[p.Name]:
			return fmt.Errorf("{%s} must be in the path if the parameter is, and only then", p.Name)
		case p.In == "path" && !p.Required:
			return fmt.Errorf("%s is in the path, so it must be required", p.Name)
		case utf8.RuneCountInString(p.Description) > 300:
			return fmt.Errorf("the description of %s must have at most 300 characters", p.Name)
		}
		seen[p.Name] = true
		delete(in, p.Name)
	}
	if len(in) > 0 {
		return errors.New("each name in braces needs a parameter")
	}
	return nil
}

// tool is how the model sees an operation.
func (o Operation) tool() Tool {
	values, required := map[string]any{}, []string{}
	for _, p := range o.Parameters {
		one := map[string]string{"type": p.Type}
		if p.Description != "" {
			one["description"] = p.Description
		}
		values[p.Name] = one
		if p.Required {
			required = append(required, p.Name)
		}
	}
	schema := map[string]any{"type": "object", "properties": values, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}
	raw, _ := json.Marshal(schema)
	return Tool{Name: o.Name, Title: strings.ReplaceAll(o.Name, "_", " "), Description: o.Description, Parameters: raw, Use: Off, OnlyReads: o.Method == "GET"}
}

// Asked are the tools of the kind http, for which nobody has to be asked.
func (s Server) Asked() (out []Tool) {
	for _, o := range s.Operations {
		out = append(out, o.tool())
	}
	return out
}

// Adopt replaces the tools with those that a server has now. One that is new or differs is off.
func (s Server) Adopt(now []Tool) Server {
	was := map[string]Tool{}
	for _, t := range s.Tools {
		was[t.Name] = t
	}
	s.Tools = make([]Tool, 0, len(now))
	for _, t := range now {
		old, known := was[t.Name]
		t.Use, t.Changed = Off, known && (old.Use != Off || old.Changed)
		if known && old.print() == t.print() {
			t.Use, t.Changed = old.Use, old.Changed
		}
		s.Tools = append(s.Tools, t)
	}
	return s
}

// usable is a tool in a form that every model server takes, or false.
func usable(t Tool, schema any) (Tool, bool) {
	raw, err := json.Marshal(schema)
	if err != nil {
		return t, false
	}
	var parts map[string]json.RawMessage
	if json.Unmarshal(raw, &parts) != nil || parts == nil {
		return t, false
	}
	if parts["properties"] == nil { // Ollama refuses a request with a schema that has none.
		parts["properties"] = json.RawMessage("{}")
	}
	if parts["type"] == nil {
		parts["type"] = json.RawMessage(`"object"`)
	}
	delete(parts, "$schema")
	t.Parameters, _ = json.Marshal(parts)
	t.Description = strings.TrimSpace(t.Description)
	if t.Title == "" {
		t.Title = t.Name
	}
	return t, bytes.Equal(parts["type"], []byte(`"object"`)) && t.Name != "" && len(t.Name) <= 128 && len(t.Title) <= 200 &&
		len(t.Parameters) <= mostSchema && utf8.RuneCountInString(t.Description) <= mostText
}
