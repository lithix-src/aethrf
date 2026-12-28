package evidence

import "time"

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
	Channel     int         `json:"channel"`
	FrequencyHz int64       `json:"frequency_hz"` // Its middle.
	Received    bool        `json:"received"`
	SNRDB       float64     `json:"snr_db,omitempty"`
	Programs    []TVProgram `json:"programs"`
	Packets     int         `json:"packets"`
	Damaged     int         `json:"packets_damaged"`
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
