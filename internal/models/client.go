package models

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/config"
)

const (
	mostAnswer  = 8 << 20 // Bytes of one answer.
	mostProblem = 300     // Characters of a server's own explanation.
)

// Message is one part of a conversation.
type Message struct {
	Role    string `json:"role"` // system, user, assistant or tool.
	Content string `json:"content"`
	// Calls are what an assistant wants to know, and CallID says which one a tool answers.
	Calls  []Call `json:"tool_calls,omitempty"`
	CallID string `json:"tool_call_id,omitempty"`
	// Thought is what an assistant thought before its calls. Ollama wants it back with them.
	Thought string `json:"-"`
}

// Call is a tool that the model wants to use. Its arguments can be malformed.
type Call struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// Tool is what a model may use.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// Request asks for one answer.
type Request struct {
	Messages  []Message
	Tools     []Tool
	MaxTokens int
	// Direct asks a model that thinks to answer without. Only Ollama can be asked for it.
	Direct bool
}

// Reply is one answer.
type Reply struct {
	Text  string
	Calls []Call
	// Thought is what the server says that the model thought. It is no part of the answer.
	Thought string
	// Cut is true if the answer ended at its limit.
	Cut bool
	// Read is how many tokens the model says it read, or zero if it does not say.
	Read int
	// Wrote is how many it says it wrote, its thoughts included.
	Wrote int
}

// Failure is a connection that did not work. Reason is one of the contract, and Detail is
// written by the station, except for a short text of the server in quotes.
type Failure struct {
	Reason, Detail string
	Status         int    // Of the HTTP answer, if there was one.
	Wait           string // What it says about when to ask again.
}

func (f *Failure) Error() string { return f.Reason + ": " + f.Detail }

// Client talks to one configured model.
type Client struct {
	conn config.Connection
	http *http.Client
	// Of Ollama's own API, once it was asked.
	once   sync.Once
	root   string
	tokens int64
}

type function struct {
	Type     string `json:"type"`
	Function Tool   `json:"function"`
}

// NewClient connects to nothing yet.
func NewClient(c config.Connection, n Network) *Client {
	return &Client{conn: c, http: &http.Client{
		Transport: transport(c, n, strings.HasPrefix(c.URL, "https:")),
		// Following one would lead to an address that nobody configured.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// listed is a model in the shared API. Only vLLM says more than its name there.
type listed struct {
	ID        string `json:"id"`
	OwnedBy   string `json:"owned_by"`
	MaxLength int64  `json:"max_model_len"`
}

// list asks for the models that the server offers.
func (c *Client) list(ctx context.Context) ([]listed, error) {
	var out struct {
		Data *[]listed `json:"data"`
	}
	if err := c.ask(ctx, http.MethodGet, c.conn.URL+"/models", nil, &out); err != nil {
		return nil, err
	}
	if out.Data == nil {
		return nil, c.failure(ctx, nil, "it does not answer like a model server")
	}
	// A name that cannot be chosen is of no use.
	return slices.DeleteFunc(*out.Data, func(m listed) bool { return m.ID == "" || utf8.RuneCountInString(m.ID) > mostChosen }), nil
}

// Chat asks for one answer. Each piece of text goes to more, if that is not nil, as it comes in.
func (c *Client) Chat(ctx context.Context, r Request, more func(text string)) (Reply, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conn.Timeout)
	defer cancel()
	var tools []function
	for _, t := range r.Tools {
		tools = append(tools, function{"function", t})
	}
	if root, tokens, ok := c.ollama(ctx); ok {
		out, err := c.chatOllama(ctx, root, tokens, r, tools, more)
		return written(out, r.Tools), err
	}
	body, err := json.Marshal(struct {
		Model     string         `json:"model"`
		Messages  []Message      `json:"messages"`
		Tools     []function     `json:"tools,omitempty"`
		MaxTokens int            `json:"max_tokens,omitempty"`
		Stream    bool           `json:"stream"`
		Options   map[string]any `json:"stream_options"`
	}{c.conn.Model, r.Messages, tools, r.MaxTokens, true, map[string]any{"include_usage": true}})
	if err != nil {
		return Reply{}, err
	}
	resp, err := c.sendTo(ctx, http.MethodPost, c.conn.URL+"/chat/completions", body)
	if err != nil {
		return Reply{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := read(io.LimitReader(resp.Body, mostAnswer), more)
	return written(out, r.Tools), c.unreadable(ctx, err)
}

// unreadable names what is wrong with an answer, if anything is.
func (c *Client) unreadable(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if told := (*told)(nil); errors.As(err, &told) {
		return &Failure{Reason: "server_error", Detail: c.quote("The server reports a problem", told.text)}
	}
	return c.failure(ctx, err, "its answer cannot be understood")
}

// sendTo returns only an answer that is a success. The address is always one of the
// configured server.
func (c *Client) sendTo(ctx context.Context, method, address string, body []byte) (*http.Response, error) {
	if c.conn.KeyEnv != "" && c.conn.Key == "" {
		return nil, &Failure{Reason: "key_missing", Detail: "The variable " + c.conn.KeyEnv + " is not set for the station."}
	}
	r, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return nil, &Failure{Reason: "not_an_api", Detail: "The address cannot be used."}
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", "aetherrf")
	if c.conn.Key != "" {
		r.Header.Set("Authorization", "Bearer "+string(c.conn.Key))
	}
	resp, err := c.http.Do(r)
	if err != nil {
		return nil, c.failure(ctx, err, "the connection broke")
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	defer func() { _ = resp.Body.Close() }()
	f := &Failure{Reason: "server_error", Status: resp.StatusCode}
	switch s := resp.StatusCode; {
	case s == http.StatusUnauthorized || s == http.StatusForbidden:
		f.Reason, f.Detail = "key_refused", "The server does not accept the key."
		if c.conn.Key == "" {
			f.Detail = "The server asks for a key, and none is configured."
		}
	case s < 400:
		f.Reason, f.Detail = "not_an_api", "It leads to another address. The station does not follow it."
	case s == http.StatusNotFound || s == http.StatusMethodNotAllowed:
		f.Reason, f.Detail = "not_an_api", "Something answers there, but it has no page “"+r.URL.Path+"”."
	default:
		text, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<10))
		f.Detail = c.quote(fmt.Sprintf("The server answers with status %d", s), problemIn(text))
	}
	return nil, f
}

// quote adds a server's own words, without the key, which some servers repeat.
func (c *Client) quote(what, text string) string {
	if key := string(c.conn.Key); key != "" {
		text = strings.ReplaceAll(text, key, "…")
	}
	if text = shorten(text, mostProblem); text == "" {
		return what + "."
	}
	return what + ": “" + text + "”"
}

func shorten(s string, most int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > most {
		return string(r[:most]) + "…"
	}
	return string(r)
}

// problemIn finds the explanation in an error, which servers put in different places.
func problemIn(body []byte) string {
	var out struct {
		Error   json.RawMessage `json:"error"`
		Message string          `json:"message"`
	}
	if json.Unmarshal(body, &out) != nil {
		return ""
	}
	var nested struct {
		Message string `json:"message"`
	}
	var text string
	if json.Unmarshal(out.Error, &nested) == nil && nested.Message != "" {
		return nested.Message
	}
	if json.Unmarshal(out.Error, &text) == nil && text != "" {
		return text
	}
	return out.Message
}

// failure names what went wrong on the way. Go's own text is left out, because it can hold
// the whole address.
func (c *Client) failure(ctx context.Context, err error, otherwise string) *Failure {
	var certificate *tls.CertificateVerificationError
	var record tls.RecordHeaderError
	switch {
	case errors.Is(err, errPublic):
		return &Failure{Reason: "public_address", Detail: "Its address is outside of this computer and private networks."}
	case errors.Is(err, errNotEncrypted):
		return &Failure{Reason: "not_encrypted", Detail: "Its address is on the internet, and http is not encrypted."}
	case errors.Is(err, errNoHost):
		return &Failure{Reason: "no_such_host", Detail: "The name in the address leads nowhere."}
	case errors.As(err, &certificate):
		return &Failure{Reason: "bad_certificate", Detail: "Its certificate is not valid for this address."}
	case errors.As(err, &record):
		return &Failure{Reason: "not_an_api", Detail: "It does not speak https."}
	case errors.Is(context.Cause(ctx), context.Canceled):
		return &Failure{Reason: "interrupted", Detail: "The station stopped waiting."}
	case ctx.Err() != nil || isTimeout(err):
		return &Failure{Reason: "no_answer", Detail: "No complete answer came in time."}
	}
	var dial *dialError
	if errors.As(err, &dial) {
		return &Failure{Reason: "refused", Detail: "Nothing accepts connections there."}
	}
	return &Failure{Reason: "not_an_api", Detail: "Something is there, but " + otherwise + "."}
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}
