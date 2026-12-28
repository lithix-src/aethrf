package arch

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// The journal applies migrations by their position. After a gap in the numbers, the file that
// fills it later would be skipped on every station that has the ones after it.
func TestMigrationsAreNumberedWithoutGaps(t *testing.T) {
	files, err := filepath.Glob("../../internal/journal/migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for i, f := range files {
		if want := fmt.Sprintf("%04d_", i+1); !strings.HasPrefix(filepath.Base(f), want) {
			t.Errorf("%s should start with %s", filepath.Base(f), want)
		}
	}
}
