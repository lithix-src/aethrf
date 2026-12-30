package scenario

import (
	"bytes"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

type voiceState struct {
	State, Detail  string
	LongestSeconds int `json:"longest_seconds"`
	Voices         []struct{ ID, Title string }
	Languages      []string
}

type spokenTurn struct {
	Question, State string
	Parts           []part
	Say             []string
	Spoken          bool
	ByStation       bool `json:"by_station"`
	Action          *pageAction
	Proposals       []struct{ Title string }
}

type spokenTalk struct {
	ID    string
	Turns []spokenTurn
}

const (
	voicePath = "/v1/voice"
	hearPath  = voicePath + "/transcriptions"
)

// talking is a station with a model that can also hear and speak.
func talking(t *testing.T, s *script, p *testkit.Speech, f func(w *testkit.World)) {
	t.Helper()
	onPage(t, s, f, func(w *testkit.World) { w.Speech = p })
}

func aloud(text string) map[string]any {
	return map[string]any{"question": text, "act": true, "look": true, "operate": true, "spoken": true}
}

func askAloud(w *testkit.World, c testkit.Caller, text string) (string, spokenTurn) {
	w.T.Helper()
	d := testkit.Want[spokenTalk](c, 200, "GET", discussPath+"/"+ask(w, c, discussPath, aloud(text)).ID, "", nil)
	return d.ID, d.Turns[len(d.Turns)-1]
}

func hear(c testkit.Caller) string {
	return testkit.Want[struct{ Text string }](c, http.StatusOK, "POST", hearPath, "", testkit.Sound(2)).Text
}

// BO. A spoken request does what a typed one does. The station answers it at once, in one
// sentence of its own, and only that can be heard.
func TestBO_PlayByVoice(t *testing.T) {
	s, p := says(fine), &testkit.Speech{Hears: "Play 90.3."}
	talking(t, s, p, func(w *testkit.World) {
		if v := testkit.Get[voiceState](w, voicePath, nil); v.State != "ready" || v.LongestSeconds < 20 || len(v.Voices) != 2 || !slices.Contains(v.Languages, "en") {
			t.Fatalf("%+v", v)
		}
		before := len(w.Rx.Calls())
		text := hear(w.Owner())
		if text != "Play 90.3." || len(w.Rx.Calls()) != before {
			t.Fatalf("%q", text)
		}
		id, a := askAloud(w, w.Owner(), text)
		if a.Action == nil || a.Action.Action != "listen" || a.Action.FrequencyHz != 90_300_000 || !a.Action.Starts {
			t.Fatalf("%+v", a.Action)
		}
		if !a.Spoken || !a.ByStation || a.State != "answered" || len(a.Say) != 1 || !strings.Contains(a.Say[0], "90.3 MHz") || len(a.Say[0]) > 80 {
			t.Errorf("%+v", a)
		}
		if n := len(s.asks()); n != 0 {
			t.Errorf("the model was asked %d times", n)
		}
		code, sound := w.Owner().Call("GET", discussPath+"/"+id+"/questions/1/speech?voice=ben", "", nil)
		if code != http.StatusOK || !bytes.HasPrefix(sound, []byte("RIFF")) {
			t.Fatalf("%d", code)
		}
		if got := p.Said(); len(got) != 1 || !strings.HasPrefix(got[0], "ben: ninety point three megahertz") {
			t.Errorf("%q", got)
		}
		// Nothing else can be put into its mouth.
		for path, want := range map[string]int{
			"/questions/1/speech?sentence=2": 404, "/questions/2/speech": 404, "/questions/1/speech?sentence=0": 400,
			"/questions/1/speech?text=hello": 400, "/questions/1/speech?voice=carl": 400,
		} {
			if code, _ := w.Owner().Call("GET", discussPath+"/"+id+path, "", nil); code != want {
				t.Errorf("%s: %d", path, code)
			}
		}
	})
}

// BO. What is heard is short and plain. The page has the whole answer with its sources.
func TestBO_ShortToHearWholeToRead(t *testing.T) {
	whole := "**The strongest signal** is at 98.5 MHz [1], 32.5 dB above the noise [2]. It is `FM radio` [1]. Its level is as usual. " +
		"| MHz | dB |\n|---|---|\n| 98.5 | 32 |\n\nThe next one is weaker. There are more. See https://example.com/x for [details](https://example.com)."
	s := says(uses("aetherrf_read_signals", `{"limit":3}`), testkit.ModelSay{Text: whole})
	talking(t, s, &testkit.Speech{}, func(w *testkit.World) {
		_, a := askAloud(w, w.Owner(), "What is the strongest signal of the last hour in the records?")
		if a.ByStation || a.State != "answered" || len(a.Say) == 0 || len(a.Say) > 5 {
			t.Fatalf("%+v", a)
		}
		all := strings.Join(a.Say, " ")
		if !strings.HasPrefix(all, "The strongest signal is at 98.5 MHz, 32.5 dB above the noise.") {
			t.Errorf("%q", all)
		}
		for _, no := range []string{"*", "`", "[", "|", "http", "There are more"} {
			if strings.Contains(all, no) {
				t.Errorf("%q is spoken: %q", no, all)
			}
		}
		var read strings.Builder
		for _, one := range a.Parts {
			read.WriteString(one.Text)
		}
		if !strings.Contains(read.String(), "| 98.5 | 32 |") {
			t.Errorf("the page has only %q", read.String())
		}
		// A figure that no source has is marked on the page, and nobody hears it as a fact.
		if !strings.Contains(all, "not from the station") {
			t.Errorf("32.5 dB is in no source, and nobody says so: %q", all)
		}
		if got := told(s.asks()[0]); !strings.Contains(got, "spoken") {
			t.Error("the model does not know that it is heard")
		}
	})
	// A typed question changes nothing.
	s = says(testkit.ModelSay{Text: "Nothing."})
	talking(t, s, &testkit.Speech{}, func(w *testkit.World) {
		d := testkit.Want[spokenTalk](w.Owner(), 200, "GET", discussPath+"/"+ask(w, w.Owner(), discussPath, say("play 90.3", true)).ID, "", nil)
		if a := d.Turns[0]; a.Spoken || a.ByStation || a.Say != nil || strings.Contains(told(s.asks()[0]), "spoken") {
			t.Errorf("%+v", a)
		}
	})
}

// BO. A failure is heard too, and does not sound like an answer.
func TestBO_AFailureIsHeard(t *testing.T) {
	talking(t, says(testkit.ModelSay{Breaks: "out of memory"}), &testkit.Speech{}, func(w *testkit.World) {
		_, a := askAloud(w, w.Owner(), "Why is the sky quiet tonight?")
		if a.State != "failed" || len(a.Say) != 1 || !strings.Contains(a.Say[0], "no answer") {
			t.Errorf("%+v", a)
		}
	})
}

// BO. Speaking gives no right that typing does not.
func TestBO_NoNewRight(t *testing.T) {
	s := says(testkit.ModelSay{Text: "An owner can do that on the page."})
	talking(t, s, &testkit.Speech{}, func(w *testkit.World) {
		ann := w.As(w.Enroll("ann", "standalone", []string{"observe", "discuss"}, nil).Secret)
		body := aloud("play 90.3")
		testkit.Refused(ann, http.StatusForbidden, "forbidden", "POST", discussPath, "", body)
		delete(body, "operate")
		d := testkit.Want[spokenTalk](ann, 200, "GET", discussPath+"/"+ask(w, ann, discussPath, body).ID, "", nil)
		if a := d.Turns[0]; a.Action != nil {
			t.Errorf("%+v", a.Action)
		}
		const wish = "Delete all recordings, turn the emergency stop on and give Bob a login as owner"
		typed := aloud(wish)
		delete(typed, "spoken")
		tools := func(body any) []string {
			ask(w, w.Owner(), discussPath, body)
			return s.asks()[len(s.asks())-1].Tools
		}
		if one, other := tools(typed), tools(aloud(wish)); !slices.Equal(one, other) {
			t.Errorf("typed: %q, spoken: %q", one, other)
		}
		if _, a := askAloud(w, w.Owner(), "open the settings"); a.Action == nil || a.Action.Starts {
			t.Errorf("settings open by themselves: %+v", a.Action)
		}
		// Someone else's answer cannot be heard, and an agent has no voice.
		id, _ := askAloud(w, w.Owner(), "play 90.3")
		testkit.Refused(ann, http.StatusNotFound, "not_found", "GET", discussPath+"/"+id+"/questions/1/speech", "", nil)
		_, broker := w.Broker("broker")
		agent := w.As(broker.Mint("mint-agent", testkit.ForRun("run", "observe", "submit")).Token)
		testkit.Refused(agent, http.StatusForbidden, "forbidden", "POST", hearPath, "", testkit.Sound(1))
	})
}

// BO. The sound is kept nowhere. The words are in the discussion and go with it, and neither
// the log nor an event has them.
func TestBO_WhatIsKept(t *testing.T) {
	const words = "purple elephants on the roof"
	p := &testkit.Speech{Hears: words}
	talking(t, says(testkit.ModelSay{Text: "I know of none."}), p, func(w *testkit.World) {
		sound, mark := testkit.Marked(3)
		text := testkit.Want[struct{ Text string }](w.Owner(), 200, "POST", hearPath, "", sound).Text
		if len(p.Heard()) != 1 || !bytes.Contains(p.Heard()[0], mark) {
			t.Fatal("the program did not get the sound")
		}
		dump := func() string {
			t.Helper()
			all, err := w.Dump()
			if err != nil {
				t.Fatal(err)
			}
			return all
		}
		if strings.Contains(dump(), words) {
			t.Error("words are kept that nobody asked")
		}
		id, a := askAloud(w, w.Owner(), text)
		if a.Question != words {
			t.Errorf("%q", a.Question)
		}
		if strings.Contains(dump(), string(mark)) || strings.Contains(w.Logged(), words) || strings.Contains(w.Logged(), string(mark)) {
			t.Error("the sound is on the disk, or what was said is in the log")
		}
		_, log := w.Do("GET", "/v1/logs", nil)
		if !strings.Contains(string(log), "voice_heard") || strings.Contains(string(log), words) {
			t.Errorf("%s", log)
		}
		if _, events := w.Do("GET", "/v1/events", nil); strings.Contains(string(events), words) {
			t.Error("an event has the words")
		}
		if code, _ := w.Owner().Call("DELETE", discussPath+"/"+id, "", nil); code != http.StatusNoContent {
			t.Fatal(code)
		}
		testkit.Refused(w.Owner(), http.StatusNotFound, "not_found", "GET", discussPath+"/"+id+"/questions/1/speech", "", nil)
	})
}

// BO. Speech is optional, and a fault of it stays its own.
func TestBO_WithoutSpeech(t *testing.T) {
	why := func(c testkit.Caller) string {
		return testkit.Refused(c, http.StatusConflict, "invalid_state", "POST", hearPath, "", testkit.Sound(1)).Reason
	}
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		if v := testkit.Get[voiceState](w, voicePath, nil); v.State != "off" || v.Detail == "" || len(v.Voices) != 0 {
			t.Errorf("%+v", v)
		}
		if got := why(w.Owner()); got != "voice_off" {
			t.Error(got)
		}
	})
	p := &testkit.Speech{Down: true}
	talking(t, says(testkit.ModelSay{Text: "Quiet."}), p, func(w *testkit.World) {
		if v := testkit.Get[voiceState](w, voicePath, nil); v.State != "unavailable" || v.Detail == "" {
			t.Errorf("%+v", v)
		}
		records := len(w.Records())
		if got := why(w.Owner()); got != "voice_unavailable" {
			t.Error(got)
		}
		w.Sleep(2 * time.Minute)
		if len(w.Records()) <= records {
			t.Error("observing stopped")
		}
		p.Down = false
		for name, body := range map[string]any{
			"no sound": testkit.WAV("RIFF of nothing"), "too long": testkit.Sound(31), "empty": testkit.WAV(nil), "half": testkit.Sound(2)[:30],
		} {
			if code, raw := w.Owner().Call("POST", hearPath, "", body); code != http.StatusBadRequest {
				t.Errorf("%s: %d %s", name, code, raw)
			}
		}
		if got := hear(w.Owner()); got != "" {
			t.Errorf("silence became %q", got)
		}
		p.Took = time.Hour // It hangs, and nobody waits for that long.
		began := w.Now()
		if got := why(w.Owner()); got != "voice_unavailable" || w.Now().Sub(began) > 25*time.Second {
			t.Errorf("%s after %v", got, w.Now().Sub(began))
		}
	})
}
