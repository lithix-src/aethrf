package kinds

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write docs/KINDS.md and docs/kinds instead of checking them")

// pages are the files of the table, each with a page of its own, because one would be too long.
var pages = []struct{ file, title string }{
	{"1-broadcasts", "Broadcasts"}, {"2-air-and-sea", "Aircraft and ships"}, {"3-voice", "Two-way radio"},
	{"4-data", "Sensors, phones and Wi-Fi"}, {"5-space-and-radar", "Satellites, radar and the unknown"},
}

const about = "written by `task docs:bands` from `internal/library/kinds/table`, the same files that `GET /v1/kinds` and the\nsnapshot use. Do not edit it here."

type page struct{ strings.Builder }

func (p *page) line(format string, args ...any) { _, _ = fmt.Fprintf(p, format+"\n", args...) }

func (p *page) kind(k Kind) {
	p.line("\n## %s\n\nID: `%s`. Look with `%s`. %s\n", k.Title, k.ID, k.How.Recipe, k.How.Time)
	for i, l := range k.LookFor {
		p.line("%d. %s", i+1, l)
	}
	p.line("\n| Reading | How it looks |\n| --- | --- |")
	for _, r := range [][2]string{{"Good", k.Good}, {"Weak", k.Weak}, {"False", k.False}, {"Nothing", k.Empty}} {
		p.line("| %s | %s |", r[0], r[1])
	}
	p.line("\n**Confused with:**\n")
	for _, c := range k.Confused {
		p.line("- %s: %s", c.What, c.Tell)
	}
	p.line("\n**Next:** %s", k.Next)
	if k.Missing != "" {
		p.line("\n**Would need new processing:** %s", k.Missing)
	}
	p.line("\n**Where the limits come from:**\n")
	for _, l := range k.Limits {
		if l.Source == "" {
			p.line("- %s: our judgement.", l.Says)
		} else {
			p.line("- %s ([source](%s)).", l.Says, l.Source)
		}
	}
}

func TestTheDocumentShowsTheTable(t *testing.T) {
	index, out, n := &page{}, map[string]string{}, 0
	index.line("# What to look for in each kind of signal\n\nWhat a skilled operator checks first, and how a good, a weak and a false reading look. Back to the")
	index.line("[README](../README.md). This page is\n%s\n\n[The snapshot](SNAPSHOT.md) shows how the station uses it to judge a record.\n", about)
	index.line("| Kind | ID | Width that fits | One scan is enough |\n| --- | --- | --- | --- |")
	for _, p := range pages {
		some, err := load("table/" + p.file + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		name := "kinds/" + p.file[2:] + ".md"
		one := &page{}
		one.line("# Kinds: %s\n\nBack to [all kinds](../KINDS.md) or the [README](../../README.md). This page is\n%s", strings.ToLower(p.title[:1])+p.title[1:], about)
		for _, k := range some {
			anchor := strings.NewReplacer(" ", "-", "(", "", ")", "", ",", "", ".", "").Replace(strings.ToLower(k.Title))
			width, enough := "not checked", "yes"
			if w := k.Expect.WidthHz; len(w) == 2 {
				width = fmt.Sprintf("%g to %g kHz", float64(w[0])/1e3, float64(w[1])/1e3)
				if w[1] == 1 {
					width = "none: it cannot be seen"
				}
			}
			if k.How.Live || k.Messages != nil {
				enough = "no"
			}
			index.line("| [%s](%s#%s) | `%s` | %s | %s |", k.Title, name, anchor, k.ID, width, enough)
			one.kind(k)
			n++
		}
		out[name] = one.String()
	}
	if n != len(All) {
		t.Errorf("the pages hold %d of %d kinds: add the new file to pages", n, len(All))
	}
	out["KINDS.md"] = index.String()
	for name, want := range out {
		path := filepath.Join("../../../docs", name)
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
				t.Fatal(err)
			}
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
