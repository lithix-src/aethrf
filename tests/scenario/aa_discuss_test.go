package scenario

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type part struct {
	Text, Kind string
	Source     int
}

type turn struct {
	Question, Depth, State, Model, Doing string

	LookedUp  bool `json:"looked_up"`
	Cut       bool
	Parts     []part
	Proposals []struct {
		ProfileID  string `json:"profile_id"`
		Title, Why string
		MayStart   bool `json:"may_start"`
		Range      *profile.Range
	}
	Reason, Detail, Advice string
	Tokens                 *struct{ In, Out, Used, Context int }
}

func (t turn) text() string {
	var out strings.Builder
	for _, p := range t.Parts {
		out.WriteString(p.Text)
	}
	return out.String()
}

func (t turn) has(kind, text string) bool {
	return slices.ContainsFunc(t.Parts, func(p part) bool { return p.Kind == kind && p.Text == text })
}

type discussion struct {
	ID, State, Connection string
	ClientID              string    `json:"client_id"`
	ExpiresAt             time.Time `json:"expires_at"`
	Turns                 []turn
	Sources               []struct {
		Number      int
		Title, Tool string
		Arguments   map[string]any
		Shortened   bool
	}
}

func (d discussion) last() turn { return d.Turns[len(d.Turns)-1] }

const discussPath = "/v1/discussions"

// script is a model that says one thing after the other, and repeats the last.
type script struct {
	mu    sync.Mutex
	says  []testkit.ModelSay
	asked []testkit.ModelAsk
}

func (s *script) next(a testkit.ModelAsk) testkit.ModelSay {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.asked = append(s.asked, a)
	return s.says[min(len(s.asked), len(s.says))-1]
}

func (s *script) asks() []testkit.ModelAsk {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asked)
}

// told is everything that the model got in one request.
func told(a testkit.ModelAsk) string {
	var out strings.Builder
	for _, m := range a.Messages {
		out.WriteString(m.Role + ": " + m.Content + "\n")
	}
	return out.String()
}

func says(all ...testkit.ModelSay) *script { return &script{says: all} }

func uses(tool, arguments string) testkit.ModelSay {
	return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: tool, Arguments: arguments}}}
}

// discussing runs a station with a scripted model that has observed for a few minutes.
func discussing(t *testing.T, s *script, f func(w *testkit.World)) {
	t.Helper()
	m := &testkit.Model{Script: s.next}
	withModel(t, m, nil, func(w *testkit.World) { w.Sleep(150 * time.Second); f(w) })
}

func question(text string, about map[string]any) map[string]any {
	return map[string]any{"question": text, "about": about}
}

// ask asks and waits for the end of the answer.
func ask(w *testkit.World, c testkit.Caller, path string, body any) discussion {
	w.T.Helper()
	return ended(w, c, testkit.Want[discussion](c, http.StatusAccepted, "POST", path, "", body).ID)
}

func ended(w *testkit.World, c testkit.Caller, id string) discussion {
	w.T.Helper()
	for range 100 {
		w.Sleep(time.Second)
		if d := testkit.Want[discussion](c, http.StatusOK, "GET", discussPath+"/"+id, "", nil); d.State != "answering" {
			return d
		}
	}
	w.T.Fatal("the answer never ends")
	return discussion{}
}

// AA. The answer comes from the station's own data, with sources that lead there, and what is
// in none of them is marked.
func TestAA_AnAnswerHasSources(t *testing.T) {
	s := says(
		uses("aetherrf_read_history", `{"frequency_hz":98500000}`),
		testkit.ModelSay{Text: "98.5 MHz is for FM radio [1]. Its level is in the history [2], and it was 77.7 dB stronger on the moon [9]."},
	)
	discussing(t, s, func(w *testkit.World) {
		calls, records := len(w.Rx.Calls()), len(w.Records())
		d := ask(w, w.Owner(), discussPath, question("Is this normal?", map[string]any{"frequency_hz": 98_500_000}))
		a := d.last()
		if d.State != "answered" || a.Model != "test-model" || a.Depth != "plain" || !a.LookedUp || d.Connection != "local-model" {
			t.Fatalf("%+v", d)
		}
		if a.text() != "98.5 MHz is for FM radio [1]. Its level is in the history [2], and it was 77.7 dB stronger on the moon [9]." {
			t.Errorf("%q", a.text())
		}
		if !a.has("source", "[1]") || !a.has("source", "[2]") || !a.has("unknown_source", "[9]") || !a.has("not_found", "77.7 dB") || a.has("not_found", "98.5 MHz") {
			t.Errorf("%+v", a.Parts)
		}
		// Both requests count, and only the last one says how full the model's memory is.
		if n := a.Tokens; n == nil || n.Out == 0 || n.In <= n.Used-n.Out || n.Used < 50 {
			t.Errorf("tokens: %+v", n)
		}
		if len(d.Sources) != 2 || d.Sources[0].Tool != "aetherrf_explain_frequency" || d.Sources[1].Arguments["frequency_hz"] != 98.5e6 {
			t.Fatalf("%+v", d.Sources)
		}
		source := testkit.Want[struct{ Text string }](w.Owner(), 200, "GET", discussPath+"/"+d.ID+"/sources/2", "", nil)
		if got := told(s.asks()[1]); source.Text == "" || !strings.Contains(got, source.Text) || !strings.Contains(got, "[2]") {
			t.Errorf("the model got %q, and the source is %q", got, source.Text)
		}
		w.Owner().Refused(404, "not_found", "GET", discussPath+"/"+d.ID+"/sources/3", "", nil)
		// Duties went on, and nothing else used the receiver.
		if more, seconds := len(w.Rx.Calls())-calls, len(w.Records())-records; more > 1 || seconds > 1 {
			t.Errorf("%d more observations", more)
		}
		if strings.Contains(w.Logged(), "Is this normal?") {
			t.Error("the question is in the log")
		}
	})
}

// AA. A record and its highlight are what the first question is about, and later questions
// go on from there, also when the numbers of the sources go on.
func TestAA_OneQuestionLeadsToAnother(t *testing.T) {
	s := says(
		testkit.ModelSay{Text: "It is an ordinary scan [1]."},
		uses("aetherrf_read_processing", `{"id":"spectrum_sweep"}`),
		testkit.ModelSay{Text: "It is a mean [2] of the scan [1].", Cut: true},
	)
	discussing(t, s, func(w *testkit.World) {
		record := w.Records()[0].ID
		d := ask(w, w.Owner(), discussPath, question("What is it?", map[string]any{"observation_id": record}))
		if first := told(s.asks()[0]); !strings.Contains(first, record) || !strings.Contains(first, "What is it?") || !strings.Contains(first, "[1]") {
			t.Errorf("%s", first)
		}
		d = ask(w, w.Owner(), discussPath+"/"+d.ID+"/questions", map[string]any{"question": "How was it measured?", "depth": "technical"})
		if len(d.Turns) != 2 || d.last().Depth != "technical" || !d.last().Cut || !d.last().has("source", "[2]") || len(d.Sources) != 2 {
			t.Fatalf("%+v", d)
		}
		if again := told(s.asks()[1]); !strings.Contains(again, "What is it?") || !strings.Contains(again, "It is an ordinary scan [1].") || !strings.Contains(again, record) {
			t.Errorf("it forgot what was said: %s", again)
		}
		type page struct {
			Discussions []struct {
				ID        string
				First     string `json:"first_question"`
				Questions int
			}
		}
		list := testkit.Want[page](w.Owner(), 200, "GET", discussPath+"?observation_id="+record, "", nil).Discussions
		if len(list) != 1 || list[0].ID != d.ID || list[0].First != "What is it?" || list[0].Questions != 2 {
			t.Errorf("%+v", list)
		}
		w.Owner().Refused(404, "not_found", "POST", discussPath, "", question("?", map[string]any{"observation_id": "obs_nope"}))
		w.Owner().Refused(404, "not_found", "POST", discussPath, "", question("?", map[string]any{"observation_id": record, "highlight_id": "nope"}))
	})
}

// AA. A model reads and nothing else. It may propose a scan, which only a person can start.
func TestAA_AModelCannotScan(t *testing.T) {
	s := says(
		uses("aetherrf_submit_scan", `{"profile_id":"fm_baseline","idempotency_key":"key-00001"}`),
		uses("aetherrf_set_duty", `{}`),
		uses("aetherrf_read_history", `{"frequency_hz":`),
		uses("propose_scan", `{"profile_id":"no_such_recipe","why":"x"}`),
		uses("propose_scan", `{"profile_id":"fm_baseline","why":"The newest one is old."}`),
		testkit.ModelSay{Text: "I would look again."},
	)
	discussing(t, s, func(w *testkit.World) {
		duties := len(w.Records())
		d := ask(w, w.Owner(), discussPath, question("Look now!", nil))
		p := d.last().Proposals
		if d.State != "answered" || len(p) != 1 || p[0].ProfileID != "fm_baseline" || p[0].Title != "FM baseline" || !p[0].MayStart || p[0].Why != "The newest one is old." {
			t.Fatalf("%+v", d)
		}
		for _, j := range w.Jobs() {
			if j.Kind != "standing_duty" {
				t.Errorf("a job exists: %+v", j)
			}
		}
		if n := len(w.Records()) - duties; n > 1 {
			t.Errorf("%d more records", n)
		}
		asks := s.asks()
		for _, name := range asks[0].Tools {
			if name != "propose_scan" && !slices.ContainsFunc(readingTools(t), func(r string) bool { return r == name }) {
				t.Errorf("it is offered %s", name)
			}
		}
		for i, want := range map[int]string{1: "aetherrf_submit_scan", 2: "aetherrf_set_duty", 3: "arguments", 4: "no_such_recipe"} {
			if !strings.Contains(asks[i].Last(), want) || strings.Contains(asks[i].Last(), "[2]") {
				t.Errorf("answer %d: %q", i, asks[i].Last())
			}
		}
	})
}

func readingTools(t *testing.T) (out []string) {
	for _, one := range testkit.ContractTools(t) {
		if one.Needs == "observe" {
			out = append(out, one.Name)
		}
	}
	return out
}

// AA. A model that asks without end has to answer at some point.
func TestAA_LookingUpHasAnEnd(t *testing.T) {
	s := &script{}
	m := &testkit.Model{Script: func(a testkit.ModelAsk) testkit.ModelSay {
		s.mu.Lock()
		s.asked = append(s.asked, a)
		n := len(s.asked)
		s.mu.Unlock()
		if len(a.Tools) == 0 {
			return testkit.ModelSay{Text: "That is all [1]."}
		}
		raw, _ := json.Marshal(map[string]any{"frequency_hz": 88_000_000 + n*100_000})
		return uses("aetherrf_explain_frequency", string(raw))
	}}
	withModel(t, m, nil, func(w *testkit.World) {
		d := ask(w, w.Owner(), discussPath, question("Everything?", nil))
		if d.State != "answered" || d.last().text() != "That is all [1]." || len(d.Sources) > 12 || len(s.asks()) > 12 {
			t.Errorf("%d requests, %+v", len(s.asks()), d)
		}
		for _, a := range s.asks() {
			if n := len(told(a)); n > 45_000 {
				t.Errorf("a request has %d characters", n)
			}
		}
	})
}

// AA. A model without tools still explains, from what it is given at the start.
func TestAA_AModelWithoutTools(t *testing.T) {
	s := says(testkit.ModelSay{Text: "<think>\nlet me see 5.5 dB\n</think>\n\nFM radio is here [1]."})
	withModel(t, &testkit.Model{Script: s.next, RefusesTools: true}, nil, func(w *testkit.World) {
		w.Sleep(time.Minute)
		d := ask(w, w.Owner(), discussPath, question("What is it?", map[string]any{"observation_id": w.Records()[0].ID}))
		if a := d.last(); d.State != "answered" || a.LookedUp || a.text() != "FM radio is here [1]." || len(d.Sources) < 2 {
			t.Errorf("%+v", d)
		}
	})
}

// AA. Without a model nobody can ask, and nothing is broken.
func TestAA_OffIsNormal(t *testing.T) {
	type me struct {
		Discuss *struct {
			Connections []struct{ Name, Model string }
		}
	}
	who := func(c testkit.Caller) me { return testkit.Want[me](c, 200, "GET", "/v1/me", "", nil) }
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		if who(w.Owner()).Discuss != nil {
			t.Error("a model is offered")
		}
		w.Owner().Refused(409, "invalid_state", "POST", discussPath, "", question("Hello?", nil))
	})
	s := says(testkit.ModelSay{Text: "Hello."})
	discussing(t, s, func(w *testkit.World) {
		if d := who(w.Owner()).Discuss; d == nil || d.Connections[0].Model != "test-model" {
			t.Fatalf("%+v", d)
		}
	})
	// Only the address is set, and nobody chose a model yet.
	withModel(t, &testkit.Model{}, noModel, func(w *testkit.World) {
		if who(w.Owner()).Discuss != nil {
			t.Error("no model is chosen, and it is offered")
		}
		w.Owner().Refused(409, "invalid_state", "POST", discussPath, "", question("Hello?", nil))
		choose(w.Owner(), "test-model")
		if d := who(w.Owner()).Discuss; d == nil || d.Connections[0].Model != "test-model" {
			t.Errorf("%+v", d)
		}
	})
}
