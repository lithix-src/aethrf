package models

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// Kinds of servers. Which one it is decides how much it says about a model.
const (
	Ollama   = "ollama"
	LMStudio = "lm_studio"
	VLLM     = "vllm"
	Other    = "other"
)

const (
	// EnoughContext is how many tokens a discussion with a few lookups needs.
	EnoughContext = 16000
	mostListed    = 100
	mostChosen    = 200 // Characters of a name.
	stamp         = "2006-01-02T15:04:05.000Z"
)

// Offered is one model in the words of its server, in the form of the contract's
// ListedModel. A field that is nil or empty was not said.
type Offered struct {
	Name         string   `json:"name"`
	Kind         string   `json:"kind"`
	Suits        string   `json:"suits"`
	Remarks      []string `json:"remarks"`
	Chats        *bool    `json:"can_chat,omitempty"`
	UsesTools    *bool    `json:"can_use_tools,omitempty"`
	Thinks       *bool    `json:"thinks,omitempty"`
	SeesImages   *bool    `json:"sees_images,omitempty"`
	Elsewhere    bool     `json:"elsewhere,omitempty"`
	Family       string   `json:"family,omitempty"`
	Publisher    string   `json:"publisher,omitempty"`
	Parameters   string   `json:"parameters,omitempty"`
	Quantization string   `json:"quantization,omitempty"`
	Format       string   `json:"format,omitempty"`
	License      string   `json:"license,omitempty"`
	Changed      string   `json:"changed_at,omitempty"`
	Disk         int64    `json:"disk_bytes,omitempty"`
	ContextMax   int64    `json:"context_tokens_max,omitempty"`
	Context      int64    `json:"context_tokens,omitempty"`
	Loaded       *bool    `json:"loaded,omitempty"`
	Memory       int64    `json:"memory_bytes,omitempty"`
	Graphics     *int64   `json:"graphics_memory_bytes,omitempty"`
	Unloads      string   `json:"unloads_at,omitempty"`
	// given is the context of an Ollama model before the station asks for its own. Nil is another
	// server, which the station cannot ask for one.
	given *int64
}

// List is what a server offers, or the problem that kept it from saying so.
type List struct {
	Asked   time.Time
	Server  string
	Models  []Offered
	LeftOut int
	Problem *Failure
}

// Advice says what to do about a failure.
func (f *Failure) Advice() string { return advice[f.Reason] }

// NotReported says in words what a kind of server never tells about its models.
func NotReported(server string) []string {
	switch server {
	case Ollama:
		return []string{"How much memory a model needs before it is loaded"}
	case LMStudio:
		return []string{"How much memory a loaded model uses"}
	case VLLM:
		return []string{"How much memory a model uses", "Whether it can use tools", "Its size and how much it was shortened"}
	}
	return []string{"Anything but the names of its models"}
}

// Offers asks the server for its models. It loads none of them.
func (c *Client) Offers(ctx context.Context, now time.Time) List {
	ctx, cancel := context.WithTimeout(ctx, reachTime)
	defer cancel()
	out := List{Asked: now}
	plain, err := c.list(ctx)
	if err != nil {
		if !errors.As(err, &out.Problem) {
			out.Problem = &Failure{Reason: "server_error", Detail: "The server could not be asked."}
		}
		return out
	}
	out.Server, out.Models = c.describe(ctx, plain)
	slices.SortStableFunc(out.Models, func(a, b Offered) int {
		return cmp.Or(cmp.Compare(rank[a.Suits], rank[b.Suits]), cmp.Compare(a.Name, b.Name))
	})
	if n := len(out.Models) - mostListed; n > 0 {
		out.Models, out.LeftOut = out.Models[:mostListed], n
	}
	return out
}

// about asks for the chosen model only. Nil means that the server did not say.
func (c *Client) about(ctx context.Context) *Offered {
	ctx, cancel := context.WithTimeout(ctx, reachTime)
	defer cancel()
	all, err := c.list(ctx)
	if err != nil {
		return nil
	}
	i := slices.IndexFunc(all, func(m listed) bool { return sameName(m.ID, c.conn.Model) })
	if i < 0 {
		return nil
	}
	_, found := c.describe(ctx, all[i:i+1])
	return &found[0]
}

// sameName knows that Ollama lists a model without a tag as “name:latest”.
func sameName(offered, wanted string) bool { return offered == wanted || offered == wanted+":latest" }

// describe adds what the server says outside of the shared API.
func (c *Client) describe(ctx context.Context, plain []listed) (string, []Offered) {
	server := Other
	out := make([]Offered, 0, len(plain))
	for _, m := range plain {
		if m.OwnedBy == VLLM {
			server = VLLM
		}
		out = append(out, Offered{Name: m.ID, Context: m.MaxLength, ContextMax: m.MaxLength})
	}
	if root, ok := strings.CutSuffix(c.conn.URL, "/v1"); ok && server == Other {
		switch {
		case c.askOllama(ctx, root, out):
			server = Ollama
		case c.askLMStudio(ctx, root, out):
			server = LMStudio
		}
	}
	for i := range out {
		if server == Ollama && !out[i].Elsewhere && (out[i].ContextMax > 0 || out[i].Context > 0) {
			given := out[i].Context
			out[i].given, out[i].Context = &given, out[i].wanted(c.conn.Context) // The station asks for this much with each question.
		}
		c.judge(server, &out[i])
	}
	return server, out
}

var rank = map[string]int{"good": 0, Unknown: 1, Limited: 2, "unsuitable": 3}

// judge says whether a model can discuss records, only from what the server said.
func (c *Client) judge(server string, m *Offered) {
	m.Kind, m.Suits, m.Remarks = "model", "good", []string{}
	say := func(suits, why string) {
		if rank[suits] > rank[m.Suits] {
			m.Suits = suits
		}
		m.Remarks = append(m.Remarks, why)
	}
	switch {
	case m.Chats != nil && !*m.Chats:
		say("unsuitable", "It answers no questions. Models like this one are for searching text.")
		return
	case m.Elsewhere && !c.conn.AllowPublic:
		say("unsuitable", "The server passes your questions on to another server on the internet. Choose a model that runs on your own computer.")
		return
	case m.Elsewhere:
		m.Remarks = append(m.Remarks, "The server passes your questions on to another server on the internet, which your configuration allows.")
	}
	switch {
	case m.UsesTools == nil:
		say(Unknown, "The server does not say whether it can look things up. The test finds out.")
	case !*m.UsesTools:
		say(Limited, "It cannot look things up. It gets only what the station gives it at the start.")
	}
	enough := int64(EnoughContext)
	if set := int64(c.conn.Context); set > 0 {
		enough = min(enough, set) // The station then sends less, too.
	}
	switch {
	case m.ContextMax > 0 && m.ContextMax < enough:
		say(Limited, "It can keep only "+thousands(m.ContextMax)+" tokens in mind. Discussing a record needs about "+thousands(enough)+".")
	case m.Context > 0 && m.Context < enough:
		say(Limited, "It gets only "+thousands(m.Context)+" tokens of context, and discussing a record needs about "+thousands(enough)+". "+larger[server])
	case m.Context == 0:
		say(Unknown, "The server does not say yet how much context it gives this model. The test finds out whether it is enough.")
	}
}

var larger = map[string]string{
	LMStudio: "In LM Studio, load it with a context length of 16384 or more.",
	VLLM:     "Start vLLM with --max-model-len 16384 or more.",
}
