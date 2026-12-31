// Package dashboard defines what someone can ask the first page to show: one to eight panels in a
// fixed layout, or up to eight of any size, each with pointers to what the station has. It is pure, and knows nothing about records. There is no
// name for the receiver, the emergency stop or the chat, so nobody can move those.
package dashboard

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Name is a panel.
type Name string

// The panels.
const (
	Spectrum  Name = "spectrum_focus"
	Waterfall Name = "waterfall_slice"
	Tuner     Name = "live_tuner"
	Map       Name = "geo_map"
	Context   Name = "band_context"
	Situation Name = "situation_board"
)

// MostPanels fit into a fixed layout, and MostFree into a free one.
const (
	MostPanels = 3
	MostFree   = 8
)

// Free is the layout in which each panel has a size: a width of 12 columns, and a height in rows.
const Free = "free"

// The size of a panel in a free layout if nobody says.
const (
	UsualWidth  = 6
	UsualHeight = 5
)

// DefaultHours is how far back a panel goes if nobody says.
const DefaultHours = 24

const longest = 7 * 24 * time.Hour

// takes lists the pointers of each panel, by their names in the contract.
var takes = map[Name][]string{
	Spectrum:  {"frequency_hz", "from_hz", "to_hz", "observation_id", "baseline_id"},
	Waterfall: {"frequency_hz", "from_hz", "to_hz", "observation_id", "hours", "from", "to"},
	Tuner:     {"frequency_hz"},
	Map:       {"kind", "hours", "observation_id"},
	Context:   {"frequency_hz", "from_hz", "to_hz", "observation_id"},
	Situation: {},
}

// layouts has how many panels each one shows. The first one for a number is the usual one.
var layouts = []struct {
	name  string
	shows int
}{{"single", 1}, {"side_by_side", 2}, {"stacked", 2}, {"main_left", 3}, {"columns", 3}}

// Kind says what a panel shows, and which pointers it takes.
type Kind struct {
	Name  Name
	Shows string
	Takes []string
}

// Kinds lists the panels.
func Kinds() []Kind {
	out := []Kind{
		{Name: Spectrum, Shows: "The newest scan there, or one record, with the usual level or another record behind it"},
		{Name: Waterfall, Shows: "Many scans of a band, one row each"},
		{Name: Tuner, Shows: "A player for one station. Someone has to press Listen live"},
		{Name: Map, Shows: "Aircraft and ships where they said they were"},
		{Name: Context, Shows: "What lives at a frequency, and what can be done with it"},
		{Name: Situation, Shows: "How the station and its radios are, and what needs a person"},
	}
	for i := range out {
		out[i].Takes = slices.Clone(takes[out[i].Name])
	}
	return out
}

// Layouts lists the fixed layouts, and Fits how many panels one has.
func Layouts() (names []string) {
	for _, l := range layouts {
		names = append(names, l.name)
	}
	return names
}

// Fits is how many panels a layout shows.
func Fits(layout string) int {
	for _, l := range layouts {
		if l.name == layout {
			return l.shows
		}
	}
	return 0
}

// Panel is one with its pointers, as it was asked for. What is empty was not given.
type Panel struct {
	Panel         Name       `json:"panel"`
	FrequencyHz   int64      `json:"frequency_hz,omitempty"`
	FromHz        int64      `json:"from_hz,omitempty"`
	ToHz          int64      `json:"to_hz,omitempty"`
	ObservationID string     `json:"observation_id,omitempty"`
	BaselineID    string     `json:"baseline_id,omitempty"`
	Kind          string     `json:"kind,omitempty"`
	Hours         int        `json:"hours,omitempty"`
	From          *time.Time `json:"from,omitempty"`
	To            *time.Time `json:"to,omitempty"`
	Width         int        `json:"width,omitempty"`
	Height        int        `json:"height,omitempty"`
}

// Size is how large it is in a free layout.
func (p Panel) Size() (width, height int) {
	return cmp.Or(p.Width, UsualWidth), cmp.Or(p.Height, UsualHeight)
}

// View is what a page shows. Layout is empty if nobody chose one.
type View struct {
	Layout string  `json:"layout,omitempty"`
	Panels []Panel `json:"panels"`
	Speak  bool    `json:"speak_summary,omitempty"`
}

// Shape is the layout, also if nobody chose one.
func (v View) Shape() string {
	if v.Layout != "" {
		return v.Layout
	}
	if slices.ContainsFunc(v.Panels, Panel.sized) {
		return Free
	}
	for _, l := range layouts {
		if l.shows == len(v.Panels) {
			return l.name
		}
	}
	return ""
}

// Same reports whether both look alike. Whether one is spoken does not count.
func (v View) Same(o View) bool {
	return v.Shape() == o.Shape() && slices.EqualFunc(v.Panels, o.Panels, func(a, b Panel) bool {
		aw, ah := a.Size()
		bw, bh := b.Size()
		return a.same(b) && aw == bw && ah == bh
	})
}

func (p Panel) sized() bool { return p.Width != 0 || p.Height != 0 }

// same reports whether both show the same, however large.
func (p Panel) same(o Panel) bool {
	at := func(t *time.Time) int64 {
		if t == nil {
			return 0
		}
		return t.UnixMilli()
	}
	if at(p.From) != at(o.From) || at(p.To) != at(o.To) {
		return false
	}
	p.From, p.To, o.From, o.To = nil, nil, nil, nil
	p.Width, p.Height, o.Width, o.Height = 0, 0, 0, 0
	return p == o
}

// Check says what is wrong with a view, apart from what the records decide.
func (v View) Check() error {
	free := v.Shape() == Free
	switch {
	case free && (len(v.Panels) < 1 || len(v.Panels) > MostFree):
		return fmt.Errorf("panels must have 1 to %d of them in a free layout", MostFree)
	case !free && (len(v.Panels) < 1 || len(v.Panels) > MostPanels):
		return fmt.Errorf("panels must have 1 to %d of them, or up to %d with the layout free", MostPanels, MostFree)
	case !free && slices.ContainsFunc(v.Panels, Panel.sized):
		return fmt.Errorf("width and height are only for the layout free")
	}
	if v.Layout != "" && !free {
		fits := false
		for _, l := range layouts {
			if l.name == v.Layout {
				if l.shows != len(v.Panels) {
					return fmt.Errorf("the layout %s shows %d panels, and there are %d", l.name, l.shows, len(v.Panels))
				}
				fits = true
			}
		}
		if !fits {
			return fmt.Errorf("there is no layout %q. There are single, side_by_side, stacked, main_left, columns and free", v.Layout)
		}
	}
	for i, p := range v.Panels {
		if err := p.check(); err != nil {
			return fmt.Errorf("panel %d: %w", i+1, err)
		}
		if slices.ContainsFunc(v.Panels[:i], p.same) {
			return fmt.Errorf("panel %d: the same panel is there twice", i+1)
		}
	}
	return nil
}

func (p Panel) given() []string {
	var out []string
	for _, one := range []struct {
		name string
		is   bool
	}{
		{"frequency_hz", p.FrequencyHz != 0}, {"from_hz", p.FromHz != 0}, {"to_hz", p.ToHz != 0},
		{"observation_id", p.ObservationID != ""}, {"baseline_id", p.BaselineID != ""}, {"kind", p.Kind != ""},
		{"hours", p.Hours != 0}, {"from", p.From != nil}, {"to", p.To != nil},
	} {
		if one.is {
			out = append(out, one.name)
		}
	}
	return out
}

func (p Panel) check() error {
	may, known := takes[p.Panel]
	if !known {
		return fmt.Errorf("there is no panel %q. There are spectrum_focus, waterfall_slice, live_tuner, geo_map, band_context and situation_board", p.Panel)
	}
	for _, name := range p.given() {
		if !slices.Contains(may, name) {
			with := "nothing"
			if len(may) > 0 {
				with = strings.Join(may, ", ")
			}
			return fmt.Errorf("%s does not take %s. It takes %s", p.Panel, name, with)
		}
	}
	switch {
	case (p.FromHz == 0) != (p.ToHz == 0):
		return fmt.Errorf("from_hz and to_hz go together")
	case p.FromHz > 0 && p.FromHz >= p.ToHz:
		return fmt.Errorf("from_hz must be lower than to_hz")
	case p.FromHz > 0 && p.FrequencyHz > 0 && (p.FrequencyHz < p.FromHz || p.FrequencyHz > p.ToHz):
		return fmt.Errorf("frequency_hz must be between from_hz and to_hz")
	case (p.From == nil) != (p.To == nil):
		return fmt.Errorf("from and to go together")
	case p.From != nil && p.Hours > 0:
		return fmt.Errorf("give hours, or from and to, and not both")
	case p.From != nil && !p.From.Before(*p.To):
		return fmt.Errorf("from must be before to")
	case p.From != nil && p.To.Sub(*p.From) > longest:
		return fmt.Errorf("from and to may be at most 7 days apart")
	case p.From != nil && p.ObservationID != "":
		return fmt.Errorf("a record has its own time. Give observation_id, or from and to, and not both")
	case p.Panel == Map && p.Hours > 0 && p.ObservationID != "":
		return fmt.Errorf("a record has its own time. Give observation_id or hours, and not both")
	case p.Panel == Map && p.Kind != "" && p.Kind != "aircraft" && p.Kind != "ships":
		return fmt.Errorf("kind must be aircraft or ships, because nobody else says where they are")
	case p.Panel == Tuner && p.FrequencyHz == 0:
		return fmt.Errorf("live_tuner needs frequency_hz")
	}
	return nil
}

// Middle is the frequency that a panel is about, or 0.
func (p Panel) Middle() int64 {
	if p.FrequencyHz > 0 {
		return p.FrequencyHz
	}
	return (p.FromHz + p.ToHz) / 2
}

// Window is the time that a panel shows, if it is not about a record.
func (p Panel) Window(now int64) (from, to int64) {
	if p.From != nil {
		return p.From.UnixMilli(), p.To.UnixMilli()
	}
	hours := p.Hours
	if hours == 0 {
		hours = DefaultHours
	}
	return now - int64(hours)*time.Hour.Milliseconds(), now + 1
}
