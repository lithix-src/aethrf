package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	folder      = "changes"
	handoffPart = "Handoff"
)

// The sections of a version in the changelog, in their order.
var headings = []string{"Added", "Changed", "Fixed", "Upgrading"}

var links = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// note is what one pull request says about itself.
type note struct {
	file, title string
	parts       map[string]string
}

// readNotes reads every note of a folder, in the order of their names.
func readNotes(dir string) ([]note, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var notes []note
	for _, path := range files {
		name := filepath.Base(path)
		if name == "README.md" {
			continue
		}
		text, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		n, err := parse(name, string(text))
		if err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, nil
}

func parse(file, text string) (note, error) {
	fail := func(format string, args ...any) (note, error) {
		return note{}, fmt.Errorf("%s/%s: %s", folder, file, fmt.Sprintf(format, args...))
	}
	chunks := strings.Split("\n"+strings.ReplaceAll(text, "\r\n", "\n"), "\n## ")
	title, ok := strings.CutPrefix(strings.TrimSpace(chunks[0]), "# ")
	if !ok {
		return fail("the first line must be a title, such as “# Read aircraft”")
	}
	if strings.Contains(title, "\n") {
		return fail("there is text above its first section")
	}
	n := note{file: file, title: title, parts: map[string]string{}}
	for _, chunk := range chunks[1:] {
		heading, body, _ := strings.Cut(chunk, "\n")
		heading, body = strings.TrimSpace(heading), strings.TrimSpace(body)
		listed := slices.Contains(headings, heading)
		switch {
		case !listed && heading != handoffPart:
			return fail("unknown section %q. There are %s and %s", heading, strings.Join(headings, ", "), handoffPart)
		case n.parts[heading] != "":
			return fail("%q is there twice", heading)
		case body == "":
			return fail("%q is empty. Leave it out", heading)
		case listed && !strings.HasPrefix(body, "- "):
			return fail("%q must be a list: start with \"- \"", heading)
		}
		n.parts[heading] = body
	}
	if n.parts[handoffPart] == "" {
		return fail("it has no %s section, which says what was checked", handoffPart)
	}
	// The text moves to other folders, so links have to start from a place that can be replaced.
	for _, link := range links.FindAllStringSubmatch(text, -1) {
		if !strings.HasPrefix(link[1], "../") && !strings.Contains(link[1], "://") {
			return fail("the link to %s must start with ../, or be a web address", link[1])
		}
	}
	return n, nil
}
