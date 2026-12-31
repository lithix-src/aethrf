package mcp

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.yaml.in/yaml/v3"

	contract "github.com/lithix-src/aetherrf/api/mcp"
	"github.com/lithix-src/aetherrf/internal/authority"
)

// needs maps the contract's words to the actions that the API checks.
var needs = map[string]authority.Action{
	"observe": authority.Read, "submit": authority.SubmitJob, "cancel": authority.CancelJob,
	"audit": authority.Inspect, "manage": authority.ManageStation, "arrange": authority.ArrangePage,
	"locate": authority.ReadPlace,
}

// tool is one tool of the contract with the code that does its work.
type tool struct {
	def   *sdk.Tool
	scope string
	needs authority.Action
	input *jsonschema.Resolved
	run   func(*call) (object, error)
}

type definition struct {
	Name         string               `json:"name"`
	Title        string               `json:"title"`
	Description  string               `json:"description"`
	Needs        string               `json:"needs"`
	InputSchema  json.RawMessage      `json:"inputSchema"`
	OutputSchema json.RawMessage      `json:"outputSchema"`
	Annotations  *sdk.ToolAnnotations `json:"annotations"`
}

// catalog reads the contract and joins each tool with its code. An error is a mistake in
// this program, because the contract is part of it.
func catalog() ([]*tool, error) {
	var doc struct{ Read, Find, Lookup, Channels, Refresh, Library, Logs, Visuals, Outputs, Together, Dashboard, Place, Mesh, Operate, Manage []map[string]any }
	if err := yaml.Unmarshal(contract.Document(), &doc); err != nil {
		return nil, err
	}
	var out []*tool
	for _, fields := range slices.Concat(doc.Read, doc.Find, doc.Lookup, doc.Channels, doc.Refresh, doc.Library, doc.Logs, doc.Visuals, doc.Outputs, doc.Together, doc.Dashboard, doc.Place, doc.Mesh, doc.Operate, doc.Manage) {
		raw, err := json.Marshal(fields)
		if err != nil {
			return nil, err
		}
		var d definition
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, err
		}
		t, err := d.join()
		if err != nil {
			return nil, fmt.Errorf("tool %s: %w", d.Name, err)
		}
		out = append(out, t)
	}
	if len(out) != len(work) {
		return nil, fmt.Errorf("the contract has %d tools and the program %d", len(out), len(work))
	}
	return out, nil
}

func (d definition) join() (*tool, error) {
	action, known := needs[d.Needs]
	run := work[d.Name]
	if !known || run == nil {
		return nil, fmt.Errorf("needs %q, or has no code", d.Needs)
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(d.InputSchema, &schema); err != nil {
		return nil, err
	}
	input, err := schema.Resolve(nil)
	if err != nil {
		return nil, err
	}
	if d.Annotations == nil {
		closed := false
		d.Annotations = &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &closed}
	}
	return &tool{
		def: &sdk.Tool{
			Name: d.Name, Title: d.Title, Description: d.Description, Annotations: d.Annotations,
			InputSchema: d.InputSchema, OutputSchema: d.OutputSchema,
		},
		scope: d.Needs, needs: action, input: input, run: run,
	}, nil
}
