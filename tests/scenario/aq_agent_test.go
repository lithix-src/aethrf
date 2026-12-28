package scenario

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type limited struct {
	ID, State string
	Turns     []struct {
		State, Reason, Detail string
		Cut                   bool
		Scans                 []struct{ State string }
		Limits                []struct {
			Name   string
			Value  int64
			Detail string
		} `json:"limits_reached"`
	}
	Sources []struct{ Tool string }
}

// met returns the names of the limits that the newest answer met.
func (l limited) met(t *testing.T) string {
	t.Helper()
	var out []string
	for _, one := range l.Turns[len(l.Turns)-1].Limits {
		if !strings.Contains(one.Detail, fmt.Sprint(one.Value)) || !strings.Contains(one.Detail, "Settings, Limits") {
			t.Errorf("%s does not say what it was or where to change it: %q", one.Name, one.Detail)
		}
		out = append(out, one.Name)
	}
	return strings.Join(out, " ")
}

func limitedOn(w *testkit.World, body any) limited {
	return testkit.Want[limited](w.Owner(), 200, "GET", discussPath+"/"+ask(w, w.Owner(), discussPath, body).ID, "", nil)
}

// AQ. An answer that meets no limit names none.
func TestAQ_AnAnswerWithinItsLimits(t *testing.T) {
	discussing(t, says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "Fine [3]."}), func(w *testkit.World) {
		if d := limitedOn(w, allowed("Look now!")); d.State != "answered" || d.met(t) != "" {
			t.Errorf("%+v", d)
		}
	})
}

// AQ. The model starts as many scans as the owner allows, and the answer says so.
func TestAQ_ScansForOneQuestion(t *testing.T) {
	for allow, want := range map[int64]int{1: 1, 5: 5} {
		scan := uses("start_scan", lookAgain)
		discussing(t, says(scan, scan, scan, scan, scan, scan, testkit.ModelSay{Text: "Enough."}), func(w *testkit.World) {
			setLimits(w.Owner(), "normal", map[string]int64{"scans_per_question": allow})
			d := limitedOn(w, allowed("Look and look!"))
			if n := len(scans(w)); n != want || d.met(t) != "scans_per_question" {
				t.Errorf("%d allowed: %d scans, %+v", allow, n, d)
			}
		})
	}
}

// AQ. Lookups end at their limit, and the model answers with what it has.
func TestAQ_LookupsForOneAnswer(t *testing.T) {
	look := uses("aetherrf_read_history", `{"frequency_hz":98500000}`)
	all := []testkit.ModelSay{}
	for range 14 {
		all = append(all, look)
	}
	for allow, want := range map[int64]string{2: "lookups_per_answer", 20: ""} {
		s := says(append(all[:14:14], testkit.ModelSay{Text: "That is all."})...)
		if allow == 2 {
			s = says(look, look, testkit.ModelSay{Text: "That is all."})
		}
		discussing(t, s, func(w *testkit.World) {
			setLimits(w.Owner(), "normal", map[string]int64{"lookups_per_answer": allow, "context_tokens": 65536})
			d := limitedOn(w, question("How strong?", map[string]any{"frequency_hz": 98_500_000}))
			n := 0
			for _, one := range d.Sources {
				if one.Tool == "aetherrf_read_history" {
					n++
				}
			}
			if d.State != "answered" || d.met(t) != want || n != min(int(allow), 14) {
				t.Errorf("%d allowed: %d lookups, %+v", allow, n, d)
			}
		})
	}
}

// AQ. The length of a reply reaches the server, and an answer that ends there says so.
func TestAQ_TokensOfAReply(t *testing.T) {
	m := &testkit.Model{Script: says(testkit.ModelSay{Text: "It is a long", Cut: true}).next}
	withModel(t, m, nil, func(w *testkit.World) {
		setLimits(w.Owner(), "normal", map[string]int64{"tokens_per_reply": 700})
		w.Sleep(time.Minute)
		d := limitedOn(w, question("Tell me everything!", nil))
		if d.State != "answered" || !d.Turns[0].Cut || d.met(t) != "tokens_per_reply" || d.Turns[0].Limits[0].Value != 700 {
			t.Errorf("%+v", d)
		}
		calls := m.Calls()
		if body := calls[len(calls)-1].Body; !strings.Contains(body, `"max_tokens":700`) {
			t.Errorf("%.300s", body)
		}
	})
}

// AQ. A computer without a graphics card needs more time for a reply. A timeout that the
// configuration names for one connection stays.
func TestAQ_TimeForAReplyAndAnAnswer(t *testing.T) {
	slow := func(usual bool) func(*config.Connection) {
		return func(c *config.Connection) { c.Timeout, c.UsualTimeout = 2*time.Minute, usual }
	}
	late, look := testkit.ModelSay{Text: "At last.", Wait: 150 * time.Second}, uses("aetherrf_read_bands", `{}`)
	look.Wait = 45 * time.Second
	for _, c := range []struct {
		name, state, met string
		usual            bool
		says             *script
		own              map[string]int64
	}{
		{"more time", "answered", "", true, says(late), map[string]int64{"reply_seconds": 180}},
		{"the usual time", "failed", "reply_seconds", true, says(late), nil},
		{"its own time", "failed", "", false, says(late), map[string]int64{"reply_seconds": 180}},
		{"an answer in all", "failed", "answer_seconds", true, says(look), map[string]int64{"reply_seconds": 60, "answer_seconds": 100}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := &testkit.Model{Script: c.says.next}
			withModel(t, m, slow(c.usual), func(w *testkit.World) {
				setLimits(w.Owner(), "normal", c.own)
				d := limitedOn(w, question("Hello?", nil))
				if d.State != c.state || d.met(t) != c.met {
					t.Errorf("%+v", d)
				}
				if c.state == "failed" && d.Turns[0].Reason != "no_answer" {
					t.Errorf("%+v", d)
				}
			})
		})
	}
}

// AQ. A discussion has as many questions as the owner allows.
func TestAQ_QuestionsOfADiscussion(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Yes."}), func(w *testkit.World) {
		setLimits(w.Owner(), "normal", map[string]int64{"questions_per_discussion": 2})
		d := ask(w, w.Owner(), discussPath, question("One?", nil))
		path := discussPath + "/" + d.ID + "/questions"
		ask(w, w.Owner(), path, map[string]any{"question": "Two?"})
		p := w.Owner().Refused(http.StatusConflict, "invalid_state", "POST", path, "", map[string]any{"question": "Three?"})
		if p.Reason != "discussion_full" || !strings.Contains(p.Detail, "2 questions") || !strings.Contains(p.Detail, "Settings, Limits") {
			t.Errorf("%+v", p)
		}
	})
}

// AQ. Ollama is asked for the context that the owner set, also if that is less than usual.
func TestAQ_TheContextOfAModel(t *testing.T) {
	for size, want := range map[string]string{"small": `"num_ctx":12288`, "large": `"num_ctx":32768`} {
		m := &testkit.Model{Kind: "ollama", Context: 4096}
		withModel(t, m, noModel, func(w *testkit.World) {
			setLimits(w.Owner(), size, nil)
			choose(w.Owner(), testkit.GoodModel)
			if c := try(w); c.Test.State != "ready" {
				t.Errorf("%s: %+v", size, c.Test)
			}
			asked := 0
			for _, c := range m.Calls() {
				if c.Path == "/api/chat" {
					if asked++; !strings.Contains(c.Body, want) {
						t.Errorf("%s: %.300s", size, c.Body)
					}
				}
			}
			if asked == 0 {
				t.Errorf("%s: nobody asked it", size)
			}
		})
	}
}

// AQ. The station suggests a size from what the test of the model showed, and changes nothing.
func TestAQ_ASuggestionIsOnlyThat(t *testing.T) {
	m := &testkit.Model{Kind: "ollama", Context: 4096}
	withModel(t, m, noModel, func(w *testkit.World) {
		before := limitsOf(w.Owner())
		if s := before.Suggestion; s == nil || s.Measured.Processors < 1 || s.Measured.Model != nil || len(s.Reasons) == 0 {
			t.Fatalf("%+v", before.Suggestion)
		}
		choose(w.Owner(), testkit.GoodModel)
		try(w)
		after := limitsOf(w.Owner())
		if s := after.Suggestion; s.Measured.Model == nil || s.Measured.Model.Name != testkit.GoodModel || !strings.Contains(strings.Join(s.Reasons, " "), testkit.GoodModel) {
			t.Errorf("%+v", s)
		}
		if after.Size != "normal" || len(w.Events("limits.changed")) != 0 {
			t.Errorf("it changed something: %+v", after)
		}
	})
}
