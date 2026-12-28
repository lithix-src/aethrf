package models

import "testing"

func TestACallThatWasWrittenAsText(t *testing.T) {
	tools := []Tool{{Name: "read_number"}}
	const call = `{"name": "read_number", "arguments": {"name": "antenna"}}`
	for name, c := range map[string]struct {
		text string
		want bool
	}{
		"plain":          {call, true},
		"fenced":         {"```json\n" + call + "\n```", true},
		"tagged":         {"<tool_call>\n" + call + "\n</tool_call>", true},
		"in a sentence":  {"You could use " + call, false},
		"another tool":   {`{"name":"delete_all","arguments":{}}`, false},
		"no arguments":   {`{"name":"read_number"}`, false},
		"not an object":  {`{"name":"read_number","arguments":"antenna"}`, false},
		"an answer":      {"The number is 7.", false},
		"nothing at all": {"", false},
	} {
		got := written(Reply{Text: c.text}, tools)
		if (len(got.Calls) == 1) != c.want || c.want && (got.Text != "" || got.Calls[0].Function.Name != "read_number" || got.Calls[0].Function.Arguments != `{"name": "antenna"}`) || !c.want && got.Text != c.text {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if got := written(Reply{Text: call}, nil); len(got.Calls) != 0 {
		t.Errorf("no tool was offered: %+v", got)
	}
}
