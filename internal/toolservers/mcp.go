package toolservers

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lithix-src/aetherrf/internal/models"
)

// connect opens a session of one server. It offers the server nothing: no files, no model and
// nobody who answers its questions.
func (s Server) connect(ctx context.Context, way *models.Reach) (*sdk.ClientSession, error) {
	client := sdk.NewClient(&sdk.Implementation{Name: "aetherrf", Version: "1"}, &sdk.ClientOptions{
		Capabilities: &sdk.ClientCapabilities{}, MultiRoundTrip: &sdk.MultiRoundTripOptions{Disabled: true},
	})
	var by sdk.Transport = &sdk.StreamableClientTransport{Endpoint: s.URL, HTTPClient: way.HTTP, MaxRetries: -1, DisableStandaloneSSE: true}
	if s.Kind == MCPSSE {
		by = &sdk.SSEClientTransport{Endpoint: s.URL, HTTPClient: way.HTTP}
	}
	return client.Connect(ctx, by, nil)
}

// offered asks for the tools. leftOut counts those that cannot be used.
func offered(ctx context.Context, session *sdk.ClientSession) (out []Tool, leftOut int, err error) {
	for t, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, 0, err
		}
		one := Tool{Name: t.Name, Title: t.Title, Description: t.Description, Use: Off}
		if t.Annotations != nil {
			one.OnlyReads = t.Annotations.ReadOnlyHint
			if one.Title == "" {
				one.Title = t.Annotations.Title
			}
		}
		one, ok := usable(one, t.InputSchema)
		if ok = ok && len(out) < mostTools && !slices.ContainsFunc(out, func(x Tool) bool { return x.Name == one.Name }); !ok {
			if leftOut++; leftOut >= 10*mostTools { // It never ends.
				return out, leftOut, nil
			}
			continue
		}
		out = append(out, one)
	}
	return out, leftOut, nil
}

func (s Server) callMCP(ctx context.Context, way *models.Reach, tool Tool, arguments json.RawMessage) Outcome {
	session, err := s.connect(ctx, way)
	if err != nil {
		return notSent(way.Failure(ctx, err, "it does not answer like an MCP server"))
	}
	defer func() { go func() { _ = session.Close() }() }() // It can take seconds, and nobody waits for it.
	now, _, err := offered(ctx, session)
	if err != nil {
		return notSent(way.Failure(ctx, err, "it does not list its tools"))
	}
	i := slices.IndexFunc(now, func(t Tool) bool { return t.Name == tool.Name })
	if i < 0 || now[i].print() != tool.print() {
		return Outcome{State: Failed, Changed: now, Detail: "The tool is not the one that the owner turned on any more, so nothing was sent. An owner has to look at it again."}
	}
	got, err := session.CallTool(ctx, &sdk.CallToolParams{Name: tool.Name, Arguments: arguments})
	if err != nil {
		if told := (*jsonrpc.Error)(nil); errors.As(err, &told) {
			return Outcome{State: Failed, Detail: "The server says that it cannot do this.", Text: way.Hide(told.Message)}
		}
		return maybeSent(way.Failure(ctx, err, "its answer cannot be understood"))
	}
	text := way.Hide(read(got))
	if got.IsError {
		return Outcome{State: Failed, Detail: "The tool says that it did not work.", Text: text}
	}
	if text == "" {
		text = "(It answered without any text.)"
	}
	return Outcome{State: Done, Text: text}
}

// read collects what a model can read.
func read(r *sdk.CallToolResult) string {
	var out []string
	for _, c := range r.Content {
		switch c := c.(type) {
		case *sdk.TextContent:
			out = append(out, c.Text)
		case *sdk.EmbeddedResource:
			if c.Resource != nil && c.Resource.Text != "" {
				out = append(out, c.Resource.Text)
			}
		case *sdk.ResourceLink:
			out = append(out, c.Name+": "+c.URI)
		case *sdk.ImageContent:
			out = append(out, "(A picture, which is left out.)")
		case *sdk.AudioContent:
			out = append(out, "(Sound, which is left out.)")
		}
	}
	if len(out) == 0 && r.StructuredContent != nil {
		if raw, err := json.Marshal(r.StructuredContent); err == nil {
			out = append(out, string(raw))
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
