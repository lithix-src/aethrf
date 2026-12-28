package models

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// written finds a tool call that a model wrote as its text. Some models that Ollama lists
// as able to use tools do that, and the server then takes it for an answer. Others write it as
// the end of what they think, and then say nothing. Only a text that is nothing but one call of
// an offered tool counts, or one that ends the thoughts of a model that said nothing.
func written(out Reply, offered []Tool) Reply {
	if len(out.Calls) > 0 || len(offered) == 0 {
		return out
	}
	text := strings.TrimSpace(out.Text)
	if text == "" {
		if text = strings.TrimSpace(out.Thought); !strings.HasSuffix(text, "</tool_call>") {
			return out
		}
		text = text[max(0, strings.LastIndex(text, "<tool_call>")):]
	}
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
	if json.Unmarshal([]byte(text), &call) != nil {
		call.Name, call.Arguments = tagged(text)
	}
	if len(call.Arguments) == 0 || call.Arguments[0] != '{' || !slices.ContainsFunc(offered, func(t Tool) bool { return t.Name == call.Name }) {
		return out
	}
	one := Call{ID: "written", Type: "function"}
	one.Function.Name, one.Function.Arguments = call.Name, string(call.Arguments)
	out.Text, out.Calls = "", []Call{one}
	return out
}

var (
	taggedCall = regexp.MustCompile(`(?s)^<function=([\w-]+)>(.*)</function>$`)
	taggedPart = regexp.MustCompile(`(?s)<parameter=(\w+)>\s*(.*?)\s*</parameter>`)
)

// tagged reads the form with tags that the newer Qwen models were trained on.
func tagged(text string) (name string, arguments json.RawMessage) {
	m := taggedCall.FindStringSubmatch(text)
	if m == nil {
		return "", nil
	}
	all := map[string]any{}
	for _, p := range taggedPart.FindAllStringSubmatch(m[2], -1) {
		// A number, a list or true is written as such, and a text without quotes.
		if raw := json.RawMessage(p[2]); json.Valid(raw) {
			all[p[1]] = raw
		} else {
			all[p[1]] = p[2]
		}
	}
	arguments, _ = json.Marshal(all)
	return m[1], arguments
}
