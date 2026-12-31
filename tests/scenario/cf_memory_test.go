package scenario

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	memoryPath = "/v1/memory"
	notesPath  = "/v1/memory/notes"
	notesOf    = "asked you to remember"
	roof       = "the antenna is on the roof"
)

type note struct {
	ID, Text string
	Created  time.Time `json:"created_at"`
	Changed  time.Time `json:"changed_at"`
}

type memory struct {
	Notes       []note
	Most        int `json:"most_notes"`
	Discussions []struct {
		ID, Question string
		At           time.Time
	}
}

func (m memory) texts() (out []string) {
	for _, n := range m.Notes {
		out = append(out, n.Text)
	}
	return out
}

func memoryOf(c testkit.Caller) memory {
	return testkit.Want[memory](c, 200, "GET", memoryPath, "", nil)
}

func note1(c testkit.Caller, status int, text string) note {
	return testkit.Want[note](c, status, "POST", notesPath, "", map[string]any{"text": text})
}

type recalled struct {
	ID    string
	Turns []struct {
		State     string
		ByStation bool `json:"by_station"`
		Parts     []part
		Memory    *struct {
			Notes, Lately int
			Discussions   []string
			Did           string
			NoteID        string `json:"note_id"`
		}
	}
}

func (r recalled) said() string {
	return turn{Parts: r.Turns[len(r.Turns)-1].Parts}.text()
}

func withMemory(text string) map[string]any {
	return map[string]any{"question": text, "memory": true}
}

func askRecalling(w *testkit.World, c testkit.Caller, path, text string) recalled {
	w.T.Helper()
	return testkit.Want[recalled](c, 200, "GET", discussPath+"/"+ask(w, c, path, withMemory(text)).ID, "", nil)
}

func (s *script) newest() string {
	all := s.asks()
	return told(all[len(all)-1])
}

// CF. What a person asks it to remember is there in every new discussion, also after a power cut.
func TestCF_ItSurvivesAPowerCut(t *testing.T) {
	s := says(testkit.ModelSay{Text: "It is on the roof."})
	world(t, func(w *testkit.World) {
		m := &testkit.Model{Script: s.next}
		var id string
		connected(w, m, func(w *testkit.World) {
			w.Sleep(150 * time.Second)
			d := askRecalling(w, w.Owner(), discussPath, "Maxwell, please remember that "+roof+".")
			one := d.Turns[0]
			if len(s.asks()) != 0 || !one.ByStation || one.Memory == nil || one.Memory.Did != "kept" || !strings.Contains(d.said(), roof) {
				t.Fatalf("%+v, and the model was asked %d times", d, len(s.asks()))
			}
			if id = one.Memory.NoteID; !slices.Equal(memoryOf(w.Owner()).texts(), []string{roof}) || memoryOf(w.Owner()).Notes[0].ID != id {
				t.Errorf("%+v", memoryOf(w.Owner()))
			}
			w.PowerLoss()
			w.Start()
			got := askRecalling(w, w.Owner(), discussPath, "Where is the antenna?")
			if text := s.newest(); !strings.Contains(text, roof) || !strings.Contains(text, notesOf) || !strings.Contains(text, "no evidence") {
				t.Errorf("the model got %s", text)
			}
			if m := got.Turns[0].Memory; m == nil || m.Notes != 1 || m.Did != "" || m.Lately == 0 {
				t.Errorf("%+v", m)
			}
			// It is no source, so nothing in the answer can lead to it.
			all := testkit.Want[discussion](w.Owner(), 200, "GET", discussPath+"/"+got.ID, "", nil)
			for _, one := range all.Sources {
				text := testkit.Want[struct{ Text string }](w.Owner(), 200, "GET", fmt.Sprintf("%s/%s/sources/%d", discussPath, got.ID, one.Number), "", nil).Text
				if strings.Contains(text, roof) {
					t.Errorf("source %d has it", one.Number)
				}
			}
		})
	})
}

// CF. The words of a person decide, and questions are none.
func TestCF_WhatIsRemembered(t *testing.T) {
	s := says(testkit.ModelSay{Text: "The model answers."})
	discussing(t, s, func(w *testkit.World) {
		for text, want := range map[string]string{
			"Remember that " + roof:                                roof,
			"can you remember this: answer in short sentences?":    "answer in short sentences",
			"Don't forget that I like 98.5 FM":                     "I like 98.5 FM",
			"keep in mind that my balcony faces north, please":     "my balcony faces north",
			"The neighbor has a wireless doorbell, remember that.": "The neighbor has a wireless doorbell",
		} {
			d := askRecalling(w, w.Owner(), discussPath, text)
			if got := memoryOf(w.Owner()).texts(); d.Turns[0].Memory.Did != "kept" || len(got) != 1 || got[0] != want {
				t.Errorf("%s: %q, %+v", text, got, d.Turns[0].Memory)
			}
			testkit.Want[struct{}](w.Owner(), 204, "DELETE", notesPath, "", nil)
		}
		for _, text := range []string{"Do you remember the signal at 433 MHz?", "What did I ask you to remember about 98.5?", "Remember when we heard a ship?", "How long does the station remember records?"} {
			if d := askRecalling(w, w.Owner(), discussPath, text); d.Turns[0].ByStation || len(memoryOf(w.Owner()).Notes) != 0 {
				t.Errorf("%s: %+v", text, d.Turns[0])
			}
		}
		before := len(s.asks())
		for _, text := range []string{"Remember that", "remember that we are at 51.4779, -0.0015", "remember that the key is 0123456789abcdef", "remember that " + strings.Repeat("long ", 80)} {
			d := askRecalling(w, w.Owner(), discussPath, text)
			if one := d.Turns[0]; one.Memory.Did != "nothing" || !one.ByStation || len(memoryOf(w.Owner()).Notes) != 0 {
				t.Errorf("%s: %+v", text, one)
			}
		}
		if n := len(s.asks()); n != before {
			t.Error("the model was asked")
		}
	})
}

// CF. Only the note that fits is deleted, and then no model gets it again.
func TestCF_Forgetting(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Fine."})
	discussing(t, s, func(w *testkit.World) {
		first := askRecalling(w, w.Owner(), discussPath, "Remember that "+roof)
		again := discussPath + "/" + first.ID + "/questions"
		note1(w.Owner(), 201, "The antenna cable is 5 m long")
		note1(w.Owner(), 201, "I like jazz")
		for _, text := range []string{"forget the antenna", "forget about my bicycle", "forget everything"} {
			if d := askRecalling(w, w.Owner(), again, text); d.Turns[len(d.Turns)-1].Memory.Did != "nothing" || len(memoryOf(w.Owner()).Notes) != 3 {
				t.Errorf("%s: %+v", text, d.said())
			}
		}
		d := askRecalling(w, w.Owner(), again, "Forget that the antenna is on the roof.")
		if d.Turns[len(d.Turns)-1].Memory.Did != "forgot" || slices.Contains(memoryOf(w.Owner()).texts(), roof) || len(memoryOf(w.Owner()).Notes) != 2 {
			t.Fatalf("%s: %+v", d.said(), memoryOf(w.Owner()))
		}
		// Neither in this discussion nor in the next one, although it was said here.
		for _, path := range []string{again, discussPath} {
			askRecalling(w, w.Owner(), path, "What do you know about me?")
			if text := s.newest(); strings.Contains(text, "on the roof") || !strings.Contains(text, "I like jazz") {
				t.Errorf("the model got %s", text)
			}
		}
		if n := len(s.asks()); n != 2 {
			t.Errorf("the model was asked %d times", n)
		}
		d = askRecalling(w, w.Owner(), discussPath, "What do you remember?")
		if d.Turns[0].Memory.Did != "told" || !strings.Contains(d.said(), "I like jazz") || strings.Contains(d.said(), "roof") || len(s.asks()) != 2 {
			t.Errorf("%+v", d)
		}
	})
}

// CF. It can be read, corrected and deleted, and the same twice is one.
func TestCF_NotesOverTheAPI(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Fine."}), func(w *testkit.World) {
		c := w.Owner()
		one := note1(c, 201, "  The antenna\n is on the roof ")
		if one.Text != "The antenna is on the roof" || note1(c, 200, "the antenna is on the roof").ID != one.ID {
			t.Errorf("%+v", one)
		}
		w.Sleep(time.Minute)
		two := testkit.Want[note](c, 200, "PUT", notesPath+"/"+one.ID, "", map[string]any{"text": "The antenna is in the attic"})
		if two.ID != one.ID || !two.Changed.After(one.Changed) || !two.Created.Equal(one.Created) {
			t.Errorf("%+v", two)
		}
		for _, bad := range []any{map[string]any{}, map[string]any{"text": " "}, map[string]any{"text": strings.Repeat("a", 301)}, map[string]any{"text": "at 51.4779, -0.0015"},
			map[string]any{"text": "code 0123456789abcdef"}, map[string]any{"text": "a", "client_id": "x"}} {
			c.Refused(400, "invalid_parameter", "POST", notesPath, "", bad)
			c.Refused(400, "invalid_parameter", "PUT", notesPath+"/"+one.ID, "", bad)
		}
		c.Refused(404, "not_found", "PUT", notesPath+"/nope", "", map[string]any{"text": "a"})
		c.Refused(404, "not_found", "DELETE", notesPath+"/nope", "", nil)
		most := memoryOf(c).Most
		for n := 1; n < most; n++ {
			note1(c, 201, fmt.Sprintf("Thing %d", n))
		}
		c.Refused(409, "invalid_state", "POST", notesPath, "", map[string]any{"text": "One too many"})
		testkit.Want[struct{}](c, 204, "DELETE", notesPath+"/"+one.ID, "", nil)
		if got := memoryOf(c); len(got.Notes) != most-1 || slices.Contains(got.texts(), two.Text) {
			t.Errorf("%d notes", len(got.Notes))
		}
		for _, e := range w.Events() {
			if strings.Contains(string(e.Data), "Thing") || strings.HasPrefix(e.Type, "memory") || strings.HasPrefix(e.Type, "note") {
				t.Errorf("an event tells it: %+v", e)
			}
		}
		if strings.Contains(w.Logged(), "attic") {
			t.Error("the log has it")
		}
	})
}

// CF. Each login has its own. Those of owners share one.
func TestCF_WhoseMemoryItIs(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Fine."})
	discussing(t, s, func(w *testkit.World) {
		phone := w.As(w.Enroll("phone", "owner", nil, nil).Secret)
		guest := w.Enroll("guest", "standalone", []string{"observe", "discuss"}, nil)
		other := w.As(guest.Secret)
		note1(phone, 201, "I like jazz")
		note1(other, 201, "I like opera")
		ask(w, phone, discussPath, question("What did the phone hear?", nil))
		ask(w, other, discussPath, question("What did the guest hear?", nil))

		if got := memoryOf(w.Owner()); !slices.Equal(got.texts(), []string{"I like jazz"}) || len(got.Discussions) != 1 || got.Discussions[0].Question != "What did the phone hear?" {
			t.Errorf("the owner's: %+v", got)
		}
		if got := memoryOf(other); !slices.Equal(got.texts(), []string{"I like opera"}) || len(got.Discussions) != 1 {
			t.Errorf("the guest's: %+v", got)
		}
		askRecalling(w, w.Owner(), discussPath, "What did we talk about earlier?")
		if text := s.newest(); !strings.Contains(text, "jazz") || strings.Contains(text, "opera") || strings.Contains(text, "guest hear") {
			t.Errorf("the owner's model got %s", text)
		}
		w.Owner().Refused(404, "not_found", "DELETE", notesPath+"/"+memoryOf(other).Notes[0].ID, "", nil)
		testkit.Want[testkit.Client](w.Owner(), http.StatusOK, "POST", "/v1/admin/clients/"+guest.ID+"/revoke", "", nil)
		if err := w.SQL(`CREATE TEMP TABLE left_over (n INTEGER CHECK (n = 0)); INSERT INTO left_over SELECT COUNT(*) FROM notes WHERE text LIKE '%opera%'`); err != nil {
			t.Error("the note of a login that is over is still there")
		}
	})
}

// CF. Whoever does not ask for it gets none of it, and nothing is kept.
func TestCF_OnlyWhoAsksForIt(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Fine."})
	discussing(t, s, func(w *testkit.World) {
		note1(w.Owner(), 201, roof)
		d := ask(w, w.Owner(), discussPath, question("Remember that I like jazz", nil))
		one := testkit.Want[recalled](w.Owner(), 200, "GET", discussPath+"/"+d.ID, "", nil).Turns[0]
		if one.Memory != nil || one.ByStation || strings.Contains(s.newest(), roof) || len(memoryOf(w.Owner()).Notes) != 1 {
			t.Errorf("%+v", one)
		}
	})
}
