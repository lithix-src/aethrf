package scenario

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lithix-src/aetherrf/internal/config"
)

// withLogin adds a credential to each request, as MCP clients do from their settings.
type withLogin string

func (l withLogin) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(l))
	return http.DefaultTransport.RoundTrip(r)
}

// mcpStation runs a whole station with MCP and returns its address and a login.
func mcpStation(t *testing.T) (base, secret string) {
	t.Helper()
	addr := freeAddress(t)
	owner := bootWith(t, func(c *config.Config) { c.Network.Listen, c.MCP.Enabled = addr, true })
	base = "http://" + addr
	eventually(t, "the port answers", func() bool { return status(&http.Client{}, base+"/v1/health", "") == 200 })
	resp, err := owner.Post("http://localhost/v1/admin/clients", "application/json",
		strings.NewReader(`{"name":"agent","kind":"standalone","level":"operate"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var client struct{ Secret string }
	if err := json.NewDecoder(resp.Body).Decode(&client); err != nil {
		t.Fatal(err)
	}
	return base, client.Secret
}

// The protocol's own Go client can use a real station over the network.
func TestO_TheOfficialClientWorks(t *testing.T) {
	base, secret := mcpStation(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	session, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil).
		Connect(ctx, &sdk.StreamableClientTransport{Endpoint: base + "/mcp", HTTPClient: &http.Client{Transport: withLogin(secret)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 11 || tools.Tools[0].Name != "aetherrf_get_status" {
		t.Fatalf("tools %+v, %v", tools, err)
	}
	out, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "aetherrf_get_status", Arguments: map[string]any{}})
	if err != nil || out.IsError {
		t.Fatalf("status %+v, %v", out, err)
	}
	if _, err := session.CallTool(ctx, &sdk.CallToolParams{Name: "aetherrf_transmit"}); err == nil {
		t.Error("a tool that does not exist answered")
	}
}

// Clients from before 2026-07-28 say initialize first.
func TestO_OlderClientsWork(t *testing.T) {
	base, secret := mcpStation(t)
	post := func(version, body string) string {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, base+"/mcp", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if version != "" {
			req.Header.Set("MCP-Protocol-Version", version)
		}
		resp, err := (&http.Client{Transport: withLogin(secret)}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode/100 != 2 || resp.Header.Get("Mcp-Session-Id") != "" {
			t.Fatalf("%s: %d %s %v", body, resp.StatusCode, raw, err)
		}
		return string(raw)
	}
	for _, version := range []string{"2025-11-25", "2025-06-18", "2025-03-26"} {
		hello := post("", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"`+version+`","capabilities":{},"clientInfo":{"name":"old","version":"1"}}}`)
		if !strings.Contains(hello, `"protocolVersion":"`+version+`"`) || !strings.Contains(hello, "aetherrf_get_status") {
			t.Errorf("%s: %s", version, hello)
		}
		post(version, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
		got := post(version, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"aetherrf_get_status","arguments":{}}}`)
		if !strings.Contains(got, `"held_by"`) {
			t.Errorf("%s: %s", version, got)
		}
	}
}
