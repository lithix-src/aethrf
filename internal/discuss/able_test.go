package discuss

import (
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/outputs"
)

// The model must not hear of fewer results than services do.
func TestTheModelHearsOfEveryOutput(t *testing.T) {
	list := able{}.list(false)
	for _, o := range outputs.All {
		if o.WithModel || !slices.Contains(o.When(), outputs.Stored) {
			continue
		}
		if !strings.Contains(list, strings.ToLower(o.Title)) {
			t.Errorf("%s is missing in\n%s", o.Name, list)
		}
	}
}
