package processing

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/profile"
)

var update = flag.Bool("update", false, "write docs/PROCESSING.md instead of checking it")

const document = "../../docs/PROCESSING.md"

// amount writes a number with the unit that people would use.
func amount(n Number) string {
	unit, v := n.Unit, n.Value
	for _, u := range []struct{ from, to string }{{"Hz", "MHz"}, {"samples/s", "million samples/s"}} {
		if unit == u.from && v >= 1e6 {
			unit, v = u.to, v/1e6
		}
	}
	if unit == "Hz" && v >= 1e3 {
		unit, v = "kHz", v/1e3
	}
	return strconv.FormatFloat(v, 'f', -1, 64) + " " + unit
}

func write() string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# How the station gets its results\n")
	line("The steps from the antenna to a record, what each one loses, and what can go wrong. Back to the")
	line("[README](../README.md). This page is written by `task docs:bands` from `internal/processing`, the")
	line("same table that `GET /v1/processing` and the agents' tool `aetherrf_read_processing` use. Do not")
	line("edit it here. Its numbers are the constants of the program.\n")
	line("[Look things up](LOOKUP.md) shows how to ask for it.")
	for _, p := range All {
		line("\n## %s\n", p.Title)
		line("%s In the API: `%s`.", p.About, p.ID)
		for i, s := range p.Steps {
			line("\n### %s: %d. %s\n", p.Title, i+1, s.Title)
			line("%s\n", s.Plain)
			line("- **Technical:** %s", s.Technical)
			line("- **Lost:** %s", s.Loses)
			line("- **Can go wrong:** %s", s.CanGoWrong)
			var numbers []string
			for _, n := range s.Numbers {
				numbers = append(numbers, n.Name+": "+amount(n))
			}
			if len(numbers) > 0 {
				line("- **Numbers:** %s", strings.Join(numbers, ". "))
			}
		}
	}
	return b.String()
}

func TestTheDocumentShowsTheTable(t *testing.T) {
	want := write()
	if *update {
		if err := os.WriteFile(document, []byte(want), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got, err := os.ReadFile(document); err != nil || string(got) != want {
		t.Errorf("docs/PROCESSING.md is out of date (%v): run `task docs:bands`", err)
	}
}

// Every class that the station can run is described, and every step says all that it should.
func TestEverythingIsDescribed(t *testing.T) {
	for _, c := range profile.Classes {
		if _, ok := Of(string(c)); !ok && c != profile.NarrowbandIQ {
			t.Errorf("%s is not described", c)
		}
	}
	for _, p := range All {
		seen := map[string]bool{}
		for _, s := range p.Steps {
			for _, text := range []string{s.ID, s.Title, s.Plain, s.Technical, s.Loses, s.CanGoWrong} {
				if text == "" {
					t.Errorf("%s/%s leaves something out", p.ID, s.ID)
				}
			}
			if seen[s.ID] {
				t.Errorf("%s has %s twice", p.ID, s.ID)
			}
			seen[s.ID] = true
			for _, n := range s.Numbers {
				if n.Value <= 0 || n.Name == "" || n.Unit == "" {
					t.Errorf("%s/%s: %+v", p.ID, s.ID, n)
				}
			}
		}
	}
}
