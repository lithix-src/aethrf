package outputs

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/visual"
)

var update = flag.Bool("update", false, "write the stored list and the table in docs/OUTPUTS.md instead of checking them")

func TestEveryEntryIsComplete(t *testing.T) {
	seen := map[string]bool{}
	for _, o := range All {
		if seen[o.Name] || o.Title == "" || o.Form == "" || len(o.Needs) == 0 || !strings.HasPrefix(o.Page, "#/") || len(o.Data) == 0 {
			t.Errorf("%+v", o)
		}
		seen[o.Name] = true
		for _, text := range []string{o.Shows, o.How} {
			if !strings.HasSuffix(text, ".") {
				t.Errorf("%s: %q is no sentence", o.Name, text)
			}
		}
	}
	for _, v := range visual.All {
		if !seen[string(v.Name)] {
			t.Errorf("the visual %s is no output", v.Name)
		}
	}
}

// The history leads to exactly the outputs that are there.
func TestTheHistoryLeadsToTheList(t *testing.T) {
	now := map[string]bool{}
	for i, c := range History {
		if c.Revision != i+1 || c.Detail == "" || len(c.Outputs) == 0 {
			t.Errorf("%+v", c)
		}
		for _, name := range c.Outputs {
			if now[name] == (c.What == Added) {
				t.Errorf("revision %d says %s of %s, which does not fit what came before", c.Revision, c.What, name)
			}
			now[name] = c.What != Removed
		}
	}
	for name, there := range now {
		if _, ok := Of(name); ok != there {
			t.Errorf("the history says that %s is there: %v", name, there)
		}
	}
	for _, name := range Names() {
		if !now[name] {
			t.Errorf("%s is not in the history", name)
		}
	}
	if len(Since(0)) != len(History) || len(Since(Revision())) != 0 {
		t.Error("Since counts wrongly")
	}
}

const kept = "testdata/list.txt"

// facts are what a program depends on, one output on each line below the revision. The words for
// people may get better at any time.
func facts() string {
	var b strings.Builder
	fmt.Fprintln(&b, Revision())
	for _, o := range All {
		o.Title, o.Shows, o.How = "", "", ""
		raw, err := json.Marshal(o)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(&b, "%s\n", raw)
	}
	return b.String()
}

// Services only look again if the revision went up.
func TestAChangeRaisesTheRevision(t *testing.T) {
	now := facts()
	raw, _ := os.ReadFile(kept)
	if string(raw) == now {
		return
	}
	var was int
	if _, err := fmt.Sscan(string(raw), &was); err == nil && was >= Revision() {
		t.Fatalf("the list changed, and services do not notice: add a line to History with the revision %d, then run `task docs:bands`", was+1)
	}
	if !*update {
		t.Fatalf("%s is out of date: run `task docs:bands`", kept)
	}
	if err := os.WriteFile(kept, []byte(now), 0o600); err != nil {
		t.Fatal(err)
	}
}

const (
	document = "../../docs/OUTPUTS.md"
	begin    = "<!-- table from internal/outputs: written by `task docs:bands` -->\n"
	end      = "<!-- end of the table -->\n"
)

func table() string {
	var b strings.Builder
	b.WriteString("| Output | Form | When | Data | Agents' tool |\n| --- | --- | --- | --- | --- |\n")
	for _, o := range All {
		var when, data, tools []string
		for _, w := range o.When() {
			when = append(when, string(w))
		}
		for _, d := range o.Data {
			one := fmt.Sprintf("`%s %s`", d.Method, d.Path)
			if d.When == Live {
				one += fmt.Sprintf(" lines `%s`", d.Field)
			}
			data = append(data, one)
			if d.Tool != "" && !slices.Contains(tools, "`"+d.Tool+"`") {
				tools = append(tools, "`"+d.Tool+"`")
			}
		}
		fmt.Fprintf(&b, "| [`%s`](#%s) | %s | %s | %s | %s |\n", o.Name, o.Name, o.Form, strings.Join(when, ", "), strings.Join(data, "<br>"), strings.Join(tools, ", "))
	}
	return b.String()
}

func TestTheDocumentShowsTheTable(t *testing.T) {
	raw, err := os.ReadFile(document)
	if err != nil {
		t.Fatal(err)
	}
	before, rest, ok := strings.Cut(string(raw), begin)
	got, after, ok2 := strings.Cut(rest, end)
	if !ok || !ok2 {
		t.Fatalf("%s has no place for the table", document)
	}
	if want := table(); got != want {
		if !*update {
			t.Fatal("the table in docs/OUTPUTS.md is out of date: run `task docs:bands`")
		}
		if err := os.WriteFile(document, []byte(before+begin+want+end+after), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
