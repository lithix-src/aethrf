package docs

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

func text(t *testing.T, patterns ...string) string {
	t.Helper()
	var all strings.Builder
	for _, p := range patterns {
		files, err := filepath.Glob(filepath.Join(testkit.Root(), p))
		if err != nil || len(files) == 0 {
			t.Fatalf("no file matches %s: %v", p, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			raw, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			all.Write(raw)
			all.WriteByte('\n')
		}
	}
	return all.String()
}

// Each kind of thing that people can meet has a document that lists all of them.
func TestDocumentsNameWhatIsBuilt(t *testing.T) {
	for _, c := range []struct {
		what, document string
		code           []string
		name           *regexp.Regexp // Its first group is the name to look for.
		atLeast        int
	}{
		{"setting", "docs/CONFIGURATION.md", []string{"internal/config/*.go"},
			regexp.MustCompile(`yaml:"([a-z_]+)"`), 30},
		{"variable", "docs/CONFIGURATION.md", []string{"internal/config/*.go", "cmd/aetherrf/*.go", "compose*.yaml", "deploy/env.example"},
			regexp.MustCompile(`\b(AETHERRF_[A-Z_]+)\b`), 12},
		{"event", "docs/specs/CONTRACT.md", []string{"internal/journal/*.go"},
			regexp.MustCompile(`"([a-z_]+\.[a-z_]{3,})"`), 35},
		{"tool", "docs/specs/MCP.md", []string{"internal/mcp/*.go"},
			regexp.MustCompile(`"(aetherrf_[a-z_]+)"`), 20},
		{"log entry", "docs/LOGS.md", []string{"internal/logs/kinds.go"},
			regexp.MustCompile(`Code: +"([a-z_]+)"`), 30},
	} {
		documents := []string{c.document}
		if c.what == "setting" { // Recipes and schedules have a document of their own.
			documents = append(documents, "docs/PROFILES.md")
		}
		document := text(t, documents...)
		found := map[string]bool{}
		for _, m := range c.name.FindAllStringSubmatch(text(t, c.code...), -1) {
			found[m[1]] = true
		}
		if len(found) < c.atLeast {
			t.Errorf("found only %d of the kind %s in the code", len(found), c.what)
		}
		for name := range found {
			if !regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(document) {
				t.Errorf("%s does not mention the %s %s", c.document, c.what, name)
			}
		}
	}
}

func TestEveryPackageIsInTheArchitecture(t *testing.T) {
	document := text(t, "docs/ARCHITECTURE.md")
	for _, parent := range []string{"internal", "internal/receiver", "tools"} {
		entries, err := os.ReadDir(filepath.Join(testkit.Root(), parent))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			name := parent + "/" + e.Name()
			if e.IsDir() && e.Name() != "testdata" && !strings.Contains(document, "`"+name+"`") {
				t.Errorf("docs/ARCHITECTURE.md does not mention %s", name)
			}
		}
	}
}

// The plans tell why something was built, so an operation that only they name is not explained.
func TestEveryOperationIsInADocument(t *testing.T) {
	var contract struct {
		Paths map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal([]byte(text(t, "api/openapi.yaml")), &contract); err != nil {
		t.Fatal(err)
	}
	if len(contract.Paths) < 40 {
		t.Errorf("found only %d paths", len(contract.Paths))
	}
	documents := text(t, "docs/*.md", "docs/specs/*.md", "docs/workflows/*.md")
	variable := regexp.MustCompile(`\\\{[^}]*\\\}`)
	for path := range contract.Paths {
		pattern := variable.ReplaceAllString(regexp.QuoteMeta(path), "[^/\\s`]+")
		if !regexp.MustCompile(pattern + "(?:[^/a-z-]|$)").MatchString(documents) {
			t.Errorf("no document mentions %s", path)
		}
	}
}
