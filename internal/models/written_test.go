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

// Newer Qwen models write a call with tags, sometimes as the end of what they think.
func TestACallAtTheEndOfTheThoughts(t *testing.T) {
	tools := []Tool{{Name: "read_number"}}
	const call = "<tool_call>\n<function=read_number>\n<parameter=name>\nantenna\n</parameter>\n<parameter=limit>\n5\n</parameter>\n</function>\n</tool_call>"
	const arguments = `{"limit":5,"name":"antenna"}`
	for name, r := range map[string]Reply{
		"in the text":   {Text: call},
		"after a while": {Thought: "I need the number.\n" + call + "\n"},
		"the last one":  {Thought: "First <tool_call>{}</tool_call>, then " + call},
	} {
		if got := written(r, tools); len(got.Calls) != 1 || got.Calls[0].Function.Arguments != arguments {
			t.Errorf("%s: %+v", name, got)
		}
	}
	for name, r := range map[string]Reply{
		"it only thought of it": {Thought: call + "\nNo, I know enough."},
		"it answered":           {Thought: call, Text: "The number is 7."},
		"another tool":          {Thought: "<tool_call><function=delete_all></function></tool_call>"},
	} {
		if got := written(r, tools); len(got.Calls) != 0 || got.Text != r.Text {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
