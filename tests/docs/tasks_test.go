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

const taskName = `task ([a-z][a-z-]*(?::[a-z][a-z-]*)?)`

var (
	codeBlock  = regexp.MustCompile("(?s)```sh\n.*?```")
	taskInCode = regexp.MustCompile(`(?m)^` + taskName)
	taskInText = regexp.MustCompile("`" + taskName)
)

// Every task that a document tells people to run has to exist.
func TestDocumentedTasksExist(t *testing.T) {
	known := map[string]bool{}
	add := func(file, prefix string) {
		var f struct {
			Tasks map[string]yaml.Node `yaml:"tasks"`
		}
		raw, err := os.ReadFile(file)
		if err == nil {
			err = yaml.Unmarshal(raw, &f)
		}
		if err != nil {
			t.Fatal(err)
		}
		for name := range f.Tasks {
			known[prefix+name] = true
		}
	}
	add(filepath.Join(testkit.Root(), "Taskfile.yml"), "")
	groups, _ := filepath.Glob(filepath.Join(testkit.Root(), "taskfiles", "*.yml"))
	for _, g := range groups {
		add(g, strings.TrimSuffix(filepath.Base(g), ".yml")+":")
	}
	checked := 0
	for _, pattern := range []string{"*.md", "docs/*.md", "docs/specs/*.md", "docs/workflows/*.md"} {
		docs, _ := filepath.Glob(filepath.Join(testkit.Root(), pattern))
		for _, doc := range docs {
			raw, err := os.ReadFile(doc)
			if err != nil {
				t.Fatal(err)
			}
			calls := taskInText.FindAllStringSubmatch(string(raw), -1)
			for _, block := range codeBlock.FindAllString(string(raw), -1) {
				calls = append(calls, taskInCode.FindAllStringSubmatch(block, -1)...)
			}
			for _, m := range calls {
				checked++
				if !known[m[1]] {
					t.Errorf("%s mentions task %s, which does not exist", filepath.Base(doc), m[1])
				}
			}
		}
	}
	if checked < 50 {
		t.Errorf("found only %d mentions of a task", checked)
	}
}
