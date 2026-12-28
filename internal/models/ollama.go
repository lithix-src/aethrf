package models

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// usualContext is what the station asks Ollama for. By itself Ollama gives most models only
// 4,096 tokens, and the API that it shares with others cannot ask for more. So the station
// uses Ollama's own for questions.
const usualContext = 16384

// wanted is how many tokens to ask for: what the owner set, or else enough and never less than
// Ollama gives anyway, so that a model in memory is not loaded again. It is never more than the
// model supports.
func (o Offered) wanted(set int) int64 {
	n := int64(set)
	if n == 0 {
		n = max(usualContext, o.Context)
	}
	if o.ContextMax > 0 {
		n = min(n, o.ContextMax)
	}
	return n
}

// ollama returns where Ollama's own API is, and how much context to ask for. It asks once,
// and returns false if this is another server.
func (c *Client) ollama(ctx context.Context) (root string, tokens int64, ok bool) {
	c.once.Do(func() {
		at, ends := strings.CutSuffix(c.conn.URL, "/v1")
		if !ends {
			return
		}
		ctx, cancel := context.WithTimeout(ctx, reachTime)
		defer cancel()
		one := Offered{Name: c.conn.Model}
		if !c.showOllama(ctx, at, &one) {
			return
		}
		var running struct {
			Models []ollamaModel `json:"models"`
		}
		if c.ask(ctx, http.MethodGet, at+"/api/ps", nil, &running) == nil {
			for _, m := range running.Models {
				if sameName(m.Name, one.Name) && m.Context > 0 {
					one.Context = m.Context
				}
			}
		}
		c.root = at
		if !one.Elsewhere {
			c.tokens = one.wanted(c.conn.Context)
		}
	})
	return c.root, c.tokens, c.root != ""
}

type ollamaCall struct {
	ID       string `json:"id,omitempty"`
	Function struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	} `json:"function"`
}

type ollamaMessage struct {
	Role     string       `json:"role"`
	Content  string       `json:"content"`
	Thought  string       `json:"thinking,omitempty"`
	Calls    []ollamaCall `json:"tool_calls,omitempty"`
	ToolName string       `json:"tool_name,omitempty"`
	CallID   string       `json:"tool_call_id,omitempty"`
}

// forOllama writes a conversation as Ollama wants it: with arguments as objects, and with the
// name of the tool beside its result.
func forOllama(all []Message) []ollamaMessage {
	out := make([]ollamaMessage, 0, len(all))
	names := map[string]string{}
	for _, m := range all {
		one := ollamaMessage{Role: m.Role, Content: m.Content, Thought: m.Thought, CallID: m.CallID, ToolName: names[m.CallID]}
		for _, c := range m.Calls {
			names[c.ID] = c.Function.Name
			call := ollamaCall{ID: c.ID}
			call.Function.Name, call.Function.Arguments = c.Function.Name, json.RawMessage(`{}`)
			var object map[string]any
			if json.Unmarshal([]byte(c.Function.Arguments), &object) == nil && object != nil {
				call.Function.Arguments = json.RawMessage(c.Function.Arguments)
			}
			one.Calls = append(one.Calls, call)
		}
		out = append(out, one)
	}
	return out
}

func (c *Client) chatOllama(ctx context.Context, root string, tokens int64, r Request, tools []function, more func(string)) (Reply, error) {
	options := map[string]any{}
	if tokens > 0 {
		options["num_ctx"] = tokens
	}
	if r.MaxTokens > 0 {
		options["num_predict"] = r.MaxTokens
	}
	var think *bool
	if r.Direct {
		think = new(bool)
	}
	body, err := json.Marshal(struct {
		Model    string          `json:"model"`
		Messages []ollamaMessage `json:"messages"`
		Tools    []function      `json:"tools,omitempty"`
		Stream   bool            `json:"stream"`
		Think    *bool           `json:"think,omitempty"`
		Options  map[string]any  `json:"options"`
	}{c.conn.Model, forOllama(r.Messages), tools, true, think, options})
	if err != nil {
		return Reply{}, err
	}
	resp, err := c.sendTo(ctx, http.MethodPost, root+"/api/chat", body)
	if err != nil {
		return Reply{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := readOllama(io.LimitReader(resp.Body, mostAnswer), more)
	return out, c.unreadable(ctx, err)
}

// readOllama puts an answer together, which comes as one piece of JSON on each line.
func readOllama(from io.Reader, more func(string)) (Reply, error) {
	var out Reply
	var text, thought strings.Builder
	lines := bufio.NewScanner(from)
	lines.Buffer(make([]byte, 0, 64<<10), longestLine)
	done := false
	for !done && lines.Scan() {
		line := lines.Bytes()
		if len(line) == 0 {
			continue
		}
		var m struct {
			Message ollamaMessage   `json:"message"`
			Done    bool            `json:"done"`
			Reason  string          `json:"done_reason"`
			Read    int             `json:"prompt_eval_count"`
			Wrote   int             `json:"eval_count"`
			Error   json.RawMessage `json:"error"`
		}
		if json.Unmarshal(line, &m) != nil {
			return out, errors.New("a part of the answer is not JSON")
		}
		if len(m.Error) > 0 && string(m.Error) != "null" {
			return out, &told{problemIn(line)}
		}
		thought.WriteString(m.Message.Thought)
		if text.WriteString(m.Message.Content); m.Message.Content != "" && more != nil {
			more(m.Message.Content)
		}
		for _, c := range m.Message.Calls {
			if len(out.Calls) == mostCalls {
				return out, errors.New("too many calls in one answer")
			}
			call := Call{ID: cmp.Or(c.ID, fmt.Sprintf("call_%d", len(out.Calls)+1)), Type: "function"}
			call.Function.Name, call.Function.Arguments = c.Function.Name, string(c.Function.Arguments)
			out.Calls = append(out.Calls, call)
		}
		if done = m.Done; done {
			out.Read, out.Wrote, out.Cut = max(m.Read, 0), max(m.Wrote, 0), m.Reason == "length"
		}
	}
	out.Text, out.Thought = text.String(), thought.String()
	if err := lines.Err(); err != nil {
		return out, err
	}
	if !done {
		return out, io.ErrUnexpectedEOF
	}
	return out, nil
}
