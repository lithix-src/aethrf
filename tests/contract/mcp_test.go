package contract

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func names(tools []testkit.Tool, needs ...string) []string {
	out := []string{}
	for _, t := range tools {
		if slices.Contains(needs, t.Needs) {
			out = append(out, t.Name)
		}
	}
	return out
}

// Every tool says what it does and what it needs, and reading tools say that they only read.
func TestMCPToolsAreWellDefined(t *testing.T) {
	var broken func(path string, v any)
	broken = func(path string, v any) {
		switch v := v.(type) {
		case nil:
			t.Errorf("%s has no value: a comma in an unquoted text?", path)
		case map[string]any:
			for k, x := range v {
				broken(path+"."+k, x)
			}
		case []any:
			for _, x := range v {
				broken(path+"[]", x)
			}
		}
	}
	for _, tool := range testkit.ContractTools(t) {
		broken(tool.Name+".in", tool.InputSchema)
		broken(tool.Name+".out", tool.OutputSchema)
		if !strings.HasPrefix(tool.Name, "aetherrf_") || len(tool.Description) < 40 {
			t.Errorf("%s: %q", tool.Name, tool.Description)
		}
		if tool.InputSchema["additionalProperties"] != false {
			t.Errorf("%s accepts unknown arguments", tool.Name)
		}
		reads := tool.Needs == "observe" || tool.Needs == "audit" || tool.Needs == "locate"
		if writes := tool.Annotations != nil && !tool.Annotations["readOnlyHint"]; reads == writes {
			t.Errorf("%s needs %s but has the hints %v", tool.Name, tool.Needs, tool.Annotations)
		}
	}
}

// The document names every tool with what it needs, and no other.
func TestMCPDocumentMatchesTheTools(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(testkit.Root(), "docs", "specs", "MCP.md"))
	if err != nil {
		t.Fatal(err)
	}
	row, name := regexp.MustCompile("(?m)^\\| (`aetherrf_[^|]+) \\| `(\\w+)` \\|"), regexp.MustCompile(`aetherrf_\w+`)
	documented := map[string]string{}
	for _, m := range row.FindAllStringSubmatch(string(raw), -1) {
		for _, n := range name.FindAllString(m[1], -1) {
			documented[n] = m[2]
		}
	}
	tools := testkit.ContractTools(t)
	for _, tool := range tools {
		if documented[tool.Name] != tool.Needs {
			t.Errorf("%s needs %s, and the document says %q", tool.Name, tool.Needs, documented[tool.Name])
		}
	}
	if len(documented) != len(tools) {
		t.Errorf("%d tools are documented, and there are %d", len(documented), len(tools))
	}
}

// Each kind of caller sees the tools that the authority matrix allows, and can call no other.
func TestMCPAuthorityMatrix(t *testing.T) {
	tools := testkit.ContractTools(t)
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Start()
		defer w.Stop()
		_, broker := w.Broker("broker")
		arranging := w.As(w.Enroll("arranging", "broker", []string{"arrange"}, []string{"fm_baseline"}).Secret)
		grant := func(name string, scopes ...string) string {
			if slices.Contains(scopes, "arrange") {
				return arranging.Mint("mint-"+name, testkit.ForRun(name, scopes...)).Token
			}
			return broker.Mint("mint-"+name, testkit.ForRun(name, scopes...)).Token
		}
		every := []string{"fm_baseline"}
		enroll := func(name, kind string, scopes ...string) string { return w.Enroll(name, kind, scopes, every).Secret }
		for _, c := range []struct {
			name, token string
			needs       []string
		}{
			{"owner", w.Enroll("remote", "owner", nil, nil).Secret, []string{"observe", "submit", "cancel", "audit", "manage", "arrange", "locate"}},
			{"broker", enroll("agents", "broker", "observe", "submit", "cancel"), []string{"observe", "cancel"}},
			{"managing broker", enroll("soma", "broker", "observe", "audit", "manage", "submit"), []string{"observe", "cancel", "audit", "manage"}},
			{"standalone", enroll("alone", "standalone", "observe", "submit", "cancel"), []string{"observe", "submit", "cancel"}},
			{"reader", grant("reader", "observe"), []string{"observe"}},
			{"worker", grant("worker", "submit"), []string{"submit"}},
			{"arranger", grant("arranger", "arrange"), []string{"arrange"}},
			{"locator", enroll("locator", "standalone", "locate"), []string{"locate"}},
			{"nobody", enroll("idle", "standalone"), nil},
		} {
			agent, want := w.Agent(c.token), names(tools, c.needs...)
			if got := agent.Listed(); !slices.Equal(got, want) {
				t.Errorf("%s sees %v, want %v", c.name, got, want)
			}
			if len(want) < len(tools) {
				hidden := tools[slices.IndexFunc(tools, func(x testkit.Tool) bool { return !slices.Contains(want, x.Name) })]
				if e := agent.UseRefused("forbidden", hidden.Name, map[string]any{}); !strings.Contains(e.Error.Detail, hidden.Needs) || e.Error.Retry != "no" {
					t.Errorf("%s: %+v does not name the scope %s", c.name, e.Error, hidden.Needs)
				}
			}
		}
	})
}

func TestMCPTransport(t *testing.T) {
	testkit.Validator(t)
	synctest.Test(t, func(t *testing.T) {
		w := testkit.NewWorld(t)
		w.Start()
		defer w.Stop()
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		list := func(a testkit.Agent, change func(*http.Request)) (int, http.Header, string) {
			rec := a.Post("tools/list", "", map[string]any{}, change)
			return rec.Code, rec.Header(), rec.Body.String()
		}
		for _, token := range []string{"", "not-a-credential"} {
			if code, h, _ := list(w.Agent(token), nil); code != http.StatusUnauthorized || !strings.HasPrefix(h.Get("WWW-Authenticate"), "Bearer") {
				t.Errorf("credential %q: %d %v", token, code, h)
			}
		}
		for _, origin := range []string{"https://evil.example", "http://localhost", "null"} {
			if code, _, _ := list(agent, func(r *http.Request) { r.Header.Set("Origin", origin) }); code != http.StatusForbidden {
				t.Errorf("origin %s: %d, want 403", origin, code)
			}
		}
		if code, _, _ := list(agent, func(r *http.Request) { r.Method = http.MethodGet }); code != http.StatusMethodNotAllowed {
			t.Errorf("GET: %d, want 405", code)
		}
		if code, _, body := list(agent, func(r *http.Request) { r.Header.Set("Mcp-Method", "tools/call") }); code != http.StatusBadRequest || !strings.Contains(body, "-32020") {
			t.Errorf("header mismatch: %d %s", code, body)
		}
		code, h, body := list(agent, nil)
		if code != http.StatusOK || h.Get("Content-Type") != "application/json" || h.Get("Cache-Control") != "no-store" || h.Get("Mcp-Session-Id") != "" {
			t.Errorf("%d %v", code, h)
		}
		if !strings.Contains(body, `"cacheScope":"private"`) || !strings.Contains(body, `"resultType":"complete"`) {
			t.Errorf("a list that depends on the credential must not be shared: %s", body)
		}
		if rec := agent.Post("prompts/list", "", map[string]any{}, nil); rec.Code == http.StatusOK && !strings.Contains(rec.Body.String(), `"prompts":[]`) {
			t.Errorf("prompts: %d %s", rec.Code, rec.Body)
		}
	})
}
