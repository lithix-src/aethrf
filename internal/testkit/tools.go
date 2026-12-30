package testkit

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolsHost is the name of the scripted tool server in the network of a test.
const ToolsHost = "tools.lan"

// ToolCall is one request that a scripted tool server got.
type ToolCall struct {
	Method, Path string
	Query        url.Values
	Header       http.Header
	Body         string
}

// ToolUse is one use of a tool of a scripted MCP server.
type ToolUse struct{ Tool, Arguments string }

// OwnTool is one that a scripted MCP server offers.
type OwnTool struct {
	Name, Description string
	Schema            string // Empty means one text, named text.
	OnlyReads         bool
	Says              string
	Fails             bool          // It says that it did not work.
	Wait              time.Duration // Before it answers.
}

// ToolServer stands for a program of the owner's: an MCP server, or one that answers web requests.
type ToolServer struct {
	// Tools are those of an MCP server. Older makes it speak only HTTP with SSE.
	Tools []OwnTool
	Older bool
	// Answer makes it something else than an MCP server.
	Answer func(ToolCall) (status int, body string)
	// Token is what it wants to see, if anything, and Address where it is.
	Token, Address string
	Down           bool
	Redirect       string

	mu    sync.Mutex
	calls []ToolCall
	uses  []ToolUse
	ln    *pipes
}

func (s *ToolServer) address() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Address == "" {
		return "192.168.1.30"
	}
	return s.Address
}

// Calls returns every request so far.
func (s *ToolServer) Calls() []ToolCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]ToolCall(nil), s.calls...)
}

// Uses returns every use of a tool so far.
func (s *ToolServer) Uses() []ToolUse {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]ToolUse(nil), s.uses...)
}

// Set changes the server while a test runs.
func (s *ToolServer) Set(f func(*ToolServer)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(s)
}

func (s *ToolServer) dial(ctx context.Context) (net.Conn, error) {
	s.mu.Lock()
	down, ln := s.Down, s.ln
	s.mu.Unlock()
	if down || ln == nil {
		return nil, errors.New("connection refused")
	}
	return ln.dial(ctx)
}

// Serve answers until the test ends.
func (s *ToolServer) Serve(t testing.TB) { t.Cleanup(s.Start()) }

// Start answers until stop is called.
func (s *ToolServer) Start() (stop func()) {
	s.ln = &pipes{conns: make(chan net.Conn), done: make(chan struct{})}
	newer := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return s.server() }, &sdk.StreamableHTTPOptions{Stateless: true})
	older := sdk.NewSSEHandler(func(*http.Request) *sdk.Server { return s.server() }, nil)
	srv := &http.Server{ReadHeaderTimeout: time.Hour, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
		c := ToolCall{r.Method, r.URL.EscapedPath(), r.URL.Query(), r.Header.Clone(), string(body)}
		s.mu.Lock()
		s.calls = append(s.calls, c)
		token, to, old, answer := s.Token, s.Redirect, s.Older, s.Answer
		s.mu.Unlock()
		switch {
		case to != "":
			http.Redirect(w, r, to, http.StatusTemporaryRedirect)
		case token != "" && r.Header.Get("Authorization") != "Bearer "+token && r.Header.Get("X-Api-Key") != token:
			w.WriteHeader(http.StatusUnauthorized)
		case answer != nil:
			status, text := answer(c)
			w.WriteHeader(status)
			_, _ = io.WriteString(w, text)
		case old:
			older.ServeHTTP(w, r)
		default:
			newer.ServeHTTP(w, r)
		}
	})}
	ended := make(chan struct{})
	go func() { defer close(ended); _ = srv.Serve(s.ln) }()
	return func() { _ = srv.Close(); <-ended }
}

func (s *ToolServer) server() *sdk.Server {
	out := sdk.NewServer(&sdk.Implementation{Name: "workshop", Version: "1"}, nil)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.Tools {
		schema := t.Schema
		if schema == "" {
			schema = `{"type":"object","properties":{"text":{"type":"string"}}}`
		}
		out.AddTool(&sdk.Tool{Name: t.Name, Description: t.Description, InputSchema: rawJSON(schema), Annotations: &sdk.ToolAnnotations{ReadOnlyHint: t.OnlyReads}},
			func(ctx context.Context, r *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
				s.mu.Lock()
				s.uses = append(s.uses, ToolUse{t.Name, string(r.Params.Arguments)})
				s.mu.Unlock()
				select {
				case <-time.After(t.Wait):
				case <-ctx.Done():
				case <-s.ln.done:
				}
				return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: t.Says}}, IsError: t.Fails}, nil
			})
	}
	return out
}

// rawJSON is a schema as the server writes it.
type rawJSON string

// MarshalJSON implements json.Marshaler.
func (r rawJSON) MarshalJSON() ([]byte, error) { return []byte(r), nil }
