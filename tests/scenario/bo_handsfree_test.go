package scenario

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type overheard struct {
	Text  string
	Woken *bool
}

func overhears(c testkit.Caller, wake string) overheard {
	return testkit.Want[overheard](c, http.StatusOK, "POST", hearPath+"?wake="+wake, "", testkit.Sound(2))
}

// BO. A page that listens all the time gets only what follows the wake word. Of what people say
// to each other, neither the answer nor the log has a word, nor that something was said.
func TestBO_OnlyAfterTheWakeWord(t *testing.T) {
	p := &testkit.Speech{}
	talking(t, says(fine), p, func(w *testkit.World) {
		v := testkit.Get[struct {
			WakeWords []struct{ ID, Title string } `json:"wake_words"`
		}](w, voicePath, nil)
		if len(v.WakeWords) != 3 || v.WakeWords[1].ID != "okay_radio" || v.WakeWords[1].Title != "Okay radio" {
			t.Errorf("%+v", v)
		}
		for heard, want := range map[string]string{
			"Ok radio play ninety point three.":                             "play 90.3.",
			"Okay, radio, what is on the air?":                              "what is on the air?",
			"Um, OK radio. Show me the planes.":                             "Show me the planes.",
			"Okay radio.":                                                   "",
			"Okay radio what is on the air, okay radio what is on the air.": "what is on the air",
		} {
			p.Hears = heard
			if got := overhears(w.Owner(), "okay_radio"); got.Woken == nil || !*got.Woken || got.Text != want {
				t.Errorf("%q became %+v", heard, got)
			}
		}
		before := strings.Count(w.Logged(), "voice_heard")
		for _, heard := range []string{"The purple elephants said okay radio is dead.", "Radio okay.", "Okay.", "Computer play 90.3", "", "Okay radiology is my thing"} {
			p.Hears = heard
			if got := overhears(w.Owner(), "okay_radio"); got.Woken == nil || *got.Woken || got.Text != "" {
				t.Errorf("%q became %+v", heard, got)
			}
		}
		if log := w.Logged(); strings.Contains(log, "elephants") || strings.Count(log, "voice_heard") != before {
			t.Error("the log knows of a talk that nobody meant for the station")
		}
		p.Hears = "Computer, stop."
		if got := overhears(w.Owner(), "computer"); got.Text != "stop." {
			t.Errorf("%+v", got)
		}
		w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "POST", hearPath+"?wake=elephant", "", testkit.Sound(1))
		if got := testkit.Want[overheard](w.Owner(), http.StatusOK, "POST", hearPath, "", testkit.Sound(2)); got.Woken != nil || got.Text != "Computer, stop." {
			t.Errorf("without a wake word: %+v", got)
		}
	})
}

// BO. The summary of a view can be heard if whoever arranged it asked for that. It is the station's
// own, and stops being available with the view.
func TestBO_AViewIsReadAloud(t *testing.T) {
	const path = dashPath + "/speech"
	p := &testkit.Speech{}
	type said struct{ View *struct{ Say []string } }
	talking(t, says(fine), p, func(w *testkit.World) {
		silent := arrange(w.Owner(), panels(panel("geo_map"))).View
		if got := testkit.Get[said](w, dashPath, nil); got.View.Say != nil {
			t.Errorf("%q", got.View.Say)
		}
		w.Owner().Refused(http.StatusNotFound, "not_found", "GET", path+"?view="+silent.ID, "", nil)

		body := panels(panel("situation_board"))
		body["speak_summary"] = true
		v := arrange(w.Owner(), body).View
		say := testkit.Get[said](w, dashPath, nil).View.Say
		if len(say) == 0 || strings.Join(say, " ") != v.Summary {
			t.Fatalf("%q of %q", say, v.Summary)
		}
		for i := range say {
			if code, _ := w.Owner().Call("GET", path+"?voice=ben&view="+v.ID+"&sentence="+string(rune('1'+i)), "", nil); code != http.StatusOK {
				t.Fatalf("sentence %d: %d", i+1, code)
			}
		}
		if got := p.Said(); len(got) != len(say) || !slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "ben: ") }) {
			t.Errorf("%q", got)
		}
		w.Owner().Refused(http.StatusNotFound, "not_found", "GET", path+"?sentence=10&view="+v.ID, "", nil)
		w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "GET", path, "", nil)
		w.Owner().Refused(http.StatusBadRequest, "invalid_parameter", "GET", path+"?text=hello&view="+v.ID, "", nil)
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		reader.Refused(http.StatusForbidden, "forbidden", "GET", path+"?view="+v.ID, "", nil)

		arrange(w.Owner(), panels(panel("geo_map")))
		w.Owner().Refused(http.StatusNotFound, "not_found", "GET", path+"?view="+v.ID, "", nil)
	})
}
