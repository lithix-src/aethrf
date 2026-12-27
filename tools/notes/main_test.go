package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../.."

// Every note in the repository can be joined, so a mistake shows in its own pull request.
func TestTheNotesOfTheRepositoryAreValid(t *testing.T) {
	if _, err := readNotes(filepath.Join(root, folder)); err != nil {
		t.Error(err)
	}
}

func station(t *testing.T, notes map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"CHANGELOG.md":      "# Changelog\n\nIntro.\n\n## [Unreleased]\n\n### Added\n\n- An old line.\n\n### Upgrading\n\n- Back up.\n\n## [0.1.0]\n\nThe first.\n",
		"HANDOFF.md":        "# Handoff\n\n## Notes of each version\n\nNewest first.\n\n- [v0.1.0](docs/handoff/v0.1.0.md)\n\n## Next\n\nMore.\n",
		"api/openapi.yaml":  "openapi: 3.1.0\ninfo:\n  title: X\n  version: 0.1.0\n",
		"changes/README.md": "# How to write a note\n",
	}
	for name, text := range notes {
		files["changes/"+name] = text
	}
	for name, text := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func text(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestJoinMovesTheNotesIntoTheVersion(t *testing.T) {
	dir := station(t, map[string]string{
		"b-fix.md":     "# A fix\n\n## Fixed\n\n- It works.\n\n## Handoff\n\nAll tests passed.\n",
		"a-feature.md": "# A feature\n\n## Added\n\n- A thing, see\n  [its page](../docs/X.md#top).\n\n## Handoff\n\n### Not verified\n\n- A radio. See [the plan](../docs/plans/P.md).\n",
	})
	if err := join(dir, "v0.2.0-beta.1"); err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\nIntro.\n\n## [0.2.0-beta.1]\n\n### Added\n\n- An old line.\n- A thing, see\n  [its page](docs/X.md#top).\n\n" +
		"### Fixed\n\n- It works.\n\n### Upgrading\n\n- Back up.\n\n## [0.1.0]\n\nThe first.\n"
	if got := text(t, dir, "CHANGELOG.md"); got != want {
		t.Errorf("the changelog is\n%s\nand should be\n%s", got, want)
	}
	page := text(t, dir, "docs/handoff/v0.2.0-beta.1.md")
	for _, part := range []string{
		"[handoff](../../HANDOFF.md)",
		"## A feature\n\n### Not verified\n\n- A radio. See [the plan](../../docs/plans/P.md).\n",
		"## A fix\n\nAll tests passed.\n",
	} {
		if !strings.Contains(page, part) {
			t.Errorf("the page of the version lacks %q:\n%s", part, page)
		}
	}
	list := "- [v0.2.0-beta.1](docs/handoff/v0.2.0-beta.1.md)\n- [v0.1.0](docs/handoff/v0.1.0.md)\n"
	if !strings.Contains(text(t, dir, "HANDOFF.md"), list) {
		t.Error("the handoff does not list the new page first")
	}
	if !strings.Contains(text(t, dir, "api/openapi.yaml"), "\n  version: 0.2.0\n") {
		t.Error("the contract does not have the new version")
	}
	left, _ := filepath.Glob(filepath.Join(dir, "changes", "*"))
	if len(left) != 1 || filepath.Base(left[0]) != "README.md" {
		t.Errorf("left in changes: %v", left)
	}

	// The next version has no Unreleased section to start from.
	next := filepath.Join(dir, "changes", "c.md")
	if err := os.WriteFile(next, []byte("# C\n\n## Changed\n\n- C.\n\n## Handoff\n\nC.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := join(dir, "v0.2.0-beta.2"); err != nil {
		t.Fatal(err)
	}
	if got := text(t, dir, "CHANGELOG.md"); !strings.Contains(got, "Intro.\n\n## [0.2.0-beta.2]\n\n### Changed\n\n- C.\n\n## [0.2.0-beta.1]\n") {
		t.Errorf("the second version is in the wrong place:\n%s", got)
	}
}

func TestJoinRefusesAndChangesNothing(t *testing.T) {
	good := map[string]string{"a.md": "# A\n\n## Handoff\n\nChecked.\n"}
	for name, c := range map[string]struct {
		notes   map[string]string
		version string
		says    string
	}{
		"a bad version":       {good, "0.2", "name a version"},
		"a published version": {good, "v0.1.0", "already"},
		"nothing to join":     {nil, "v0.2.0", "no notes"},
		"a bad note":          {map[string]string{"a.md": "no title"}, "v0.2.0", "title"},
	} {
		dir := station(t, c.notes)
		before := text(t, dir, "CHANGELOG.md")
		err := join(dir, c.version)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v", name, err)
		}
		if text(t, dir, "CHANGELOG.md") != before {
			t.Errorf("%s changed the changelog", name)
		}
	}
}

func TestANoteSaysWhatIsWrongWithIt(t *testing.T) {
	for says, note := range map[string]string{
		"title":           "## Added\n\n- X.\n\n## Handoff\n\nY.\n",
		"unknown section": "# A\n\n## News\n\n- X.\n\n## Handoff\n\nY.\n",
		"twice":           "# A\n\n## Added\n\n- X.\n\n## Added\n\n- Z.\n\n## Handoff\n\nY.\n",
		"is empty":        "# A\n\n## Added\n\n## Handoff\n\nY.\n",
		"no Handoff":      "# A\n\n## Added\n\n- X.\n",
		"above its first": "# A\n\nLoose text.\n\n## Handoff\n\nY.\n",
		"start with \"-":  "# A\n\n## Added\n\nX.\n\n## Handoff\n\nY.\n",
		"start with ../":  "# A\n\n## Handoff\n\nSee [b](b.md).\n",
	} {
		if _, err := parse("a.md", note); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%q should say %q, and says %v", note, says, err)
		}
	}
}
