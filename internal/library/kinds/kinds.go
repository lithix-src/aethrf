// Package kinds knows what a skilled operator checks first in each kind of signal: what a
// good, a weak and a false reading look like, what it is confused with, and the next step.
// The entries are the YAML files in table. The API, the tools of agents and docs/KINDS.md
// all come from them. It is pure.
package kinds

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
)

// Shape is what a signal looks like in a spectrum.
type Shape string

// Shapes.
const (
	Thin  Shape = "thin"
	Hill  Shape = "hill"
	Block Shape = "block" // Flat and at least 1 MHz wide.
)

// Pattern is how a signal behaved from look to look.
type Pattern string

// Patterns.
const (
	Steady   Pattern = "steady"
	OnAndOff Pattern = "on_and_off"
	Once     Pattern = "once"
	NotKnown Pattern = "unknown" // One look, or too few.
)

// Kind is what to know about reading one kind of signal.
type Kind struct {
	ID    string       `yaml:"id"`
	Title string       `yaml:"title"`
	Types []bands.Type `yaml:"types"`
	// FromHz and ToHz tell apart kinds of the same type. Zero is no limit.
	FromHz  int64    `yaml:"from_hz"`
	ToHz    int64    `yaml:"to_hz"`
	Signals []string `yaml:"signals"` // IDs of finder entries.
	LookFor []string `yaml:"look_for"`
	Expect  Expect   `yaml:"expect"`
	// Messages is set if the station can read what it says.
	Messages *Messages `yaml:"messages"`
	How      How       `yaml:"how"`
	Good     string    `yaml:"good"`
	Weak     string    `yaml:"weak"`
	False    string    `yaml:"false"`
	Empty    string    `yaml:"empty"` // What it means that nothing was found.
	Confused []Other   `yaml:"confused_with"`
	Next     string    `yaml:"next"`
	// Missing is what the station cannot do yet.
	Missing string  `yaml:"needs_processing"`
	Limits  []Limit `yaml:"limits"`
}

// Expect is what the station can check by itself. What is empty is not checked.
type Expect struct {
	WidthHz  []int64   `yaml:"width_hz" json:"width_hz,omitempty"` // From and to.
	Shapes   []Shape   `yaml:"shapes" json:"shapes,omitempty"`
	Patterns []Pattern `yaml:"patterns" json:"patterns,omitempty"`
	AtHz     []int64   `yaml:"at_hz" json:"at_hz,omitempty"`
	// Channels are StepHz apart, and OffsetHz above a multiple of it.
	StepHz   int64 `yaml:"step_hz" json:"step_hz,omitempty"`
	OffsetHz int64 `yaml:"offset_hz" json:"offset_hz,omitempty"`
}

// Messages says how to judge a reading of messages.
type Messages struct {
	Kind string `yaml:"kind" json:"kind"` // As bands.Readings names it.
	// GoodRate and MostRate are messages per sender and second. Zero if senders differ too much.
	GoodRate float64 `yaml:"good_rate" json:"good_rate,omitempty"`
	MostRate float64 `yaml:"most_rate" json:"most_rate,omitempty"`
}

// How says how to look at it.
type How struct {
	Recipe string `yaml:"recipe" json:"profile_id"`
	Time   string `yaml:"time" json:"time"`
	Live   bool   `yaml:"live" json:"live"` // One scan is not enough.
}

// Other is something that it is confused with.
type Other struct {
	What string `yaml:"what" json:"what"`
	Tell string `yaml:"tell" json:"tell"` // How to tell them apart.
}

// Limit is where a value in the entry comes from. Without a source it is our judgement.
type Limit struct {
	Says   string `yaml:"says"`
	Source string `yaml:"source"`
}

//go:embed table/*.yaml
var files embed.FS

// All lists every kind, in the order of the files. The last one is for signals without a name.
var All = func() []Kind {
	names, err := fs.Glob(files, "table/*.yaml")
	if err != nil {
		panic(err)
	}
	var out []Kind
	for _, name := range names {
		some, err := load(name)
		if err != nil {
			panic(err) // The files are part of the binary.
		}
		out = append(out, some...)
	}
	return out
}()

func load(name string) (some []Kind, err error) {
	raw, err := files.ReadFile(name)
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&some); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return some, nil
}

// Of returns a kind by its ID.
func Of(id string) (Kind, bool) {
	i := slices.IndexFunc(All, func(k Kind) bool { return k.ID == id })
	if i < 0 {
		return Kind{}, false
	}
	return All[i], true
}

// At returns the kind that is likely at a frequency, from the frequency alone.
func At(hz int64) Kind { return For(bands.At(hz).Type, hz) }

// For returns the kind for a type of signal at a frequency.
func For(t bands.Type, hz int64) Kind {
	for _, k := range All {
		if slices.Contains(k.Types, t) && hz >= k.FromHz && (k.ToHz == 0 || hz < k.ToHz) {
			return k
		}
	}
	return All[len(All)-1]
}

// Reads returns the kind whose messages are read, by the name of the messages.
func Reads(messages string) (Kind, bool) {
	i := slices.IndexFunc(All, func(k Kind) bool { return k.Messages != nil && k.Messages.Kind == messages })
	if i < 0 {
		return Kind{}, false
	}
	return All[i], true
}

// Find returns the kinds for words or a frequency, those that are called so first. A finder
// entry that fits leads to its kind too.
func Find(q string) []Kind {
	if hz, ok := finder.Frequency(q); ok {
		return []Kind{At(hz)}
	}
	out, related := []Kind{}, []Kind{}
	for _, k := range All {
		named := true
		for _, w := range strings.Fields(strings.ToLower(q)) {
			named = named && strings.Contains(strings.ToLower(k.ID+" "+k.Title), strings.TrimSuffix(w, "s"))
		}
		if named {
			out = append(out, k)
		} else if slices.ContainsFunc(finder.Entries, func(e finder.Entry) bool { return slices.Contains(k.Signals, e.ID) && e.Matches(q) }) {
			related = append(related, k)
		}
	}
	return append(out, related...)
}
