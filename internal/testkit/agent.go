package testkit

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/mcp"
)

const protocol = "2026-07-28"

// Tool is a tool as the committed contract defines it.
type Tool struct {
	Name, Description, Needs    string
	InputSchema, OutputSchema   map[string]any
	Annotations                 map[string]bool
	inputResolved, outputSchema *jsonschema.Resolved
}

// Tools reads the tools from api/mcp, independently of the server's own reader.
var Tools = sync.OnceValues(func() ([]Tool, error) {
	var raw []byte
	for _, name := range []string{"shared", "read", "finder", "lookup", "channels", "refresh", "library", "logs", "visuals", "outputs", "together", "dashboard", "place", "mesh", "operate", "manage"} {
		b, err := os.ReadFile(filepath.Join(Root(), "api", "mcp", name+".yaml"))
		if err != nil {
			return nil, err
		}
		raw = append(append(raw, b...), '\n')
	}
	var doc struct{ Read, Find, Lookup, Channels, Refresh, Library, Logs, Visuals, Outputs, Together, Dashboard, Place, Mesh, Operate, Manage []map[string]any }
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	var out []Tool
	for _, m := range slices.Concat(doc.Read, doc.Find, doc.Lookup, doc.Channels, doc.Refresh, doc.Library, doc.Logs, doc.Visuals, doc.Outputs, doc.Together, doc.Dashboard, doc.Place, doc.Mesh, doc.Operate, doc.Manage) {
		b, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		var t Tool
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}
		if t.inputResolved, err = resolve(t.InputSchema); err != nil {
			return nil, err
		}
		if t.outputSchema, err = resolve(t.OutputSchema); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
})

func resolve(schema map[string]any) (*jsonschema.Resolved, error) {
	b, err := json.Marshal(schema)
	if err != nil {
		return nil, err
	}
	var s jsonschema.Schema
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return s.Resolve(nil)
}

// ContractTools returns the tools of the contract.
func ContractTools(t testing.TB) []Tool {
	t.Helper()
	tools, err := Tools()
	if err != nil {
		t.Fatalf("api/mcp: %v", err)
	}
	return tools
}

// NextAction is something that an answer suggests.
type NextAction struct {
	Tool, Why string
	Arguments map[string]any
}

// ToolError is the answer to a call that was refused.
type ToolError struct {
	Error struct {
		Code, Reason, Detail, Advice, Retry string
		OldestCursor                        string `json:"oldest_cursor"`
		MissedEvents                        int64  `json:"missed_events"`
	}
	Next []NextAction `json:"next_actions"`
}

// Agent uses the MCP endpoint with one credential, and checks every answer against the
// contract.
type Agent struct {
	w     *World
	token string
	on    http.Handler
}

// Agent returns a client of the MCP endpoint.
func (w *World) Agent(token string) Agent { return Agent{w: w, token: token} }

// On makes the agent use one handler for all of its calls, which can then count them.
func (a Agent) On(h http.Handler) Agent { a.on = h; return a }

// MCPHandler is the network port of a station that has MCP turned on.
func (w *World) MCPHandler() http.Handler {
	return mcp.Handler(w.st.NetworkHandler(), w.st, "test", w.st.Log())
}

// Post sends one message and returns the raw answer.
func (a Agent) Post(method, name string, params map[string]any, change func(*http.Request)) *httptest.ResponseRecorder {
	a.w.T.Helper()
	params["_meta"] = map[string]any{
		"io.modelcontextprotocol/protocolVersion":    protocol,
		"io.modelcontextprotocol/clientInfo":         map[string]any{"name": "testkit", "version": "1"},
		"io.modelcontextprotocol/clientCapabilities": map[string]any{},
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		a.w.T.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "http://localhost/mcp", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", protocol)
	req.Header.Set("Mcp-Method", method)
	if name != "" {
		req.Header.Set("Mcp-Name", name)
	}
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	if change != nil {
		change(req)
	}
	rec := httptest.NewRecorder()
	h := a.on
	if h == nil {
		h = a.w.MCPHandler()
	}
	h.ServeHTTP(rec, req)
	return rec
}

func (a Agent) result(method, name string, params map[string]any, into any) {
	a.w.T.Helper()
	rec := a.Post(method, name, params, nil)
	raw, _ := io.ReadAll(rec.Body)
	var reply struct{ Result, Error json.RawMessage }
	if err := json.Unmarshal(raw, &reply); err != nil || rec.Code != http.StatusOK || reply.Error != nil {
		a.w.T.Fatalf("%s %s: %d %s", method, name, rec.Code, raw)
	}
	if err := json.Unmarshal(reply.Result, into); err != nil {
		a.w.T.Fatalf("%s %s: %v", method, name, err)
	}
}

// Listed returns the names of the tools that this credential sees, in order.
func (a Agent) Listed() []string {
	a.w.T.Helper()
	var out struct{ Tools []struct{ Name string } }
	a.result("tools/list", "", map[string]any{}, &out)
	names := []string{}
	for _, t := range out.Tools {
		names = append(names, t.Name)
	}
	return names
}

type toolResult struct {
	IsError bool
	Content []struct{ Type, Text string }
	// Structured is absent from an error.
	Structured json.RawMessage `json:"structuredContent"`
}

func (a Agent) call(tool string, args any) toolResult {
	a.w.T.Helper()
	var out toolResult
	a.result("tools/call", tool, map[string]any{"name": tool, "arguments": args}, &out)
	if len(out.Content) != 1 || out.Content[0].Type != "text" {
		a.w.T.Fatalf("%s: want one text, got %+v", tool, out.Content)
	}
	return out
}

func (a Agent) checkNext(tool string, next []NextAction) {
	a.w.T.Helper()
	listed := a.Listed()
	for _, n := range next {
		if !slices.Contains(listed, n.Tool) {
			a.w.T.Errorf("%s suggests %s, which this caller may not use", tool, n.Tool)
			continue
		}
		args := n.Arguments
		if args == nil {
			args = map[string]any{}
		}
		if err := a.find(n.Tool).inputResolved.Validate(args); err != nil {
			a.w.T.Errorf("%s suggests %s with bad arguments %v: %v", tool, n.Tool, args, err)
		}
	}
}

func (a Agent) find(name string) Tool {
	a.w.T.Helper()
	for _, t := range ContractTools(a.w.T) {
		if t.Name == name {
			return t
		}
	}
	a.w.T.Fatalf("no tool %s in the contract", name)
	return Tool{}
}

// Use calls a tool that must work.
func Use[T any](a Agent, tool string, args any) T {
	a.w.T.Helper()
	res := a.call(tool, args)
	if res.IsError {
		a.w.T.Fatalf("%s: %s", tool, res.Content[0].Text)
	}
	if strings.TrimSpace(res.Content[0].Text) != string(res.Structured) {
		a.w.T.Errorf("%s: the text differs from the structured content", tool)
	}
	var plain any
	var next struct {
		Next []NextAction `json:"next_actions"`
	}
	var out T
	for _, into := range []any{&plain, &next, &out} {
		if err := json.Unmarshal(res.Structured, into); err != nil {
			a.w.T.Fatalf("%s: %v: %s", tool, err, res.Structured)
		}
	}
	if err := a.find(tool).outputSchema.Validate(plain); err != nil {
		a.w.T.Fatalf("%s breaks the contract: %v: %s", tool, err, res.Structured)
	}
	a.checkNext(tool, next.Next)
	return out
}

// UseRefused calls a tool that must be refused with a code.
func (a Agent) UseRefused(code, tool string, args any) ToolError {
	a.w.T.Helper()
	res := a.call(tool, args)
	var out ToolError
	if !res.IsError || res.Structured != nil {
		a.w.T.Fatalf("%s: want an error, got %s", tool, res.Content[0].Text)
	}
	if err := json.Unmarshal([]byte(res.Content[0].Text), &out); err != nil {
		a.w.T.Fatalf("%s: %v", tool, err)
	}
	if out.Error.Code != code || out.Error.Advice == "" || !slices.Contains([]string{"no", "fix_arguments", "same_arguments", "later"}, out.Error.Retry) {
		a.w.T.Fatalf("%s: want %s, got %+v", tool, code, out.Error)
	}
	a.checkNext(tool, out.Next)
	return out
}
