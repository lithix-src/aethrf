package models

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// told is a problem that the server reports in the middle of an answer.
type told struct{ text string }

func (t *told) Error() string { return "the server reports a problem" }

const (
	longestLine = 1 << 20
	mostCalls   = 32
)

type piece struct {
	Content string `json:"content"`
	// Servers have two names for what a model thought.
	Reasoning        string `json:"reasoning"`
	ReasoningContent string `json:"reasoning_content"`
	Calls            []struct {
		Index int `json:"index"`
		Call
	} `json:"tool_calls"`
}

type chunk struct {
	Choices []struct {
		Delta   piece  `json:"delta"`
		Message piece  `json:"message"` // Of a server that does not stream.
		Finish  string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		Read  int `json:"prompt_tokens"`
		Wrote int `json:"completion_tokens"`
	} `json:"usage"`
	Error json.RawMessage `json:"error"`
}

// read puts an answer together. Servers send it as events, and some as one piece of JSON.
func read(from io.Reader, more func(string)) (Reply, error) {
	var out Reply
	var text strings.Builder
	understood, ended := false, false
	take := func(data []byte) error {
		var c chunk
		if err := json.Unmarshal(data, &c); err != nil {
			return errors.New("a part of the answer is not JSON")
		}
		if len(c.Error) > 0 && string(c.Error) != "null" {
			return &told{problemIn(data)}
		}
		understood = true
		if c.Usage != nil && c.Usage.Read > 0 {
			out.Read, out.Wrote = c.Usage.Read, max(c.Usage.Wrote, 0)
		}
		if len(c.Choices) == 0 {
			return nil
		}
		one := c.Choices[0]
		for _, p := range []piece{one.Delta, one.Message} {
			out.Thought += p.Reasoning + p.ReasoningContent
			if p.Content != "" {
				text.WriteString(p.Content)
				if more != nil {
					more(p.Content)
				}
			}
			for at, call := range p.Calls {
				if call.Index == 0 && call.ID != "" && len(p.Calls) > 1 {
					call.Index = at // Some servers leave the numbers out.
				}
				if call.Index < 0 || call.Index >= mostCalls {
					return errors.New("too many calls in one answer")
				}
				for len(out.Calls) <= call.Index {
					out.Calls = append(out.Calls, Call{Type: "function"})
				}
				to := &out.Calls[call.Index]
				if call.ID != "" {
					to.ID = call.ID
				}
				to.Function.Name += call.Function.Name
				to.Function.Arguments += call.Function.Arguments
			}
		}
		if one.Finish != "" {
			ended, out.Cut = true, one.Finish == "length"
		}
		return nil
	}
	lines := bufio.NewScanner(from)
	lines.Buffer(make([]byte, 0, 64<<10), longestLine)
	var whole []byte
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		data, event := strings.CutPrefix(line, "data:")
		data = strings.TrimSpace(data)
		switch {
		case data == "[DONE]":
			out.Text = text.String()
			return out, nil
		case event:
			if err := take([]byte(data)); err != nil {
				return out, err
			}
		case strings.HasPrefix(line, "{") || len(whole) > 0:
			whole = append(append(whole, line...), '\n')
		}
	}
	err := lines.Err()
	if err == nil && len(whole) > 0 {
		err = take(whole)
	}
	out.Text = text.String()
	if err == nil && (!understood || !ended) {
		err = io.ErrUnexpectedEOF // A connection that broke must not look like an answer.
	}
	return out, err
}
