package scenario

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type modelEntry struct {
	Name, Kind, Suits, Family, Publisher, Parameters, Quantization, License string
	Remarks                                                                 []string
	CanChat                                                                 *bool     `json:"can_chat"`
	CanUseTools                                                             *bool     `json:"can_use_tools"`
	Elsewhere                                                               bool      `json:"elsewhere"`
	Disk                                                                    int64     `json:"disk_bytes"`
	ContextMax                                                              int       `json:"context_tokens_max"`
	Context                                                                 int       `json:"context_tokens"`
	Loaded                                                                  *bool     `json:"loaded"`
	Memory                                                                  int64     `json:"memory_bytes"`
	Graphics                                                                int64     `json:"graphics_memory_bytes"`
	Unloads                                                                 time.Time `json:"unloads_at"`
}

type modelList struct {
	State, Server string
	NotReported   []string `json:"not_reported"`
	Problem       *struct{ Reason, Detail, Advice string }
	Models        []modelEntry
	LeftOut       int `json:"left_out"`
}

const modelPath = "/v1/admin/connections/local-model/model"

func offers(c testkit.Caller) modelList {
	return testkit.Want[modelList](c, http.StatusOK, "POST", modelPath+"s", "", nil)
}

func choose(c testkit.Caller, name string) connection {
	return testkit.Want[connection](c, http.StatusOK, "PUT", modelPath, "", map[string]any{"name": name})
}

func (l modelList) of(t *testing.T, name string) modelEntry {
	t.Helper()
	i := slices.IndexFunc(l.Models, func(m modelEntry) bool { return m.Name == name })
	if i < 0 {
		t.Fatalf("%s is not among %+v", name, l.Models)
	}
	return l.Models[i]
}

func noModel(c *config.Connection) { c.Model = "" }

func is(b *bool, want bool) bool { return b != nil && *b == want }

func remarks(m modelEntry) string { return strings.Join(m.Remarks, " ") }

// X. Only the address has to be configured: the station asks Ollama, someone picks, and the
// choice survives a restart. Memory in use is known once the model is loaded, and not before.
func TestX_ChooseFromWhatOllamaOffers(t *testing.T) {
	m := &testkit.Model{Kind: "ollama"}
	withModel(t, m, noModel, func(w *testkit.World) {
		if c := connections(w.Owner())[0]; c.Model != "" || c.Source != "" || len(m.Dialed()) != 0 {
			t.Errorf("before: %+v", c)
		}
		if state, reason, advice := try(w).check("model"); state != "failed" || reason != "no_model_chosen" || advice == "" {
			t.Errorf("a test without a model: %s, %s, %q", state, reason, advice)
		}
		all := offers(w.Owner())
		if all.State != "listed" || all.Server != "ollama" || len(all.Models) != 4 || all.Problem != nil {
			t.Fatalf("%+v", all)
		}
		good := all.Models[0]
		if good.Name != testkit.GoodModel || good.Kind != "model" || good.Suits != "good" || !is(good.CanUseTools, true) || !is(good.CanChat, true) ||
			good.Parameters != "8.2B" || good.Quantization != "Q4_K_M" || good.Family != "qwen3" || good.License != "apache-2.0" ||
			good.Disk != 5_200_000_000 || good.ContextMax != 40960 || good.Context != 16384 || !is(good.Loaded, false) || good.Memory != 0 {
			t.Errorf("%+v", good)
		}
		if s := all.of(t, testkit.SearchModel); s.Suits != "unsuitable" || !is(s.CanChat, false) {
			t.Errorf("a model for search: %+v", s)
		}
		if o := all.of(t, testkit.OldModel); o.Suits != "limited" || !is(o.CanUseTools, false) || o.ContextMax != 4096 || len(o.Remarks) != 2 || o.License != "" {
			t.Errorf("an old one: %+v", o)
		}
		if e := all.of(t, testkit.ElsewhereModel); e.Suits != "unsuitable" || !e.Elsewhere || !strings.Contains(remarks(e), "another server") {
			t.Errorf("one that runs elsewhere: %+v", e)
		}
		if m.Loaded() {
			t.Error("the list loaded a model")
		}
		if c := choose(w.Owner(), testkit.GoodModel); c.Model != testkit.GoodModel || c.Source != "chosen" || c.Test != nil {
			t.Errorf("%+v", c)
		}
		c := try(w)
		if a := c.About; c.Test.State != "ready" || a == nil || !is(a.Loaded, true) || a.Memory != 7_100_000_000 || a.Graphics != 6_800_000_000 || a.Unloads.IsZero() {
			t.Errorf("%+v, %+v", c.Test, c.About)
		}
		if g := offers(w.Owner()).of(t, testkit.GoodModel); g.Memory != 7_100_000_000 || g.Context != 16384 {
			t.Errorf("while it is loaded: %+v", g)
		}
		w.Stop()
		w.Start()
		if c := connections(w.Owner())[0]; c.Model != testkit.GoodModel || c.Source != "chosen" || c.Test != nil {
			t.Errorf("after a restart: %+v", c)
		}
		if e := w.Events("connection.changed"); len(e) != 1 || e[0].ClientID != "owner" || strings.Contains(string(e[0].Data), "qwen") {
			t.Errorf("%+v", e)
		}
	})
}

// X. What Ollama gives a model by itself is too little. The station asks for more, so that nobody has to change that.
func TestX_ASmallContextIsNoProblemWithOllama(t *testing.T) {
	withModel(t, &testkit.Model{Kind: "ollama", Context: 4096}, noModel, func(w *testkit.World) {
		if g := offers(w.Owner()).of(t, testkit.GoodModel); g.Suits != "good" || g.Context != 16384 || g.ContextMax != 40960 || len(g.Remarks) != 0 {
			t.Errorf("%+v", g)
		}
	})
}

// X. LM Studio and vLLM say other things. What they leave out is absent and named.
func TestX_OtherServersSayLess(t *testing.T) {
	withModel(t, &testkit.Model{Kind: "lm_studio"}, noModel, func(w *testkit.World) {
		all := offers(w.Owner())
		g := all.of(t, testkit.LoadedModel)
		if all.Server != "lm_studio" || len(all.Models) != 3 || g.Suits != "limited" || !is(g.Loaded, true) || g.Memory != 0 || g.Context != 8192 || g.ContextMax != 40960 || g.Publisher != "qwen" {
			t.Errorf("%+v", all)
		}
		if !strings.Contains(strings.Join(all.NotReported, " "), "memory") {
			t.Errorf("not reported: %v", all.NotReported)
		}
		if o := all.of(t, "mistral/old"); !is(o.CanUseTools, false) || !is(o.Loaded, false) || o.Context != 0 {
			t.Errorf("%+v", o)
		}
	})
	withModel(t, &testkit.Model{Kind: "vllm"}, noModel, func(w *testkit.World) {
		all := offers(w.Owner())
		g := all.of(t, "test-model")
		if all.Server != "vllm" || g.Context != 32768 || g.CanUseTools != nil || g.Suits != "unknown" || len(g.Remarks) == 0 || len(all.NotReported) == 0 {
			t.Errorf("%+v", all)
		}
	})
	withModel(t, &testkit.Model{Names: []string{"one"}}, noModel, func(w *testkit.World) {
		if all := offers(w.Owner()); all.Server != "other" || len(all.Models) != 1 || all.Models[0].Suits != "unknown" || all.Models[0].Loaded != nil {
			t.Errorf("%+v", all)
		}
	})
}

// X. A server that cannot be asked is an answer with advice, in time, and leaks no key.
func TestX_AskingCanFail(t *testing.T) {
	for reason, m := range map[string]*testkit.Model{
		"refused": {Down: true}, "no_answer": {Hangs: true}, "server_error": {Status: 500, Key: modelKey}, "key_refused": {Key: "another"}, "public_address": {Address: "203.0.113.9"},
	} {
		withModel(t, m, func(c *config.Connection) { c.Key = modelKey }, func(w *testkit.World) {
			began := time.Now()
			all := offers(w.Owner())
			if all.State != "failed" || all.Problem == nil || all.Problem.Reason != reason || all.Problem.Advice == "" || all.Models == nil || time.Since(began) > 11*time.Second {
				t.Errorf("%s: %+v", reason, all)
			}
			if strings.Contains(all.Problem.Detail+w.Logged(), modelKey) {
				t.Error("the key leaks")
			}
		})
	}
	withModel(t, &testkit.Model{Names: strings.Fields(strings.Repeat("m ", 130))}, nil, func(w *testkit.World) {
		if all := offers(w.Owner()); len(all.Models) != 100 || all.LeftOut != 30 {
			t.Errorf("%d models, %d left out", len(all.Models), all.LeftOut)
		}
	})
}

// X. A model that the server passes on to the internet is not used by accident.
func TestX_AModelElsewhereIsRefused(t *testing.T) {
	m := &testkit.Model{Kind: "ollama"}
	withModel(t, m, noModel, func(w *testkit.World) {
		choose(w.Owner(), testkit.ElsewhereModel)
		c := try(w)
		if state, reason, advice := c.check("model"); c.Test.State != "failed" || state != "failed" || reason != "model_elsewhere" || advice == "" || m.Loaded() {
			t.Errorf("%+v", c.Test)
		}
	})
}

// X. A choice ends a test of the model before, and the configuration wins once it changes.
func TestX_TheNewestChoiceWins(t *testing.T) {
	m := &testkit.Model{Hangs: true}
	withModel(t, m, nil, func(w *testkit.World) {
		if c := connections(w.Owner())[0]; c.Model != "test-model" || c.Source != "config" {
			t.Errorf("%+v", c)
		}
		testkit.Want[connection](w.Owner(), http.StatusAccepted, "POST", testPath, "", nil)
		choose(w.Owner(), "other")
		w.Sleep(time.Minute)
		if c := connections(w.Owner())[0]; c.Model != "other" || c.Test != nil {
			t.Errorf("%+v", c)
		}
		w.Stop()
		w.Cfg.Connections[0].Model = "edited"
		w.Start()
		if c := connections(w.Owner())[0]; c.Model != "edited" || c.Source != "config" {
			t.Errorf("after an edit: %+v", c)
		}
	})
}

// X. Asking and choosing need the same trust as testing.
func TestX_WhoMayChoose(t *testing.T) {
	withModel(t, &testkit.Model{Kind: "ollama"}, noModel, func(w *testkit.World) {
		calls := len(w.Rx.Calls())
		auditor := w.As(w.Enroll("auditor", "standalone", []string{"observe", "audit"}, nil).Secret)
		manager := w.Enroll("manager", "standalone", []string{"manage"}, nil)
		auditor.Refused(http.StatusForbidden, "forbidden", "POST", modelPath+"s", "", nil)
		auditor.Refused(http.StatusForbidden, "forbidden", "PUT", modelPath, "", map[string]any{"name": "x"})
		w.Owner().Refused(http.StatusNotFound, "not_found", "PUT", "/v1/admin/connections/nope/model", "", map[string]any{"name": "x"})
		w.Owner().Refused(http.StatusNotFound, "not_found", "POST", "/v1/admin/connections/nope/models", "", nil)
		offers(w.As(manager.Secret))
		choose(w.As(manager.Secret), testkit.GoodModel)
		if e := w.Events("connection.changed"); len(e) != 1 || e[0].ClientID != manager.ID {
			t.Errorf("%+v", e)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("choosing a model used the receiver")
		}
	})
}

// X. A model that writes its tool calls as text can be used all the same.
func TestX_ToolCallsWrittenAsText(t *testing.T) {
	number := regexp.MustCompile(`\d{4}`)
	m := &testkit.Model{Script: func(a testkit.ModelAsk) testkit.ModelSay {
		if a.Messages[len(a.Messages)-1].Role == "tool" {
			return testkit.ModelSay{Text: "It is " + number.FindString(a.Last()) + "."}
		}
		return testkit.ModelSay{Text: "```json\n" + `{"name": "read_number", "arguments": {"name": "antenna"}}` + "\n```"}
	}}
	withModel(t, m, nil, func(w *testkit.World) {
		if state, reason, _ := try(w).check("tools"); state != "passed" {
			t.Errorf("%s %s", state, reason)
		}
	})
}
