package models

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

// States of a check and of a test.
const (
	Waiting = "waiting"
	Passed  = "passed"
	Failed  = "failed"
	Unknown = "unknown"
	Skipped = "skipped"

	Testing = "testing"
	Ready   = "ready"
	Limited = "limited"
)

// Check is one step of a test.
type Check struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
	Detail string `json:"detail,omitempty"`
	Advice string `json:"advice,omitempty"`
}

// Test is what is known about a connection.
type Test struct {
	State      string
	Summary    string
	Began, End time.Time // End is zero while it runs.
	Checks     []Check
	Offers     []string // Models of the server, if it does not have the right one.
	About      *Offered // What the server says about the model, at the end.
}

const (
	reachTime  = 10 * time.Second
	mostOffers = 20
	mostName   = 100
	// contextWords is how much a discussion with a few lookups needs. No word is less than
	// one token, so a model that says it read fewer has left some out.
	contextWords = 6000
	answerTokens = 2048 // Models that think first need many.
)

const (
	server = iota
	model
	answer
	tools
	contextSize
)

func newTest(now time.Time) *Test {
	return &Test{State: Testing, Summary: "The test is running. A model that is not loaded yet can take minutes.", Began: now, Checks: []Check{
		{ID: "server", Title: "The server can be reached", State: Waiting}, {ID: "model", Title: "It has the model", State: Waiting},
		{ID: "answer", Title: "The model answers", State: Waiting}, {ID: "tools", Title: "It can look things up", State: Waiting},
		{ID: "context", Title: "It reads enough text at once", State: Waiting},
	}}
}

// advice says what to do about a reason.
var advice = map[string]string{
	"no_such_host":    "Check the name in the address. In a container, the computer that runs it is often called host.docker.internal.",
	"refused":         "Check that the server runs, and the port. In a container, 127.0.0.1 is the container itself: use the address of the computer, and let the server accept connections from it (for Ollama: “Expose Ollama to the network” in its settings, for LM Studio: “Serve on Local Network”).",
	"no_answer":       "Check the address, and that no firewall drops the connection. If the model is only slow, give it more time for a reply under Settings, Limits.",
	"public_address":  "Use a server on this computer or in your own network. If evidence may leave it, set allow_public: true and an https address.",
	"not_encrypted":   "Use an https address, so that nobody on the way can read the evidence.",
	"bad_certificate": "Use the name that the certificate was made for, and one that this computer trusts.",
	"key_missing":     "Set that variable where the station starts, for a container in its environment, and restart the station.",
	"key_refused":     "Check the key, and the variable that key_env names.",
	"not_an_api":      "Check the address. It normally ends in /v1.",
	"server_error":    "Look at the log of the server.",
	"no_model_chosen": "Ask the server what it offers, and choose one.",
	"model_missing":   "Choose one of those that the server offers, or load this one there.",
	"model_elsewhere": "Choose a model that runs on your own computer. If evidence may leave your network, set allow_public: true.",
	"no_text":         "Try another model. Some spend all of their answer on thinking.",
	"tools_refused":   "Use a model that supports tools. vLLM also needs --enable-auto-tool-choice and a --tool-call-parser.",
	"no_tool_call":    "Use a model that supports tools. Without them it gets only what the station gives it at the start.",
	"bad_arguments":   "Use a larger model, or another tool parser of the server.",
	"ignored_result":  "Use a larger model. This one asked, and did not use what it got.",
	"small_context":   "Give the model a larger context where it runs: --max-model-len for vLLM, the context length of the model in LM Studio. For Ollama, choose a model that supports 16,000 tokens.",
	"not_reported":    "Check at the server that the context is at least 16,000 tokens.",
	"interrupted":     "Test again.",
}

func (t *Test) set(at int, state, reason, detail string) {
	c := &t.Checks[at]
	c.State, c.Reason, c.Detail, c.Advice = state, reason, detail, advice[reason]
}

func (t *Test) fail(at int, err error) {
	f := &Failure{Reason: "server_error", Detail: "The test failed."}
	errors.As(err, &f)
	t.set(at, Failed, f.Reason, f.Detail)
}

var numberTool = Tool{
	Name: "read_number", Description: "Returns the number that belongs to a name.",
	Parameters: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"],"additionalProperties":false}`),
}

// run does the checks one after the other, and calls step before each and at the end. It
// sends made-up text only.
func (c *Client) run(ctx context.Context, t *Test, step func()) {
	defer func() { t.finish(); step() }()
	reach, cancel := context.WithTimeout(ctx, reachTime)
	names, err := c.list(reach)
	cancel()
	if err != nil {
		t.fail(server, err)
		return
	}
	t.set(server, Passed, "", "")
	step()

	want := c.conn.Model
	if !slices.ContainsFunc(names, func(m listed) bool { return sameName(m.ID, want) }) {
		for _, n := range names[:min(len(names), mostOffers)] {
			t.Offers = append(t.Offers, shorten(n.ID, mostName))
		}
		t.set(model, Failed, "model_missing", "The server does not have “"+want+"”.")
		if want == "" {
			t.set(model, Failed, "no_model_chosen", "The server answers. No model is chosen yet.")
		}
		return
	}
	if t.About = c.about(ctx); t.About != nil && t.About.Elsewhere && !c.conn.AllowPublic {
		t.set(model, Failed, "model_elsewhere", "The server passes questions to this model on to another server on the internet.")
		return
	}
	t.set(model, Passed, "", "")
	step()

	if c.converse(ctx, t); t.Checks[answer].State != Passed {
		return
	}
	step()
	c.measure(ctx, t)
	t.About = c.about(ctx) // Now it is loaded, so its memory and context are known.
}

// converse finds out whether the model answers, and whether it uses a tool and its result.
func (c *Client) converse(ctx context.Context, t *Test) {
	talk := []Message{
		{Role: "system", Content: "This is a connection test. Do exactly what the user asks."},
		{Role: "user", Content: `Use the tool read_number with the name "antenna". Then answer with the number that it returns, in digits.`},
	}
	first, err := c.Chat(ctx, Request{Messages: talk, Tools: []Tool{numberTool}, MaxTokens: answerTokens}, nil)
	if f := (*Failure)(nil); errors.As(err, &f) && f.Status >= 400 && f.Status < 600 && f.Reason == "server_error" {
		// Some servers refuse tools altogether. Then it may still answer.
		plain, again := c.Chat(ctx, Request{Messages: []Message{{Role: "user", Content: "Answer with the word: ready"}}, MaxTokens: answerTokens}, nil)
		if again != nil || plain.Text == "" {
			t.fail(answer, err)
			return
		}
		t.set(answer, Passed, "", "")
		t.set(tools, Failed, "tools_refused", f.Detail)
		return
	}
	switch {
	case err != nil:
		t.fail(answer, err)
		return
	case len(first.Calls) == 0 && first.Text == "":
		t.set(answer, Failed, "no_text", "The answer was empty.")
		return
	}
	t.set(answer, Passed, "", "")
	if len(first.Calls) == 0 {
		t.set(tools, Failed, "no_tool_call", "It was asked to use a tool, and only wrote text.")
		return
	}
	call := first.Calls[0]
	var with struct {
		Name string `json:"name"`
	}
	if call.Function.Name != numberTool.Name || json.Unmarshal([]byte(call.Function.Arguments), &with) != nil || with.Name == "" {
		t.set(tools, Failed, "bad_arguments", "It used the tool in a way that cannot be understood.")
		return
	}
	number := fmt.Sprint(1000 + t.Began.UnixMilli()%9000)
	talk = append(talk, Message{Role: "assistant", Content: first.Text, Calls: first.Calls[:1]}, Message{Role: "tool", CallID: call.ID, Content: number})
	second, err := c.Chat(ctx, Request{Messages: talk, Tools: []Tool{numberTool}, MaxTokens: answerTokens}, nil)
	switch {
	case err != nil:
		t.fail(tools, err)
	case !strings.Contains(strings.NewReplacer(",", "", ".", "", " ", "").Replace(second.Text), number):
		t.set(tools, Failed, "ignored_result", "It used a tool, and its answer does not have what the tool returned.")
	default:
		t.set(tools, Passed, "", "It used a tool, and its result.")
	}
}

// measure finds out whether a longer text is read to the end. Some servers leave the
// beginning out without saying so.
func (c *Client) measure(ctx context.Context, t *Test) {
	some := []string{"one", "two", "red", "blue", "north", "south", "early", "late"}
	var long strings.Builder
	fmt.Fprintf(&long, "Test %d. ", t.Began.UnixMilli()) // So that nothing is answered from memory.
	for i := range contextWords {
		long.WriteString(some[(i+i/8)%len(some)] + " ")
	}
	long.WriteString("\nAnswer with the word: ready")
	got, err := c.Chat(ctx, Request{Messages: []Message{{Role: "user", Content: long.String()}}, MaxTokens: 16}, nil)
	f := (*Failure)(nil)
	switch {
	case errors.As(err, &f) && f.Reason == "server_error" && (f.Status == http.StatusBadRequest || f.Status == http.StatusRequestEntityTooLarge):
		t.set(contextSize, Failed, "small_context", fmt.Sprintf("It refused a text of %d words.", contextWords))
	case err != nil:
		t.fail(contextSize, err)
	case got.Read == 0:
		t.set(contextSize, Unknown, "not_reported", "The server does not say how much the model read.")
	case got.Read < contextWords:
		t.set(contextSize, Failed, "small_context", fmt.Sprintf("Of a text of %d words it read only %d tokens. The rest was left out without a word.", contextWords, got.Read))
	default:
		t.set(contextSize, Passed, "", fmt.Sprintf("It read all of a text of %d tokens.", got.Read))
	}
}

func (t *Test) finish() {
	is := func(at int) string { return t.Checks[at].State }
	for i := range t.Checks {
		if is(i) == Waiting {
			t.Checks[i].State = Skipped
		}
	}
	switch {
	case is(server) != Passed || is(model) != Passed || is(answer) != Passed:
		t.State, t.Summary = Failed, "The station cannot use this model."
		for _, c := range t.Checks {
			if c.State == Failed {
				t.Summary += " " + c.Detail
				break
			}
		}
	case is(tools) != Passed && is(contextSize) == Failed:
		t.State, t.Summary = Limited, "The model answers, but it cannot look things up and does not read enough text at once."
	case is(tools) != Passed:
		t.State, t.Summary = Limited, "The model answers, but it cannot look things up."
	case is(contextSize) == Failed:
		t.State, t.Summary = Limited, "The model answers and can look things up, but it does not read enough text at once."
	default:
		t.State, t.Summary = Ready, "The model answers and can look things up. How good its answers are, only you can judge."
	}
}
