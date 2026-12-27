package testkit

import (
	"context"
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

// Model is a scripted server with the API that vLLM, Ollama and LM Studio share. It is
// reached through a network of its own in memory. The zero value works well.
type Model struct {
	// Names is what it offers. Empty means test-model.
	Names []string
	// Kind makes it answer like ollama, lm_studio or vllm also outside of the shared API.
	Kind string
	// Address is where its host name leads. Empty means an address of a private network.
	Address string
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
	address := m.Address
	if address == "" {
		address = "192.168.1.20"
	}
	return []netip.Addr{netip.MustParseAddr(address)}, nil
}

// Dial connects to the server.
func (m *Model) Dial(ctx context.Context, address string) (net.Conn, error) {
	m.mu.Lock()
	m.dialed = append(m.dialed, address)
	ln := m.ln
	m.mu.Unlock()
	if m.Down || ln == nil {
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

type wireMessage struct {
	Role, Content string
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
		m.chat(w, body, fail)
	case m.native(w, r, body):
	default:
		fail(http.StatusNotFound, "no such page")
	}
}

func (m *Model) chat(w http.ResponseWriter, body []byte, fail func(int, string)) {
	var ask struct {
		Messages []wireMessage
		Tools    []json.RawMessage
		Stream   bool
	}
	if err := json.Unmarshal(body, &ask); err != nil || len(ask.Messages) == 0 {
		fail(http.StatusBadRequest, "not a request")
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

// pipes is a listener in memory. Real connections would stop the clock of a test.
type pipes struct {
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (p *pipes) dial(ctx context.Context) (net.Conn, error) {
	here, there := net.Pipe()
	select {
	case p.conns <- there:
		return here, nil
	case <-p.done:
		return nil, net.ErrClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *pipes) Accept() (net.Conn, error) {
	select {
	case c := <-p.conns:
		return c, nil
	case <-p.done:
		return nil, net.ErrClosed
	}
}

func (p *pipes) Close() error   { p.once.Do(func() { close(p.done) }); return nil }
func (p *pipes) Addr() net.Addr { return &net.UnixAddr{Name: "memory"} }
