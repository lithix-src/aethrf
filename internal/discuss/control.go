package discuss

import (
	"regexp"
	"slices"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/page"
)

const (
	aBit     = `(?:(?:a|just a)\s+(?:bit|little|little bit)\s+|much\s+)?`
	theSound = `(?:it|this|that|the\s+(?:volume|sound|radio|music|tv|audio|station)|volume)`
)

// steering are the words for what plays already. Each has to be the whole request, because “turn it up”
// is one, and “what turned it up at noon?” is not.
var steering = []struct {
	control string
	words   *regexp.Regexp
}{
	{"unmute", regexp.MustCompile(politely + `(?:unmute(?:\s+` + theSound + `)?|(?:turn\s+)?(?:the\s+)?sound\s+(?:back\s+)?on|turn\s+on\s+the\s+sound)` + theEnd)},
	{"mute", regexp.MustCompile(politely + `(?:(?:mute|silence)(?:\s+` + theSound + `)?|(?:turn\s+)?(?:the\s+)?sound\s+off|turn\s+off\s+the\s+sound)` + theEnd)},
	{"louder", regexp.MustCompile(politely + `(?:(?:make\s+(?:it|this|that)\s+)?` + aBit + `louder|(?:turn|crank)\s+` + theSound + `\s+up|turn\s+up\s+` + theSound + `|volume\s+up|(?:raise|increase)\s+the\s+volume)(?:\s+a\s+(?:bit|little))?` + theEnd)},
	{"quieter", regexp.MustCompile(politely + `(?:(?:make\s+(?:it|this|that)\s+)?` + aBit + `(?:quieter|softer|less\s+loud)|turn\s+` + theSound + `\s+down|turn\s+down\s+` + theSound + `|volume\s+down|(?:lower|reduce|decrease)\s+the\s+volume)(?:\s+a\s+(?:bit|little))?` + theEnd)},
	{"volume", regexp.MustCompile(politely + `(?:(?:set|put|turn|change|bring)\s+)?(?:the\s+)?volume\s+(?:up\s+to\s+|down\s+to\s+|to\s+|at\s+)?(\d{1,3})\s*(?:%|percent)?` + theEnd)},
	{"pause", regexp.MustCompile(politely + `pause(?:\s+` + theSound + `|\s+the\s+(?:video|recording|picture))?` + theEnd)},
	{"play", regexp.MustCompile(politely + `(?:resume|unpause|play|continue\s+playing|(?:play|go)\s+on)(?:\s+` + theSound + `|\s+the\s+(?:video|recording))?` + theEnd)},
	{"full_screen", regexp.MustCompile(politely + `(?:(?:go|make\s+(?:it|this)|show\s+(?:it|this)(?:\s+in)?|in|put\s+(?:it|this)\s+(?:in|on))\s+)?(?:the\s+)?(?:full[\s-]?screen|fill\s+the\s+screen)` + theEnd)},
	{"stop_recording", regexp.MustCompile(politely + `(?:stop|end|finish)\s+(?:the\s+)?recording(?:\s+(?:it|this|that))?` + theEnd)},
	{"start_recording", regexp.MustCompile(politely + `(?:record|start\s+recording|keep\s+recording)(?:\s+` + theSound + `|\s+what(?:\s+is|’s|'s)\s+playing)?` + theEnd)},
}

// steered is what a question asks of what plays already, or nothing.
func steered(q string) (control string, volume *int) {
	if aQuestion.MatchString(q) || declined.MatchString(q) {
		return "", nil
	}
	for _, s := range steering {
		m := s.words.FindStringSubmatch(q)
		if m == nil {
			continue
		}
		if s.control == "volume" {
			for _, one := range slices.Backward(m) {
				if n, err := strconv.Atoi(one); err == nil {
					return s.control, &n
				}
			}
		}
		return s.control, nil
	}
	return "", nil
}

// steer makes the action for it, or says why there is nothing that it could be about.
func (w *writer) steer(control string, volume *int) (*Action, string) {
	if !slices.Contains(page.Controls, control) {
		return nil, "There is no such control."
	}
	var on *Playing
	if w.one.page != nil {
		on = w.one.page.Playing
	}
	title := map[string]string{
		"play": "Go on playing", "pause": "Pause", "mute": "Sound off", "unmute": "Sound on", "louder": "Louder", "quieter": "Quieter",
		"full_screen": "Full screen", "start_recording": "Record", "stop_recording": "Stop recording",
	}[control]
	switch {
	case on == nil:
		return nil, "Nothing plays on this page. Ask what they want to hear or watch."
	case control == "full_screen" && on.Player != "video":
		return nil, "Only a picture can fill the screen, and what plays is sound."
	case (control == "start_recording" || control == "stop_recording") && !on.Live:
		return nil, "What plays is a recording already. Only something live can be recorded."
	case control == "stop_recording" && !on.Recording:
		return nil, "Nothing is being recorded now."
	case control == "volume" && (volume == nil || *volume < 0 || *volume > 100):
		return nil, "The volume goes from 0 to 100 percent."
	case control == "volume":
		title = "Volume " + strconv.Itoa(*volume) + " percent"
	default:
		volume = nil
	}
	return &Action{Action: actControl, Title: title, Starts: true, Control: control, Volume: volume}, ""
}
