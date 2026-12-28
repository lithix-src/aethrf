package mcp

import (
	"encoding/json"
	"testing"
)

// Ollama 0.40.26 answers 400 to a request if one of its tools has no properties.
func TestEveryToolForAModelHasProperties(t *testing.T) {
	tools := NewToolbox(nil, nil).Tools()
	if len(tools) == 0 {
		t.Fatal("no tools")
	}
	for _, one := range tools {
		var schema struct {
			Type       string
			Properties map[string]any
		}
		if err := json.Unmarshal(one.Parameters, &schema); err != nil || schema.Type != "object" || schema.Properties == nil {
			t.Errorf("%s: %v %s", one.Name, err, one.Parameters)
		}
	}
}
