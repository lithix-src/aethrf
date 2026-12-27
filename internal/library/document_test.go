package library

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

var update = flag.Bool("update", false, "write docs/METHODS.md and docs/methods instead of checking them")

// pages are the files of methods, each with a page of its own, because one would be too long.
var pages = []struct{ file, title string }{
	{"1-messages", "Read messages"}, {"2-signals", "Look for signals"}, {"3-broadcasts", "Broadcasts and reception"},
	{"4-questions", "Answer questions, and work well"},
}

const about = "written by `task docs:bands` from `internal/library/methods`, the same files that `GET /v1/library` and the\nagents' tool `aetherrf_read_library` use. Do not edit it here."

func link(title string) string {
	return strings.ReplaceAll(strings.ToLower(strings.ReplaceAll(title, ",", "")), " ", "-")
}

// documents returns what each page has to say, by its path below docs.
func documents(t *testing.T) map[string]string {
	t.Helper()
	index, out, n := &page{}, map[string]string{}, 0
	index.line("# Methods in the scan library\n")
	index.line("How each task is done well with the station. Back to the [README](../README.md). This page is\n%s", about)
	index.line("[The scan library](LIBRARY.md) shows how to use it and how to add methods of your own.")
	for _, p := range pages {
		raw, err := files.ReadFile("methods/" + p.file + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		var some []Method
		if err := yaml.Unmarshal(raw, &some); err != nil {
			t.Fatal(err)
		}
		n += len(some)
		name := "methods/" + p.file[2:] + ".md"
		index.line("\n## %s\n\n| Task | ID | Tried with a radio |\n| --- | --- | --- |", p.title)
		one := &page{}
		one.line("# Methods: %s\n", strings.ToLower(p.title[:1])+p.title[1:])
		one.line("Back to [all methods](../METHODS.md) or the [README](../../README.md). This page is\n%s", about)
		for _, m := range some {
			index.line("| [%s](%s#%s) | `%s` | %s |", m.Title, name, link(m.Title), m.ID, m.Tried.WithRadio)
			one.method(m)
		}
		out[name] = one.String()
	}
	if n != len(BuiltIn) {
		t.Errorf("the pages hold %d of %d methods: add the new file to pages", n, len(BuiltIn))
	}
	out["METHODS.md"] = index.String()
	return out
}

type page struct{ strings.Builder }

func (p *page) line(format string, args ...any) { _, _ = fmt.Fprintf(p, format+"\n", args...) }

func (p *page) method(m Method) {
	p.line("\n## %s\n", m.Title)
	p.line("%s ID: `%s`.\n", m.UseWhen, m.ID)
	p.line("- **Needs:** %s", m.Needs)
	p.line("- **Time:** %s", m.Time)
	if len(m.Recipes) > 0 {
		p.line("- **Recipes:** `%s`", strings.Join(m.Recipes, "`, `"))
	}
	p.line("")
	for i, s := range m.Steps {
		p.line("%d. %s%s", i+1, s.Do, call(s))
	}
	p.line("\n**Complete when:** %s\n", m.Complete)
	p.line("| You see | It means | Then |")
	p.line("| --- | --- | --- |")
	for _, r := range m.Results {
		p.line("| %s | %s | %s |", r.See, r.Means, r.Then)
	}
	p.line("\n- **Cannot tell:** %s", m.CannotTell)
	p.line("- **Tried with a radio:** %s. %s", m.Tried.WithRadio, m.Tried.Detail)
	if len(m.SeeAlso) > 0 {
		p.line("- **See also:** `%s`", strings.Join(m.SeeAlso, "`, `"))
	}
}

// call shows the tool of a step, with … for what has to be filled in.
func call(s Step) string {
	if s.Tool == "" {
		return ""
	}
	raw, err := json.Marshal(s.Arguments)
	if err != nil {
		return err.Error()
	}
	text := "`" + s.Tool + "`"
	if len(s.Arguments) > 0 {
		text += " with `" + string(raw) + "`"
	}
	var names []string
	for name := range s.FillIn {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		text += fmt.Sprintf("; `%s`: %s", name, s.FillIn[name])
	}
	return "<br>" + text
}

func TestTheDocumentShowsTheTable(t *testing.T) {
	for name, want := range documents(t) {
		path := filepath.Join("../../docs", name)
		if *update {
			if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Errorf("docs/%s is out of date (%v): run `task docs:bands`", name, err)
		}
	}
}
