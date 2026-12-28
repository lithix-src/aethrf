package testkit

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type ollamaAsk struct {
	Messages []ModelMessage
	Tools    []struct{ Function struct{ Name string } }
	Think    *bool
	Options  struct {
		Context int `json:"num_ctx"`
	}
}

// askedFor is how much context the last question to Ollama's own API wanted, or zero.
func (m *Model) askedFor() int {
	n := 0
	for _, c := range m.Calls() {
		var ask ollamaAsk
		if c.Path == "/api/chat" && json.Unmarshal([]byte(c.Body), &ask) == nil {
			n = ask.Options.Context
		}
	}
	return n
}

// chatOllama answers like Ollama's own API: one piece of JSON on each line, tool arguments as
// objects, and a text that is too long cut without a word about it.
func (m *Model) chatOllama(w http.ResponseWriter, r *http.Request, body []byte) {
	var ask ollamaAsk
	if err := json.Unmarshal(body, &ask); err != nil || len(ask.Messages) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"not a request"}`))
		return
	}
	in, read := ModelAsk{Messages: ask.Messages, Direct: ask.Think != nil && !*ask.Think}, 0
	for _, one := range ask.Messages {
		read += len(strings.Fields(one.Content))
	}
	for _, t := range ask.Tools {
		in.Tools = append(in.Tools, t.Function.Name)
	}
	size := ask.Options.Context
	if size == 0 {
		size = 4096
	}
	last := ask.Messages[len(ask.Messages)-1]
	say := ModelSay{Text: "ready"}
	switch {
	case m.Script != nil:
		say = m.Script(in)
	case last.Role == "tool":
		say.Text = "It returned " + last.Content + "."
	case len(ask.Tools) > 0 && !m.NoTools:
		say = ModelSay{Uses: []ModelUse{{"read_number", `{"name":"antenna"}`}}}
	}
	send := func(v any) {
		raw, _ := json.Marshal(v)
		_, _ = w.Write(append(raw, '\n'))
		_ = http.NewResponseController(w).Flush()
	}
	calls := []map[string]any{}
	for _, u := range say.Uses {
		calls = append(calls, map[string]any{"function": map[string]any{"name": u.Tool, "arguments": json.RawMessage(u.Arguments)}})
	}
	if say.Breaks != "" {
		send(map[string]any{"error": say.Breaks})
		return
	}
	half := len(say.Text) / 2
	send(map[string]any{"message": map[string]any{"role": "assistant", "content": say.Text[:half], "thinking": say.Thought}, "done": false})
	if say.Wait > 0 {
		select {
		case <-time.After(say.Wait):
		case <-r.Context().Done():
			return
		}
	}
	send(map[string]any{"message": map[string]any{"role": "assistant", "content": say.Text[half:], "tool_calls": calls}, "done": false})
	why := "stop"
	if say.Cut {
		why = "length"
	}
	send(map[string]any{
		"message": map[string]any{"role": "assistant", "content": ""}, "done": true, "done_reason": why,
		"prompt_eval_count": min(read, size), "eval_count": len(strings.Fields(say.Text)) + len(calls),
	})
}
