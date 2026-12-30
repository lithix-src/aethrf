package discuss

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/page"
	"github.com/lithix-src/aetherrf/internal/visual"
)

// OnPage is what the person who asks has in front of them: names and IDs, and never a text. What they
// stand for, the station says itself.
type OnPage struct {
	Screen        string   `json:"screen,omitempty"`
	Visual        string   `json:"visual,omitempty"`
	FrequencyHz   int64    `json:"frequency_hz,omitempty"`
	ObservationID string   `json:"observation_id,omitempty"`
	ProfileID     string   `json:"profile_id,omitempty"`
	Kind          string   `json:"kind,omitempty"`
	Panels        bool     `json:"panels,omitempty"`
	Playing       *Playing `json:"playing,omitempty"`
}

// Playing is what is in the player of a page.
type Playing struct {
	Player        string `json:"player"`
	State         string `json:"state"`
	Live          bool   `json:"live,omitempty"`
	Recording     bool   `json:"recording,omitempty"`
	FrequencyHz   int64  `json:"frequency_hz,omitempty"`
	ObservationID string `json:"observation_id,omitempty"`
}

var anID = regexp.MustCompile(`^[a-z]+_[A-Za-z0-9]{1,70}$`)

// Check refuses whatever is no name or ID, so that no page can put words into a question.
func (p *OnPage) Check() error {
	if p == nil {
		return nil
	}
	frequency := func(hz int64) bool { return hz == 0 || hz >= 1_000_000 && hz <= 6_000_000_000 }
	id := func(s string) bool { return s == "" || anID.MatchString(s) }
	_, screen := page.Of(p.Screen)
	_, shown := visual.Of(visual.Name(p.Visual))
	switch {
	case p.Screen != "" && !screen:
		return errors.New("page.screen is no screen of the page")
	case p.Visual != "" && !shown:
		return errors.New("page.visual is no visual")
	case p.Kind != "" && readers[p.Kind] == "":
		return errors.New("page.kind must be aircraft, ships, devices or pictures")
	case !frequency(p.FrequencyHz) || p.Playing != nil && !frequency(p.Playing.FrequencyHz):
		return errors.New("page.frequency_hz must be from 1 MHz to 6 GHz")
	case !id(p.ObservationID) || p.Playing != nil && !id(p.Playing.ObservationID):
		return errors.New("page.observation_id is no ID of a record")
	case p.Playing != nil && playing[p.Playing.Player] == "":
		return errors.New("page.playing.player must be audio or video")
	case p.Playing != nil && p.Playing.State != "playing" && p.Playing.State != "paused":
		return errors.New("page.playing.state must be playing or paused")
	}
	return nil
}

// at is the frequency that “this” is about on the page, or 0. What is heard comes before what is seen.
func (p *OnPage) at() int64 {
	switch {
	case p == nil:
		return 0
	case p.Playing != nil && p.Playing.FrequencyHz > 0:
		return p.Playing.FrequencyHz
	}
	return p.FrequencyHz
}

// playing is the station that can be heard or watched now, or was the last one that somebody named.
func (w *writer) playing() int64 {
	if p := w.one.page; p != nil && p.Playing != nil && p.Playing.FrequencyHz > 0 {
		return channel(p.Playing.FrequencyHz)
	}
	return w.one.doc.named()
}

var thisOne = regexp.MustCompile(`(?i)\b(this|it|its)\b`)

// that is the station that “this” or “that” means. “That one” was talked about, and “this” is on the page.
func (w *writer) that(q string) int64 {
	seen := channel(w.one.page.at())
	if thisOne.MatchString(q) && seen > 0 {
		return seen
	}
	if said := w.one.doc.named(); said > 0 {
		return said
	}
	return seen
}

// inWords tells the model what is on the page.
func (p *OnPage) inWords() string {
	if p == nil {
		return ""
	}
	var out []string
	if s, ok := page.Of(p.Screen); ok {
		out = append(out, "They are on the screen "+s.Title+".")
	}
	if on := p.Playing; on != nil {
		what := map[string]string{"audio": "a recording of sound", "video": "a recording of television"}[on.Player]
		if on.FrequencyHz > 0 {
			what = station(on.FrequencyHz)
		}
		does := " plays"
		if on.State == "paused" {
			does = " is paused"
		}
		if on.Live {
			does += " live"
		}
		if on.Recording {
			does += ", and is being recorded"
		}
		out = append(out, strings.ToUpper(what[:1])+what[1:]+does+".")
	}
	if v, ok := visual.Of(visual.Name(p.Visual)); ok {
		shows := "They see the visual “" + v.Title + "”"
		if p.FrequencyHz > 0 {
			shows += " of " + mhz(p.FrequencyHz)
		}
		out = append(out, shows+". "+v.Shows)
	} else if p.FrequencyHz > 0 {
		out = append(out, mhz(p.FrequencyHz)+" is chosen.")
	}
	if p.Kind != "" {
		out = append(out, "It is about "+p.Kind+".")
	}
	if p.ObservationID != "" {
		out = append(out, "They look at the record "+p.ObservationID+".")
	}
	if p.Panels {
		out = append(out, "The panels of the dashboard are shown. aetherrf_describe_page with part now says which.")
	}
	if len(out) == 0 {
		return ""
	}
	return "\n\nOn the person's page now: " + strings.Join(out, " ") + " “This”, “it” and “here” mostly mean that. Answer questions about the page from this, and never say that you cannot see it. Its values are only in the sources."
}

var (
	aboutPage  = regexp.MustCompile(`(?i)\b(listening|hearing|watching|looking) (to|at)?|\b(playing|on (the |my |this )?(page|screen|dashboard|display))\b|\bwhat (is|are|does|do) (this|that|these|it)\b|\b(do|can|am|are) (i|we) (see|hear)\b|\bwhat('s|’s| is) (this|that|here|shown|on)\b`)
	aboutBoard = regexp.MustCompile(`(?i)\b(dashboard|panels?|page|layout)\b`)
)

// see looks up what the page points to, if the question is about that.
func (w *writer) see(ctx context.Context) error {
	p := w.one.page
	if p == nil || w.did != "" || w.one.doc.About != (About{}) || !aboutPage.MatchString(w.one.doc.last().Question) && !thisOne.MatchString(w.one.doc.last().Question) {
		return nil
	}
	record := p.ObservationID
	if record == "" && p.Playing != nil {
		record = p.Playing.ObservationID
	}
	for _, one := range []struct {
		tool  string
		name  string
		value any
		is    bool
	}{
		{"aetherrf_explain_frequency", "frequency_hz", p.at(), p.at() > 0},
		{"aetherrf_read_observations", "observation_id", record, record != ""},
		{"aetherrf_describe_page", "part", "now", p.Panels || aboutBoard.MatchString(w.one.doc.last().Question)},
	} {
		if !one.is {
			continue
		}
		raw := arguments(one.name, one.value)
		text, ok, err := w.lookUp(ctx, one.tool, raw)
		if err != nil {
			return err
		}
		if ok { // A record may be gone while its page is still open.
			w.did += w.add(one.tool, raw, text) + "\n\n"
		}
	}
	return nil
}

// kindHere is whose messages a question is about, only by its words.
func kindHere(q string) string {
	if fromSpace.MatchString(q) {
		return picturesKind
	}
	if kind := whose(q, 0); kind == bands.ReadAircraft || kind == bands.ReadShips || sensors.MatchString(q) {
		return kind
	}
	return ""
}
