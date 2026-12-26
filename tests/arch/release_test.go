package arch

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// The contract names the version that it belongs to. docs/RELEASES.md explains it.
func TestTheContractHasTheNewestVersion(t *testing.T) {
	first := func(file, pattern string) string {
		text, err := os.ReadFile(filepath.Join(testkit.Root(), file))
		if err != nil {
			t.Fatal(err)
		}
		found := regexp.MustCompile(pattern).FindSubmatch(text)
		if found == nil {
			t.Fatalf("%s names no version", file)
		}
		return string(found[1])
	}
	newest := first("CHANGELOG.md", `(?m)^## \[(\d+\.\d+\.\d+)(?:-(?:beta|rc)\.\d+)?\]$`)
	if contract := first("api/openapi.yaml", `(?m)^  version: (\S+)$`); contract != newest {
		t.Errorf("the contract says %s and the changelog %s", contract, newest)
	}
}
