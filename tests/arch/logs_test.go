package arch

import (
	"regexp"
	"strings"
	"testing"
)

// Every entry of the log has a code and the same fields, because only one package can write any.
// Whoever starts a station hands it the screen to write to, and nothing else.
func TestOnlyLogsWritesTheLog(t *testing.T) {
	allowed := map[string]string{
		"internal/devices/devices.go": "keeps codes out of every log",
		"internal/station/station.go": "takes the screen from whoever starts it",
		"cmd/aetherrf/main.go":        "makes the screen",
	}
	library := regexp.MustCompile(`"(log|log/slog)"`)
	writes := regexp.MustCompile(`\bslog\.(Default|Debug|Info|Warn|Error|Log|LogAttrs)\w*\(|[lL]og(ger)?\.(Debug|Info|Warn|Error|Print\w*|Fatal\w*)\(|fmt\.Fprint\w*\(os\.Stderr`)
	for _, f := range files(t) {
		if !strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") || !strings.HasPrefix(f, "internal/") && !strings.HasPrefix(f, "cmd/") ||
			strings.HasPrefix(f, "internal/logs/") || strings.HasPrefix(f, "internal/testkit/") {
			continue
		}
		text := read(t, f)
		if library.MatchString(text) && allowed[f] == "" {
			t.Errorf("%s imports a logging library. Use internal/logs", f)
		}
		if m := writes.FindString(text); m != "" && !strings.HasPrefix(f, "cmd/") {
			t.Errorf("%s writes with %s and not through internal/logs", f, m)
		}
	}
}
