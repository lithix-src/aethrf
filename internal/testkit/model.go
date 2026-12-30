package testkit

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"
)

// ModelCall is one request that a scripted model server got.
type ModelCall struct {
	Method, Path, Key, Body string
}

// ModelAsk is what a script gets: the conversation so far, and the names of the tools.
type ModelAsk struct {
	Messages []ModelMessage
	Tools    []string
	// Direct is true if it was asked not to think first.
	Direct bool
}

// Last is the text of the newest message.
func (a ModelAsk) Last() string { return a.Messages[len(a.Messages)-1].Content }

// ModelMessage is one message of a conversation.
type ModelMessage struct{ Role, Content string }

// ModelUse is a tool that a script wants to use, with its arguments as JSON.
type ModelUse struct{ Tool, Arguments string }

// ModelSay is the answer of a script. It comes after Wait, unless the station gives up first.
type ModelSay struct {
	Text string
	// Breaks is what the server reports instead of an answer.
	Breaks string
	// Thought comes apart from the answer.
	Thought string
	Uses    []ModelUse
	Cut     bool
	Wait    time.Duration
}

// Model is a scripted server with the API that vLLM, Ollama and LM Studio share. It is
// reached through a network of its own in memory. The zero value works well.
type Model struct {
	// Names is what it offers. Empty means test-model.
	Names []string
	// Kind makes it answer like ollama, lm_studio or vllm also outside of the shared API.
	Kind string
	// Address is where its host name leads. Empty means an address of a private network.
	Address string
	// Hosts are the only names that lead anywhere, if there are any. Listens is the only address
	// that accepts connections, or empty for all of them.
	Hosts   map[string]string
	Listens string
	Key     string
	Context int // In words. Zero is plenty.

	NoTools      bool // It answers in text only.
	RefusesTools bool // It answers 400 to a request with tools.
	BadArguments bool // It calls the tool with something that is not JSON.
	Ignores      bool // It does not use what the tool returned.
	HidesUsage   bool
	Hangs        bool   // It accepts requests and never answers.
	Down         bool   // Nothing listens.
	Redirect     string // It sends everyone there.
	Status       int    // It answers everything with this.
	// Script answers in place of the behavior above, except to what is not a question.
	Script func(ModelAsk) ModelSay
	// Web is what else can be reached, if anything.
	Web *Web
	// Tools is a tool server of the owner's at tools.lan, or nil.
	Tools *ToolServer

	mu     sync.Mutex
	calls  []ModelCall
	dialed []string
	ln     *pipes
}

// Calls returns every request so far.
func (m *Model) Calls() []ModelCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]ModelCall(nil), m.calls...)
}

// Dialed returns the addresses that the station tried to connect to.
func (m *Model) Dialed() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.dialed...)
}

// Lookup finds the address of a host. It implements models.Network.
func (m *Model) Lookup(_ context.Context, host string) ([]netip.Addr, error) {
	if host == "nowhere.lan" {
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	if m.Web.knows(host) {
		return []netip.Addr{netip.MustParseAddr(webAddress)}, nil
	}
	if m.Tools != nil && host == ToolsHost {
		return []netip.Addr{netip.MustParseAddr(m.Tools.address())}, nil
	}
	address := m.Address
	if m.Hosts != nil {
		if address = m.Hosts[host]; address == "" {
			return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
		}
	}
	if address == "" {
		address = "192.168.1.20"
	}
	return []netip.Addr{netip.MustParseAddr(address)}, nil
}

// Gateway implements models.Network.
func (m *Model) Gateway() netip.Addr { return netip.MustParseAddr("172.17.0.1") }

// Roots implements models.Network.
func (m *Model) Roots() *x509.CertPool {
	if m.Web == nil {
		return nil
	}
	return m.Web.roots
}

// Dial connects to the server.
func (m *Model) Dial(ctx context.Context, address string) (net.Conn, error) {
	m.mu.Lock()
	m.dialed = append(m.dialed, address)
	ln := m.ln
	m.mu.Unlock()
	if m.Web != nil && address == webAddress+":443" {
		return m.Web.ln.dial(ctx)
	}
	if m.Tools != nil && strings.HasPrefix(address, m.Tools.address()+":") {
		return m.Tools.dial(ctx)
	}
	if m.Down || ln == nil || m.Listens != "" && m.Listens != address {
		return nil, errors.New("connection refused")
	}
	return ln.dial(ctx)
}

// Serve answers until the test ends.
func (m *Model) Serve(t testing.TB) { t.Cleanup(m.Start()) }

// Start answers until stop is called.
func (m *Model) Start() (stop func()) {
	m.ln = &pipes{conns: make(chan net.Conn), done: make(chan struct{})}
	srv := &http.Server{Handler: http.HandlerFunc(m.answer), ReadHeaderTimeout: time.Hour}
	ended := make(chan struct{})
	go func() { defer close(ended); _ = srv.Serve(m.ln) }()
	return func() { _ = srv.Close(); <-ended }
}

func (m *Model) answer(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	m.mu.Lock()
	m.calls = append(m.calls, ModelCall{r.Method, r.URL.Path, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), string(body)})
	m.mu.Unlock()
	names := m.Names
	if len(names) == 0 {
		names = offered[m.Kind]
	}
	if len(names) == 0 {
		names = []string{"test-model"}
	}
	fail := func(status int, text string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": text}})
	}
	switch {
	case m.Hangs:
		<-r.Context().Done()
	case m.Redirect != "":
		http.Redirect(w, r, m.Redirect, http.StatusTemporaryRedirect)
	case m.Status != 0:
		fail(m.Status, "a problem with the key "+m.Key)
	case m.Key != "" && r.Header.Get("Authorization") != "Bearer "+m.Key:
		fail(http.StatusUnauthorized, "bad key")
	case r.URL.Path == "/v1/models":
		data := []map[string]any{}
		for _, n := range names {
			one := map[string]any{"id": n, "object": "model"}
			if m.Kind == "vllm" {
				one["owned_by"], one["max_model_len"] = "vllm", 32768
			}
			data = append(data, one)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": data})
	case r.URL.Path == "/v1/chat/completions":
		m.chat(w, r, body, fail)
	case m.native(w, r, body):
	default:
		fail(http.StatusNotFound, "no such page")
	}
}

func (m *Model) chat(w http.ResponseWriter, r *http.Request, body []byte, fail func(int, string)) {
	var ask struct {
		Messages []ModelMessage
		Tools    []json.RawMessage
		Stream   bool
	}
	if err := json.Unmarshal(body, &ask); err != nil || len(ask.Messages) == 0 {
		fail(http.StatusBadRequest, "not a request")
		return
	}
	if m.Script != nil && (!m.RefusesTools || len(ask.Tools) == 0) {
		in, read := ModelAsk{Messages: ask.Messages}, 0
		for _, one := range ask.Messages {
			read += len(strings.Fields(one.Content))
		}
		for _, raw := range ask.Tools {
			var t struct{ Function struct{ Name string } }
			_ = json.Unmarshal(raw, &t)
			in.Tools = append(in.Tools, t.Function.Name)
		}
		m.say(w, r, m.Script(in), read)
		return
	}
	words := 0
	for _, one := range ask.Messages {
		words += len(strings.Fields(one.Content))
	}
	if m.Context > 0 {
		words = min(words, m.Context) // As Ollama does, without a word about it.
	}
	last := ask.Messages[len(ask.Messages)-1]
	delta, why := map[string]any{"role": "assistant", "content": "ready"}, "stop"
	switch {
	case len(ask.Tools) > 0 && m.RefusesTools:
		fail(http.StatusBadRequest, "this model does not support tools")
		return
	case last.Role == "tool" && !m.Ignores:
		delta["content"] = "It returned " + last.Content + "."
	case len(ask.Tools) > 0 && last.Role != "tool" && !m.NoTools:
		arguments := `{"name":"antenna"}`
		if m.BadArguments {
			arguments = `{"name":`
		}
		delete(delta, "content")
		delta["tool_calls"] = []map[string]any{{"index": 0, "id": "call_1", "type": "function", "function": map[string]any{"name": "read_number", "arguments": arguments}}}
		why = "tool_calls"
	}
	usage := map[string]any{"prompt_tokens": words, "completion_tokens": 2, "total_tokens": words + 2}
	if m.HidesUsage {
		usage = nil
	}
	if !ask.Stream {
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"index": 0, "message": delta, "finish_reason": why}}, "usage": usage})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(v any) {
		raw, _ := json.Marshal(v)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
	}
	send(map[string]any{"choices": []map[string]any{{"index": 0, "delta": delta}}})
	send(map[string]any{"choices": []map[string]any{{"index": 0, "delta": map[string]any{}, "finish_reason": why}}})
	send(map[string]any{"choices": []any{}, "usage": usage})
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
}

// say streams the answer of a script, in two pieces.
func (m *Model) say(w http.ResponseWriter, r *http.Request, say ModelSay, read int) {
	w.Header().Set("Content-Type", "text/event-stream")
	send := func(delta map[string]any, finish any) {
		raw, _ := json.Marshal(map[string]any{"choices": []map[string]any{{"index": 0, "delta": delta, "finish_reason": finish}}})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
		_ = http.NewResponseController(w).Flush()
	}
	if say.Breaks != "" {
		raw, _ := json.Marshal(map[string]any{"error": map[string]any{"message": say.Breaks}})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
		return
	}
	half := len(say.Text) / 2
	send(map[string]any{"role": "assistant", "content": say.Text[:half], "reasoning": say.Thought}, nil)
	if say.Wait > 0 {
		select {
		case <-time.After(say.Wait):
		case <-r.Context().Done():
			return
		}
	}
	calls := []map[string]any{}
	for i, u := range say.Uses {
		calls = append(calls, map[string]any{"index": i, "id": fmt.Sprintf("call_%d", i), "type": "function", "function": map[string]any{"name": u.Tool, "arguments": u.Arguments}})
	}
	finish := "stop"
	if say.Cut {
		finish = "length"
	}
	send(map[string]any{"content": say.Text[half:], "tool_calls": calls}, finish)
	if !m.HidesUsage {
		wrote := len(strings.Fields(say.Text)) + len(calls)
		raw, _ := json.Marshal(map[string]any{"choices": []any{}, "usage": map[string]any{"prompt_tokens": read, "completion_tokens": wrote}})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
	}
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
}
