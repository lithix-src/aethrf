package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
)

// OpenAICompatible is the API that vLLM, Ollama and LM Studio share.
const OpenAICompatible = "openai_compatible"

// EnvironmentConnection is the name of the connection that comes from AETHERRF_MODEL_URL.
const EnvironmentConnection = "model"

// Secret is a value that must not be shown. Printing or logging it shows only dots.
type Secret string

func (s Secret) String() string { return "…" }

// GoString keeps it out of %#v.
func (s Secret) GoString() string { return "…" }

// MarshalText keeps it out of JSON and the log.
func (s Secret) MarshalText() ([]byte, error) { return []byte("…"), nil }

// Connection leads from the station to a program that the owner chose.
type Connection struct {
	Name string
	Type string
	URL  string
	// Model is empty if someone is to choose it from what the server offers.
	Model string
	// KeyEnv names the variable that holds the key, or is empty. Key is empty if that
	// variable is not set, which only stops this connection and not the station.
	KeyEnv string
	Key    Secret
	Level  string
	// AllowPublic lets evidence go to an address outside of private networks.
	AllowPublic bool
	Timeout     time.Duration
}

type connection struct {
	Name        string    `yaml:"name"`
	Type        string    `yaml:"type"`
	URL         string    `yaml:"url"`
	Model       *string   `yaml:"model"`
	KeyEnv      string    `yaml:"key_env"`
	Level       string    `yaml:"level"`
	AllowPublic bool      `yaml:"allow_public"`
	Timeout     *duration `yaml:"timeout"`
}

const (
	defaultAnswer = 2 * time.Minute
	minAnswer     = 10 * time.Second
	maxAnswer     = 30 * time.Minute
)

// connections reads those of the file, and the one of the environment.
func connections(in []connection, getenv func(string) string) ([]Connection, error) {
	if at := getenv("AETHERRF_MODEL_URL"); at != "" {
		c := connection{Name: EnvironmentConnection, Type: OpenAICompatible, URL: at}
		if name := getenv("AETHERRF_MODEL_NAME"); name != "" {
			c.Model = &name
		}
		if getenv("AETHERRF_MODEL_KEY") != "" {
			c.KeyEnv = "AETHERRF_MODEL_KEY"
		}
		in = append(in[:len(in):len(in)], c)
	}
	var out []Connection
	for _, c := range in {
		one := Connection{
			Name: c.Name, Type: c.Type, URL: strings.TrimRight(c.URL, "/"), KeyEnv: c.KeyEnv,
			Level: c.Level, AllowPublic: c.AllowPublic, Timeout: time.Duration(or(c.Timeout, duration(defaultAnswer))),
		}
		if c.Model != nil {
			if one.Model = *c.Model; strings.TrimSpace(one.Model) == "" || len(one.Model) > 200 {
				return nil, fmt.Errorf("agent_connections %q: model is empty or too long. Leave the line out to choose one on the page", c.Name)
			}
		}
		if one.Level == "" {
			one.Level = "read"
		}
		if c.KeyEnv != "" {
			one.Key = Secret(getenv(c.KeyEnv))
		}
		out = append(out, one)
	}
	return out, nil
}

func validateConnections(all []Connection, fail func(format string, args ...any)) {
	names := map[string]bool{}
	for _, c := range all {
		if !profile.ValidSlug(c.Name) {
			fail("agent_connections: name %q is missing or not a lowercase slug", c.Name)
		}
		if names[c.Name] {
			fail("agent_connections: duplicate name %q", c.Name)
		}
		names[c.Name] = true
		if c.Type != OpenAICompatible {
			fail("agent_connections %q: type %q must be %s. No other one is built", c.Name, c.Type, OpenAICompatible)
		}
		// The text of a bad address is not repeated, because it can hold a password.
		u, err := url.Parse(c.URL)
		switch {
		case err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "":
			fail("agent_connections %q: url must look like http://192.168.1.20:11434/v1", c.Name)
		case u.User != nil || u.RawQuery != "" || u.Fragment != "":
			fail("agent_connections %q: url must hold no login, ? or #. A key goes into the variable that key_env names", c.Name)
		}
		if c.Level != "read" {
			fail("agent_connections %q: level %q must be read. A model cannot scan", c.Name, c.Level)
		}
		if c.Timeout < minAnswer || c.Timeout > maxAnswer {
			fail("agent_connections %q: timeout %v must be %v to %v", c.Name, c.Timeout, minAnswer, maxAnswer)
		}
	}
}
