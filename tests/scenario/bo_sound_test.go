package scenario

import (
	"net/http"
	"slices"
	"testing"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const samplePath = "/v1/voice/sample"

type sound struct {
	Voice        string
	Speed, Pitch int
}

func usualSound(w *testkit.World) sound {
	return testkit.Get[struct{ Usual sound }](w, voicePath, nil).Usual
}

func soundsLike(voice string, speed, pitch int) map[string]any {
	return map[string]any{"advanced_rf_controls": false, "agent_voice": map[string]any{"voice": voice, "speed": speed, "pitch": pitch}}
}

// BO. Everyone can hear a voice before choosing it, and the owner chooses for all who did not.
func TestBO_HowItSounds(t *testing.T) {
	p := &testkit.Speech{}
	talking(t, says(fine), p, func(w *testkit.World) {
		hears := func(query, want string) {
			t.Helper()
			before := len(p.Said())
			code, raw := w.Owner().Call("GET", samplePath+query, "", nil)
			if said := p.Said()[before:]; code != 200 || string(raw[:4]) != "RIFF" || !slices.Equal(said, []string{want}) {
				t.Errorf("%s: %d, %q", query, code, said)
			}
		}
		const hello = ": Hello, I am Maxwell. ninety point three megahertz is on the air."
		hears("", "anna"+hello)
		hears("?voice=ben&speed=120&pitch=90", "ben 120/90"+hello)
		for _, no := range []string{"?voice=carl", "?speed=300", "?pitch=0", "?speed=fast", "?text=hello"} {
			w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "GET", samplePath+no, "", nil)
		}
		observer := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		observer.Refused(403, "forbidden", "GET", samplePath, "", nil)

		if got := usualSound(w); got != (sound{"anna", 100, 100}) {
			t.Errorf("at first %+v", got)
		}
		testkit.Want[any](w.Owner(), 200, "PUT", uiPath, "", soundsLike("ben", 130, 85))
		if got := usualSound(w); got != (sound{"ben", 130, 85}) {
			t.Errorf("then %+v", got)
		}
		hears("", "ben 130/85"+hello)
		hears("?voice=anna&speed=100&pitch=100", "anna"+hello)

		// Another setting is changed, and it stays, also after a restart.
		testkit.Want[any](w.Owner(), 200, "PUT", uiPath, "", called("Ada"))
		w.Stop()
		w.Start()
		if got := usualSound(w); got != (sound{"ben", 130, 85}) {
			t.Errorf("after a restart %+v", got)
		}
		for _, no := range []map[string]any{soundsLike("", 100, 100), soundsLike("ben", 10, 100), soundsLike("ben", 100, 200)} {
			w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "PUT", uiPath, "", no)
		}
		observer.Refused(403, "forbidden", "PUT", uiPath, "", soundsLike("anna", 100, 100))

		// An answer is spoken that way too.
		before := len(p.Said())
		id, _ := askAloud(w, w.Owner(), "play 90.3")
		w.Owner().Call("GET", discussPath+"/"+id+"/questions/1/speech", "", nil)
		if said := p.Said()[before:]; len(said) != 1 || said[0][:11] != "ben 130/85:" {
			t.Errorf("%q", said)
		}

		// The program of another version may not have that voice. It still speaks.
		w.Stop()
		w.Cfg.UI = config.UI{AgentVoice: config.AgentVoice{Voice: "gone", Speed: 90}}
		w.Start()
		if got := usualSound(w); got != (sound{"anna", 90, 100}) {
			t.Errorf("without that voice %+v", got)
		}
	})
}
