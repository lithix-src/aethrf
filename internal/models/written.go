package models

import (
	"encoding/json"
	"slices"
	"strings"
)

// written finds a tool call that a model wrote as its text. Some models that Ollama lists
// as able to use tools do that, and the server then takes it for an answer. Only a text that
// is nothing but one call of an offered tool counts.
func written(out Reply, offered []Tool) Reply {
	if len(out.Calls) > 0 || len(offered) == 0 {
		return out
	}
	text := strings.TrimSpace(out.Text)
	for _, around := range [][2]string{{"```json", "```"}, {"```", "```"}, {"<tool_call>", "</tool_call>"}} {
		if inside, ok := strings.CutPrefix(text, around[0]); ok {
			text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(inside), around[1]))
			break
		}
	}
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if json.Unmarshal([]byte(text), &call) != nil || len(call.Arguments) == 0 || call.Arguments[0] != '{' ||
		!slices.ContainsFunc(offered, func(t Tool) bool { return t.Name == call.Name }) {
		return out
	}
	one := Call{ID: "written", Type: "function"}
	one.Function.Name, one.Function.Arguments = call.Name, string(call.Arguments)
	out.Text, out.Calls = "", []Call{one}
	return out
}
