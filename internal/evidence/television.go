package evidence

import (
	"slices"
	"time"
)

// TVProgram is one of the programs of a television channel. The names are what the station says.
type TVProgram struct {
	Number    int    `json:"number"`
	Channel   string `json:"channel,omitempty"` // What a television shows, such as 9.1.
	Name      string `json:"name,omitempty"`
	Shown     bool   `json:"shown"`
	Encrypted bool   `json:"encrypted"`
}

// Television is what one channel sent, in the form in which the API shows it.
type Television struct {
	Channel     int            `json:"channel"`
	FrequencyHz int64          `json:"frequency_hz"` // Its middle.
	Received    bool           `json:"received"`
	Missing     NoPicture      `json:"no_picture,omitempty"` // Empty while a program is shown.
	SNRDB       float64        `json:"snr_db,omitempty"`
	Programs    []TVProgram    `json:"programs"`
	Packets     int            `json:"packets"`
	Damaged     int            `json:"packets_damaged"`
	TooSlow     bool           `json:"too_slow,omitempty"`        // The computer did not keep up: live in the last 10 seconds, and in a record at any time.
	NothingKept bool           `json:"recording_empty,omitempty"` // Someone recorded, and no picture came while they did.
	Gaps        []Interruption `json:"interrupted,omitempty"`
}

// Interruption is a time in which nothing was received, because the radio was tuned anew.
type Interruption struct {
	From string `json:"from"` // As all times in the API.
	To   string `json:"to"`
}

// Interrupted notes that nothing came between two moments.
func (t *Television) Interrupted(from, to time.Time) {
	const milliseconds = "2006-01-02T15:04:05.000Z"
	t.Gaps = append(slices.Clone(t.Gaps), Interruption{from.UTC().Format(milliseconds), to.UTC().Format(milliseconds)})
}

// NoPicture is why no program is shown.
type NoPicture string

// Reasons for it.
const (
	NoStation    NoPicture = "no_station"    // Nothing that this station can read, or it does not arrive.
	NotReadable  NoPicture = "not_readable"  // Something is there, too weak or with too many echoes.
	NotYet       NoPicture = "not_yet"       // It is read, and the picture is about to start.
	AllEncrypted NoPicture = "all_encrypted" // Every program is closed.
	NotShown     NoPicture = "not_shown"     // The program that was asked for is encrypted or not there.
)

// Explain sets why nothing is shown. there says that a station was noticed, and wanted is the
// program that was asked for, or 0.
func (t *Television) Explain(there bool, wanted int) {
	open := func(p TVProgram) bool { return !p.Encrypted }
	_, shown := t.Shown()
	switch {
	case shown:
		t.Missing = ""
	case !t.Received && there:
		t.Missing = NotReadable
	case !t.Received:
		t.Missing = NoStation
	case len(t.Programs) == 0:
		t.Missing = NotYet
	case !slices.ContainsFunc(t.Programs, open):
		t.Missing = AllEncrypted
	case wanted != 0 && !slices.ContainsFunc(t.Programs, func(p TVProgram) bool { return p.Number == wanted && open(p) }):
		t.Missing = NotShown
	default:
		t.Missing = NotYet
	}
}

// Shown returns the program that is played.
func (t *Television) Shown() (TVProgram, bool) {
	if t != nil {
		for _, p := range t.Programs {
			if p.Shown {
				return p, true
			}
		}
	}
	return TVProgram{}, false
}

// Title names a program as a person would.
func (p TVProgram) Title() string {
	switch {
	case p.Channel != "" && p.Name != "":
		return p.Channel + " " + p.Name
	case p.Channel != "":
		return p.Channel
	}
	return p.Name
}

// Video is recorded television: an MP4 file that is complete in itself.
type Video struct {
	FrequencyHz   int64
	Program       int
	StartedAt     time.Time
	Seconds       float64
	Width, Height int
	MediaType     string
	Data          []byte
}
