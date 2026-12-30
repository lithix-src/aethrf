package docs

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/limits"
)

// grouped writes a number as the document does: 16,384.
func grouped(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func TestTheDocumentHasEachLimitWithItsNumbers(t *testing.T) {
	rows := map[string]string{}
	for line := range strings.Lines(text(t, "docs/LIMITS.md")) {
		if cells := strings.Split(strings.TrimSpace(line), " | "); len(cells) == 6 {
			rows[strings.Trim(cells[0], "| `")] = strings.TrimSuffix(strings.Join(cells[2:], " | "), " |")
		}
	}
	for _, l := range limits.All {
		want := fmt.Sprintf("%s | %s | %s | %s to %s", grouped(l.In(limits.Small)), grouped(l.In(limits.Normal)),
			grouped(l.In(limits.Large)), grouped(l.Min), grouped(l.Max))
		if got := rows[string(l.Name)]; got != want {
			t.Errorf("docs/LIMITS.md has %q for %s, and the station %q", got, l.Name, want)
		}
	}
}
