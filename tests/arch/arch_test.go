// Package arch enforces the invariants in CLAUDE.md that a compiler cannot.
package arch

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const module = "github.com/lithix-src/aetherrf"

func run(t *testing.T, name string, args ...string) []string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = testkit.Root()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, stderr.String())
	}
	return strings.Fields(string(out))
}

// files lists every file that is, or is about to be, in the repository.
func files(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, f := range run(t, "git", "ls-files", "--cached", "--others", "--exclude-standard") {
		if _, err := os.Stat(filepath.Join(testkit.Root(), f)); err == nil {
			out = append(out, f)
		}
	}
	return out
}

func read(t *testing.T, f string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(testkit.Root(), f))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestOnlyReceiverMayStartProcesses(t *testing.T) {
	banned := regexp.MustCompile(`"(os/exec|plugin)"|syscall\.(Exec|ForkExec)|os\.StartProcess|unix\.Exec`)
	for _, f := range files(t) {
		if !strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "internal/receiver/") {
			continue
		}
		if m := banned.FindString(read(t, f)); m != "" {
			t.Errorf("%s uses %s", f, m)
		}
	}
}

func TestReadAPICannotReachTheReceiver(t *testing.T) {
	for _, dep := range run(t, "go", "list", "-deps", "./internal/api") {
		switch dep {
		case module + "/internal/receiver", module + "/internal/station", module + "/internal/daemon":
			t.Errorf("internal/api depends on %s", dep)
		}
	}
}

// Evidence leaves only for the address that the owner configured, so one package has the way out.
func TestOnlyModelsConnectsToTheOutside(t *testing.T) {
	out := regexp.MustCompile(`http\.(Client|Transport|Get|Post|PostForm|Head|DefaultClient|DefaultTransport)\b|\bnet\.(Dial|Dialer|DialTimeout|DefaultResolver|Lookup\w+)\b|tls\.Dial`)
	for _, f := range files(t) {
		if !strings.HasPrefix(f, "internal/") || !strings.HasSuffix(f, ".go") || strings.HasSuffix(f, "_test.go") ||
			strings.HasPrefix(f, "internal/models/") || strings.HasPrefix(f, "internal/testkit/") {
			continue
		}
		for _, m := range out.FindAllString(read(t, f), -1) {
			// Finding the owner's receiver in the home network sends no evidence. It connects nowhere:
			// aetherrf-rtl does, to the address that was checked.
			if f == "internal/receiver/hackrf/remote.go" && m == "net.DefaultResolver" {
				continue
			}
			// The protected way to that receiver carries a key and commands for a radio, and no evidence.
			if strings.HasPrefix(f, "internal/radiolink/") && m == "net.Dialer" {
				continue
			}
			t.Errorf("%s uses %s", f, m)
		}
	}
}

// Tools go through the API, so that they cannot get around its checks.
func TestMCPReachesTheStationOnlyThroughTheAPI(t *testing.T) {
	for _, dep := range run(t, "go", "list", "-deps", "./internal/mcp") {
		switch dep {
		case module + "/internal/receiver", module + "/internal/station", module + "/internal/daemon",
			module + "/internal/journal":
			t.Errorf("internal/mcp depends on %s", dep)
		}
	}
}

func TestTestkitStaysOutOfTheBinary(t *testing.T) {
	for _, dep := range run(t, "go", "list", "-deps", "./cmd/...") {
		if dep == module+"/internal/testkit" || strings.HasPrefix(dep, "github.com/pb33f/") {
			t.Errorf("the binary depends on %s", dep)
		}
	}
}

func TestLegacyNameIsGone(t *testing.T) {
	legacy := "aeth" + "er"
	for _, f := range files(t) {
		for _, text := range []string{f, read(t, f)} {
			low := strings.ToLower(text)
			for i := strings.Index(low, legacy); i >= 0; {
				rest := low[i+len(legacy):]
				if !strings.HasPrefix(rest, "rf") {
					t.Errorf("%s contains the legacy name", f)
					break
				}
				next := strings.Index(rest, legacy)
				if next < 0 {
					break
				}
				i += len(legacy) + next
			}
		}
	}
}

func TestFilesStayUnder400Lines(t *testing.T) {
	for _, f := range files(t) {
		if f == "go.sum" {
			continue
		}
		n := 0
		for s := bufio.NewScanner(strings.NewReader(read(t, f))); s.Scan(); {
			n++
		}
		if n > 400 {
			t.Errorf("%s has %d lines", f, n)
		}
	}
}

// A source file that git ignores builds here and nowhere else.
func TestNoSourceFileIsIgnored(t *testing.T) {
	for _, f := range run(t, "git", "ls-files", "--others", "--ignored", "--exclude-standard", "--", "*.go", "*.sql", "*.md", "api") {
		t.Errorf("git ignores %s", f)
	}
}

func TestNoTestIsSkipped(t *testing.T) {
	skip := regexp.MustCompile(`\bt\.Skip(Now|f)?\(`)
	for _, f := range files(t) {
		if strings.HasSuffix(f, "_test.go") && f != "tests/arch/arch_test.go" && skip.MatchString(read(t, f)) {
			t.Errorf("%s skips a test", f)
		}
	}
}

// Every relative link works, and every document can be reached from the README.
func TestDocsAreLinked(t *testing.T) {
	link := regexp.MustCompile(`\]\(([^)#\s]+)(#[^)\s]*)?\)|(?m)@(docs/\S+\.md)`)
	reached := map[string]bool{}
	queue := []string{"README.md"}
	for len(queue) > 0 {
		doc := queue[0]
		queue = queue[1:]
		if reached[doc] {
			continue
		}
		reached[doc] = true
		for _, m := range link.FindAllStringSubmatch(read(t, doc), -1) {
			target := m[1]
			if strings.Contains(target, "://") {
				continue
			}
			path := filepath.Join(filepath.Dir(doc), target)
			if m[3] != "" {
				path = m[3]
			}
			if _, err := os.Stat(filepath.Join(testkit.Root(), path)); err != nil {
				t.Errorf("%s links to %s, which does not exist", doc, path)
			} else if strings.HasSuffix(path, ".md") {
				queue = append(queue, path)
			}
			// A list of the notes would be one more file that every pull request changes.
			if path == "changes/README.md" {
				notes, _ := filepath.Glob(filepath.Join(testkit.Root(), "changes", "*.md"))
				for _, n := range notes {
					queue = append(queue, filepath.Join("changes", filepath.Base(n)))
				}
			}
		}
	}
	for _, f := range files(t) {
		if strings.HasSuffix(f, ".md") && !reached[f] {
			t.Errorf("%s cannot be reached from README.md", f)
		}
	}
}
