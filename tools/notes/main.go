// Command notes joins the notes of the merged pull requests, one file each in changes/, into
// the changelog and a handoff page when a version is made. See changes/README.md.
//
//	go run ./tools/notes                  print what is not released yet
//	go run ./tools/notes v0.2.0-beta.1    join the notes into that version
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	versions = regexp.MustCompile(`^v((?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*))(?:-(?:beta|rc)\.[1-9]\d*)?$`)
	contract = regexp.MustCompile(`(?m)^  version: \S+$`)
)

// The heading in HANDOFF.md under which the pages of the versions are listed.
const listHeading = "## Notes of each version\n"

func main() {
	var err error
	switch len(os.Args) {
	case 1:
		err = show(".")
	case 2:
		err = join(".", os.Args[1])
	default:
		err = errors.New("usage: notes [version]")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func show(root string) error {
	notes, err := readNotes(filepath.Join(root, folder))
	if err != nil {
		return err
	}
	log, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		return err
	}
	_, unreleased, _ := split(string(log))
	fmt.Print(section("Unreleased", unreleased, notes))
	return nil
}

// join works everything out before it writes the first file.
func join(root, version string) error {
	match := versions.FindStringSubmatch(version)
	if match == nil {
		return errors.New("name a version, such as v0.2.0-beta.1")
	}
	notes, err := readNotes(filepath.Join(root, folder))
	if err != nil {
		return err
	}
	if len(notes) == 0 {
		return fmt.Errorf("there are no notes in %s/", folder)
	}
	text := map[string]string{}
	for _, name := range []string{"CHANGELOG.md", "HANDOFF.md", "api/openapi.yaml"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			return err
		}
		text[name] = string(b)
	}
	number := strings.TrimPrefix(version, "v")
	if strings.Contains(text["CHANGELOG.md"], "## ["+number+"]\n") {
		return fmt.Errorf("the changelog has %s already", version)
	}
	page := "docs/handoff/" + version + ".md"
	handoff, err := listed(text["HANDOFF.md"], version, page)
	if err != nil {
		return err
	}
	before, unreleased, after := split(text["CHANGELOG.md"])

	text["CHANGELOG.md"] = before + section(number, unreleased, notes) + "\n" + after
	text["HANDOFF.md"] = handoff
	text["api/openapi.yaml"] = contract.ReplaceAllString(text["api/openapi.yaml"], "  version: "+match[1])
	text[page] = handoffPage(version, notes)
	if err := os.MkdirAll(filepath.Join(root, "docs/handoff"), 0o755); err != nil {
		return err
	}
	for name, content := range text {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	for _, n := range notes {
		if err := os.Remove(filepath.Join(root, folder, n.file)); err != nil {
			return err
		}
	}
	fmt.Printf("Joined %d notes into %s. Now read CHANGELOG.md, HANDOFF.md and %s.\n", len(notes), version, page)
	return nil
}

// split cuts the changelog around its Unreleased section, or around the place for a new one.
func split(log string) (before, unreleased, after string) {
	const heading = "## [Unreleased]\n"
	if at := strings.Index(log, heading); at >= 0 {
		before, after = log[:at], log[at+len(heading):]
		end := strings.Index(after, "\n## [")
		if end < 0 {
			return before, after, ""
		}
		return before, after[:end+1], after[end+1:]
	}
	at := strings.Index(log, "\n## [")
	if at < 0 {
		return strings.TrimRight(log, "\n") + "\n\n", "", ""
	}
	return log[:at+1], "", log[at+1:]
}

// section is one version of the changelog: what was written there, then the notes.
func section(name, written string, notes []note) string {
	parts := map[string][]string{}
	var order []string
	intro, rest, _ := strings.Cut("\n"+written, "\n### ")
	if rest != "" {
		for part := range strings.SplitSeq(rest, "\n### ") {
			heading, body, _ := strings.Cut(part, "\n")
			order = append(order, heading)
			parts[heading] = append(parts[heading], strings.TrimSpace(body))
		}
	}
	for _, heading := range headings {
		for _, n := range notes {
			if body := n.parts[heading]; body != "" {
				parts[heading] = append(parts[heading], strings.ReplaceAll(body, "](../", "]("))
			}
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## [%s]\n", name)
	if intro = strings.TrimSpace(intro); intro != "" {
		b.WriteString("\n" + intro + "\n")
	}
	write := func(heading string) {
		if len(parts[heading]) > 0 {
			fmt.Fprintf(&b, "\n### %s\n\n%s\n", heading, strings.Join(parts[heading], "\n"))
			delete(parts, heading)
		}
	}
	for _, heading := range headings {
		write(heading)
	}
	for _, heading := range order {
		write(heading) // One that notes do not have, such as “Not there yet”.
	}
	return b.String()
}

func handoffPage(version string, notes []note) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Handoff notes of %s\n\nWhat each pull request in this version checked and left open, as it was then. "+
		"The state of the\nproject is in the [handoff](../../HANDOFF.md).\n", version)
	for _, n := range notes {
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", n.title, strings.ReplaceAll(n.parts[handoffPart], "](../", "](../../"))
	}
	return b.String()
}

// listed adds the page of a version as the first in the handoff's list.
func listed(handoff, version, page string) (string, error) {
	before, after, ok := strings.Cut(handoff, listHeading)
	if !ok {
		return "", fmt.Errorf("HANDOFF.md has no %q", strings.TrimSpace(listHeading))
	}
	entry := fmt.Sprintf("- [%s](%s)\n", version, page)
	body, rest, more := strings.Cut(after, "\n## ")
	if at := strings.Index(body, "\n- "); at >= 0 {
		body = body[:at+1] + entry + body[at+1:]
	} else {
		body = strings.TrimRight(body, "\n") + "\n\n" + entry
	}
	if more {
		body += "\n## " + rest
	}
	return before + listHeading + body, nil
}
