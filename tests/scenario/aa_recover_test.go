package scenario

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AA. A model that ends without an answer is asked again: first as before, and then without
// tools. The person gets the answer, and nothing about it.
func TestAA_AModelThatSaysNothingIsAskedAgain(t *testing.T) {
	quietly := testkit.ModelSay{Thought: "The user wants the strongest signal. I know enough."}
	for name, c := range map[string]struct {
		first []testkit.ModelSay
		tools bool // Offered with the last request.
	}{
		"once":            {[]testkit.ModelSay{quietly}, true},
		"twice":           {[]testkit.ModelSay{quietly, {}}, false},
		"at its limit":    {[]testkit.ModelSay{{Thought: "Hmm, but", Cut: true}}, false},
		"only its marks":  {[]testkit.ModelSay{{Text: "<think>I know enough.</think>"}}, true},
		"after a look-up": {[]testkit.ModelSay{uses("aetherrf_read_bands", `{}`), quietly}, true},
	} {
		t.Run(name, func(t *testing.T) {
			s := says(append(c.first, testkit.ModelSay{Text: "It is an **FM station** [2]."})...)
			discussing(t, s, func(w *testkit.World) {
				d := ask(w, w.Owner(), discussPath, question("What is strongest?", nil))
				if d.State != "answered" || d.last().text() != "It is an FM station [2]." || !d.last().has("source", "[2]") {
					t.Fatalf("%+v", d.last())
				}
				asks := s.asks()
				last := asks[len(asks)-1]
				if len(asks) != len(c.first)+1 || !strings.Contains(last.Last(), "without writing anything") || (len(last.Tools) > 0) != c.tools {
					t.Errorf("%d requests, the last with %d tools: %s", len(asks), len(last.Tools), last.Last())
				}
			})
		})
	}
}

// AA. If it never answers, the reason is the real one, and there is an end.
func TestAA_NoAnswerSaysWhy(t *testing.T) {
	for want, say := range map[string]testkit.ModelSay{
		"only thought":     {Thought: "I know enough."},
		"all 3000 tokens":  {Thought: "Hmm, but", Cut: true},
		"without writing ": {},
	} {
		s := says(say)
		discussing(t, s, func(w *testkit.World) {
			d := ask(w, w.Owner(), discussPath, question("What is strongest?", nil))
			if a := d.last(); a.State != "failed" || a.Reason != "no_text" || !strings.Contains(a.Detail, want) || a.Advice == "" || strings.Contains(a.text(), "know enough") {
				t.Errorf("%+v", a)
			}
			if n := len(s.asks()); n > 3 {
				t.Errorf("asked %d times", n)
			}
		})
	}
}

// AA. Ollama is asked to leave the thinking out before the station gives up, and gets back
// what the model thought before it used a tool.
func TestAA_WithoutThinkingAtLast(t *testing.T) {
	s := says(testkit.ModelSay{Thought: "I look it up.", Uses: []testkit.ModelUse{{Tool: "aetherrf_read_bands", Arguments: `{}`}}},
		testkit.ModelSay{Thought: "Done."}, testkit.ModelSay{Thought: "Done."}, testkit.ModelSay{Text: "It is a station."})
	m := &testkit.Model{Script: s.next, Kind: "ollama"}
	withModel(t, m, func(c *config.Connection) { c.Model = testkit.GoodModel }, func(w *testkit.World) {
		w.Sleep(time.Minute)
		if d := ask(w, w.Owner(), discussPath, question("What is strongest?", nil)); d.State != "answered" {
			t.Fatalf("%+v", d.last())
		}
		asks := s.asks()
		if len(asks) != 4 || asks[2].Direct || !asks[3].Direct {
			t.Errorf("%d requests", len(asks))
		}
		if calls := m.Calls(); !strings.Contains(calls[len(calls)-1].Body, `"thinking":"I look it up."`) {
			t.Error("the model does not get its own thoughts back")
		}
	})
}

// AA. The model gets times as the person reads them, and the person's place stays out of the
// answer.
func TestAA_TimesAreThoseOfThePerson(t *testing.T) {
	s := says(testkit.ModelSay{Text: "It was then."})
	discussing(t, s, func(w *testkit.World) {
		body := question("When was the last scan?", nil)
		body["time_zone"] = "America/New_York"
		ask(w, w.Owner(), discussPath, body)
		home, _ := time.LoadLocation("America/New_York")
		got := told(s.asks()[0])
		at := w.Records()[0].StartedAt
		if !strings.Contains(got, at.In(home).Format(time.RFC3339)) || strings.Contains(got, at.UTC().Format("2006-01-02T15:04:05")) || !strings.Contains(got, w.Now().In(home).Format("Monday, 2 January 2006")) {
			t.Errorf("%s", got)
		}
		for _, zone := range []string{"", "Local", "Nowhere/Land", "../etc/passwd"} {
			body["time_zone"] = zone
			testkit.Want[testkit.Problem](w.Owner(), http.StatusBadRequest, "POST", discussPath, "", body)
		}
	})
}

// AA. A tool call that the server cannot read is asked for once more. Other errors are not.
func TestAA_ABrokenToolCall(t *testing.T) {
	xml := testkit.ModelSay{Breaks: "XML syntax error on line 7: element <function> closed by </parameter>"}
	for name, c := range map[string]struct {
		says  []testkit.ModelSay
		state string
		asks  int
	}{
		"once":          {[]testkit.ModelSay{xml, {Text: "All is well."}}, "answered", 2},
		"always":        {[]testkit.ModelSay{xml}, "failed", 2},
		"another error": {[]testkit.ModelSay{{Breaks: "out of memory"}}, "failed", 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := says(c.says...)
			discussing(t, s, func(w *testkit.World) {
				d := ask(w, w.Owner(), discussPath, question("What is strongest?", nil))
				if a := d.last(); a.State != c.state || len(s.asks()) != c.asks || c.state == "failed" && a.Reason != "server_error" {
					t.Errorf("asked %d times, %+v", len(s.asks()), a)
				}
			})
		})
	}
}
