// Package library knows how tasks are done well with the station: what to read first, how
// long to listen, when a reading is complete, and what an empty one means. Its methods are
// the YAML files in this directory, and those that the owner adds in the configuration. The
// API, the tools of agents and docs/METHODS.md all come from it. It is pure.
package library

import (
	"bytes"
	"cmp"
	"embed"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/finder"
)

// Method is a way to do one task.
type Method struct {
	ID      string `yaml:"id"`
	Title   string `yaml:"title"`
	UseWhen string `yaml:"use_when"`
	Words   string `yaml:"words"` // More that people may ask with.
	// Signals are IDs of finder entries. A frequency in one of them leads here.
	Signals []string `yaml:"signals"`
	// AnyFrequency is for methods that suit a frequency that no other one is made for.
	AnyFrequency bool     `yaml:"any_frequency"`
	Needs        string   `yaml:"needs"`
	Time         string   `yaml:"time"`
	Recipes      []string `yaml:"recipes"`
	Steps        []Step   `yaml:"steps"`
	Complete     string   `yaml:"complete_when"`
	Results      []Result `yaml:"results"`
	CannotTell   string   `yaml:"cannot_tell"`
	Tried        Tried    `yaml:"tried"`
	Processing   string   `yaml:"processing"`
	SeeAlso      []string `yaml:"see_also"`
	// Own is true if it comes from the configuration.
	Own bool `yaml:"-"`
}

// Step is one thing to do, with a tool or without.
type Step struct {
	Do        string            `yaml:"do"`
	Tool      string            `yaml:"tool"`
	Arguments map[string]any    `yaml:"arguments"`
	FillIn    map[string]string `yaml:"fill_in"`
}

// Scans reports whether the step leads to a use of the receiver, now or on a schedule.
func (s Step) Scans() bool { return s.Tool == submit || s.Tool == "aetherrf_set_duty" }

// Result says how to read one outcome.
type Result struct {
	See   string `yaml:"see" json:"see"`
	Means string `yaml:"means" json:"means"`
	Then  string `yaml:"then" json:"then"`
}

// Tried says what is proven.
type Tried struct {
	WithRadio string `yaml:"with_radio" json:"with_radio"` // yes, partly or no.
	Detail    string `yaml:"detail" json:"detail"`
}

//go:embed methods/*.yaml
var files embed.FS

// BuiltIn holds the methods of the program, in the order of its files.
var BuiltIn = func() []Method {
	names, err := fs.Glob(files, "methods/*.yaml")
	if err != nil {
		panic(err)
	}
	var out []Method
	for _, name := range names {
		raw, err := files.ReadFile(name)
		if err != nil {
			panic(err)
		}
		var some []Method
		dec := yaml.NewDecoder(bytes.NewReader(raw))
		dec.KnownFields(true)
		if err := dec.Decode(&some); err != nil {
			panic(fmt.Sprintf("%s: %v", name, err)) // The files are part of the binary.
		}
		out = append(out, some...)
	}
	return out
}()

// Library is what one station knows.
type Library []Method

// With returns the built-in methods and the owner's. One with the ID of a built-in method
// takes its place.
func With(own []Method) Library {
	out := slices.Clone(BuiltIn)
	for _, m := range own {
		m.Own = true
		if m.Tried.WithRadio == "" {
			m.Tried = Tried{WithRadio: "no", Detail: "The owner has not noted whether it was tried."}
		}
		if i := slices.IndexFunc(out, func(b Method) bool { return b.ID == m.ID }); i >= 0 {
			out[i] = m
		} else {
			out = append(out, m)
		}
	}
	return out
}

// Of returns one method.
func (l Library) Of(id string) (Method, bool) {
	i := slices.IndexFunc(l, func(m Method) bool { return m.ID == id })
	if i < 0 {
		return Method{}, false
	}
	return l[i], true
}

// withUnit finds a frequency in a sentence. A number alone could be anything there.
var withUnit = regexp.MustCompile(`(?i)\b[0-9]+(?:\.[0-9]+)?\s*[kmg]?hz\b`)

// Find returns the methods for a task, best first: those that share the most words with the
// question, or that are made for the frequency in it.
func (l Library) Find(q string) Library {
	hz, frequency := finder.Frequency(q)
	if at := withUnit.FindString(q); !frequency && at != "" {
		hz, frequency = finder.Frequency(at)
		q = strings.Replace(q, at, " ", 1)
	} else if frequency {
		q = ""
	}
	type hit struct {
		m     Method
		score int
	}
	var hits []hit
	for _, m := range l {
		score := 3 * m.shares(q)
		switch {
		case !frequency:
		case m.madeFor(hz):
			score += 2
		case m.AnyFrequency:
			score++
		}
		if score > 0 {
			hits = append(hits, hit{m, score})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.score, a.score) })
	out := Library{}
	for _, h := range hits {
		out = append(out, h.m)
	}
	return out
}

func (m Method) madeFor(hz int64) bool {
	return slices.ContainsFunc(finder.Entries, func(e finder.Entry) bool {
		return slices.Contains(m.Signals, e.ID) && hz >= e.FromHz && hz < e.ToHz
	})
}

// common words say nothing about a task.
var common = strings.Fields(`a about all am an and any are at be by can could did do does for from get have here how i if in
	is it its me my near nearby now of on or our please show signal signals station tell that the there these this to
	today us was we were what when where which who will with you your use find frequency radio mhz scan`)

func wordsIn(text string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len(w) > 1 && !slices.Contains(common, w) {
			out = append(out, w)
		}
	}
	return out
}

// shares counts the words of a question that the method knows, whatever their ending.
func (m Method) shares(q string) int {
	known, n := wordsIn(strings.Join([]string{m.ID, m.Title, m.Words}, " ")), 0
	for _, w := range wordsIn(q) {
		stem := strings.TrimSuffix(w, "s")
		if len(stem) > 2 && slices.ContainsFunc(known, func(k string) bool { return k == w || strings.TrimSuffix(k, "s") == stem }) || slices.Contains(known, w) {
			n++
		}
	}
	return n
}
