package models

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// atOnce is how many models Ollama is asked about at the same time.
const atOnce = 4

// ask reads one JSON answer of the server.
func (c *Client) ask(ctx context.Context, method, address string, body, out any) error {
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	resp, err := c.sendTo(ctx, method, address, raw)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(io.LimitReader(resp.Body, mostAnswer)).Decode(out); err != nil {
		return c.failure(ctx, err, "it does not answer like a model server")
	}
	return nil
}

type ollamaDetails struct {
	Format        string `json:"format"`
	Family        string `json:"family"`
	ParameterSize string `json:"parameter_size"`
	Quantization  string `json:"quantization_level"`
	Context       int64  `json:"context_length"`
}

type ollamaModel struct {
	Name         string        `json:"name"`
	Modified     time.Time     `json:"modified_at"`
	Size         int64         `json:"size"`
	RemoteHost   string        `json:"remote_host"`
	RemoteModel  string        `json:"remote_model"`
	Details      ollamaDetails `json:"details"`
	Capabilities []string      `json:"capabilities"`
	// Of a running one.
	Graphics *int64    `json:"size_vram"`
	Expires  time.Time `json:"expires_at"`
	Context  int64     `json:"context_length"`
}

// askOllama fills in what Ollama says, and returns false if this is not Ollama.
func (c *Client) askOllama(ctx context.Context, root string, out []Offered) bool {
	var tags, running struct {
		Models *[]ollamaModel `json:"models"`
	}
	if c.ask(ctx, http.MethodGet, root+"/api/tags", nil, &tags) != nil || tags.Models == nil {
		return false
	}
	knows := func(m ollamaModel) bool {
		return slices.ContainsFunc(out, func(o Offered) bool { return o.Name == m.Name })
	}
	if !slices.ContainsFunc(*tags.Models, knows) && len(out) > 0 {
		return false
	}
	saysRunning := c.ask(ctx, http.MethodGet, root+"/api/ps", nil, &running) == nil && running.Models != nil
	var asking sync.WaitGroup
	turn := make(chan struct{}, atOnce)
	for i := range out {
		o := &out[i]
		for _, m := range *tags.Models {
			if m.Name == o.Name {
				o.fromOllama(m)
			}
		}
		if saysRunning {
			loaded := false
			for _, m := range *running.Models {
				if m.Name == o.Name {
					loaded = true
					o.Memory, o.Graphics, o.Context, o.Unloads = max(m.Size, 0), m.Graphics, max(m.Context, 0), when(m.Expires)
				}
			}
			o.Loaded = &loaded
		}
		if i < mostListed {
			asking.Go(func() {
				turn <- struct{}{}
				defer func() { <-turn }()
				c.showOllama(ctx, root, o)
			})
		}
	}
	asking.Wait()
	return true
}

func (o *Offered) fromOllama(m ollamaModel) {
	o.Family, o.Format = shorten(m.Details.Family, mostName), shorten(m.Details.Format, mostName)
	o.Parameters, o.Quantization = shorten(m.Details.ParameterSize, mostName), shorten(m.Details.Quantization, mostName)
	o.Changed, o.Disk, o.ContextMax = when(m.Modified), max(m.Size, 0), max(m.Details.Context, 0)
	// Ollama can offer models that run at its maker's. Their questions leave this network.
	o.Elsewhere = m.RemoteHost != "" || m.RemoteModel != "" || strings.HasSuffix(m.Name, ":cloud") || strings.HasSuffix(m.Name, "-cloud")
	if o.Elsewhere {
		o.Disk = 0 // Of a note that says where it is.
	}
	o.can(m.Capabilities)
}

// can reads Ollama's list of abilities. Without a list nothing is known.
func (o *Offered) can(all []string) {
	if len(all) == 0 {
		return
	}
	has := func(name string) *bool { b := slices.Contains(all, name); return &b }
	o.Chats, o.UsesTools, o.Thinks, o.SeesImages = has("completion"), has("tools"), has("thinking"), has("vision")
}

// showOllama adds what Ollama says only about one model at a time.
// It returns false if there is no answer like Ollama's.
func (c *Client) showOllama(ctx context.Context, root string, o *Offered) bool {
	var m struct {
		Capabilities []string       `json:"capabilities"`
		RemoteHost   string         `json:"remote_host"`
		Info         map[string]any `json:"model_info"`
		Serving      int64          `json:"serving_context_length"`
	}
	if c.ask(ctx, http.MethodPost, root+"/api/show", map[string]string{"model": o.Name}, &m) != nil || m.Capabilities == nil && m.Info == nil {
		return false
	}
	o.can(m.Capabilities)
	o.Elsewhere = o.Elsewhere || m.RemoteHost != ""
	text := func(key string) string { s, _ := m.Info[key].(string); return shorten(s, mostName) }
	o.License, o.Publisher = text("general.license"), text("general.organization")
	if n, ok := m.Info[text("general.architecture")+".context_length"].(float64); ok && n > 0 {
		o.ContextMax = int64(n)
	}
	if o.Context == 0 && m.Serving > 0 {
		o.Context = m.Serving
	}
	return true
}

type lmStudioInstance struct {
	ID     string `json:"id"`
	Config struct {
		Context int64 `json:"context_length"`
	} `json:"config"`
}

type lmStudioModel struct {
	Type         string `json:"type"`
	Key          string `json:"key"`
	Publisher    string `json:"publisher"`
	Architecture string `json:"architecture"`
	Size         int64  `json:"size_bytes"`
	Parameters   string `json:"params_string"`
	Format       string `json:"format"`
	Quantization struct {
		Name string `json:"name"`
	} `json:"quantization"`
	Instances    []lmStudioInstance `json:"loaded_instances"`
	ContextMax   int64              `json:"max_context_length"`
	Capabilities *struct {
		Vision *bool `json:"vision"`
		Tools  *bool `json:"trained_for_tool_use"`
	} `json:"capabilities"`
}

// askLMStudio fills in what LM Studio says since its version 0.4, and returns false if this
// is not LM Studio.
func (c *Client) askLMStudio(ctx context.Context, root string, out []Offered) bool {
	var all struct {
		Models *[]lmStudioModel `json:"models"`
	}
	if c.ask(ctx, http.MethodGet, root+"/api/v1/models", nil, &all) != nil || all.Models == nil {
		return false
	}
	found := false
	for i := range out {
		for _, m := range *all.Models {
			found = out[i].fromLMStudio(m) || found
		}
	}
	return found || len(out) == 0
}

// fromLMStudio returns false if m is another model.
func (o *Offered) fromLMStudio(m lmStudioModel) bool {
	at := slices.IndexFunc(m.Instances, func(one lmStudioInstance) bool { return one.ID == o.Name })
	if m.Key != o.Name && at < 0 {
		return false
	}
	chats, loaded := m.Type == "llm", len(m.Instances) > 0
	o.Chats, o.Loaded = &chats, &loaded
	o.Family, o.Publisher, o.Format = shorten(m.Architecture, mostName), shorten(m.Publisher, mostName), shorten(m.Format, mostName)
	o.Parameters, o.Quantization = shorten(m.Parameters, mostName), shorten(m.Quantization.Name, mostName)
	o.Disk, o.ContextMax = max(m.Size, 0), max(m.ContextMax, 0)
	if loaded {
		o.Context = max(m.Instances[max(at, 0)].Config.Context, 0)
	}
	if m.Capabilities != nil {
		o.UsesTools, o.SeesImages = m.Capabilities.Tools, m.Capabilities.Vision
	}
	return true
}

func when(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(stamp)
}

// thousands writes 16384 as 16,384.
func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
