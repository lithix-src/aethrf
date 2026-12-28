package models

import (
	"encoding/json"
	"strings"
	"testing"
)

// Ollama refuses arguments that are not an object, and names the tool beside its result.
func TestForOllama(t *testing.T) {
	call := func(id, name, arguments string) Call {
		c := Call{ID: id}
		c.Function.Name, c.Function.Arguments = name, arguments
		return c
	}
	raw, err := json.Marshal(forOllama([]Message{
		{Role: "user", Content: "q"},
		{Role: "assistant", Calls: []Call{call("a", "look", `{"n":1}`), call("b", "bad", `{"n":`), call("c", "none", "null")}},
		{Role: "tool", CallID: "a", Content: "x"},
	}))
	for _, part := range []string{`"name":"look","arguments":{"n":1}`, `"name":"bad","arguments":{}`, `"name":"none","arguments":{}`, `"tool_name":"look","tool_call_id":"a"`} {
		if err != nil || !strings.Contains(string(raw), part) {
			t.Errorf("%s is missing in %s, %v", part, raw, err)
		}
	}
}

func TestReadOllama(t *testing.T) {
	good := `{"message":{"content":"","thinking":"hm"},"done":false}
{"message":{"content":"Hel"},"done":false}
{"message":{"content":"lo","tool_calls":[{"function":{"name":"look","arguments":{"n":1}}}]},"done":false}
{"message":{"content":""},"done":true,"done_reason":"length","prompt_eval_count":7,"eval_count":3}
`
	got, err := readOllama(strings.NewReader(good), nil)
	if err != nil || got.Text != "Hello" || !got.Cut || got.Read != 7 || got.Wrote != 3 || len(got.Calls) != 1 || got.Calls[0].ID == "" || got.Calls[0].Function.Arguments != `{"n":1}` {
		t.Errorf("%+v, %v", got, err)
	}
	for _, bad := range []string{"", "not JSON\n", `{"error":"no memory"}`, `{"message":{"content":"Hel"},"done":false}`} {
		if _, err := readOllama(strings.NewReader(bad), nil); err == nil {
			t.Errorf("%q was taken for an answer", bad)
		}
	}
}
