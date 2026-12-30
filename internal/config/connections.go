package config

import (
	"errors"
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
	// UsualTimeout is true if nobody set Timeout. The owner's limits then say how long a reply
	// may take.
	UsualTimeout bool
	// Context is how many tokens Ollama is asked for. Zero leaves it to the usual way, which
	// takes at least what the owner of the server gave the model.
	Context int
	// Preset is true for the one of the environment, whose place an owner can give to another.
	Preset bool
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
	preset      bool
}

const (
	defaultAnswer = 2 * time.Minute
	minAnswer     = 10 * time.Second
	maxAnswer     = 30 * time.Minute
)

// connections reads those of the file, and the one of the environment.
func connections(in []connection, getenv func(string) string) ([]Connection, error) {
	if at := getenv("AETHERRF_MODEL_URL"); at != "" {
		c := connection{Name: EnvironmentConnection, Type: OpenAICompatible, URL: at, preset: true}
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
			Level: c.Level, AllowPublic: c.AllowPublic, Timeout: time.Duration(or(c.Timeout, duration(defaultAnswer))), Preset: c.preset, UsualTimeout: c.Timeout == nil,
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
		if err := checkAddress(c.URL); err != nil {
			fail("agent_connections %q: %v", c.Name, err)
		}
		if c.Level != "read" {
			fail("agent_connections %q: level %q must be read. A model cannot scan", c.Name, c.Level)
		}
		if c.Timeout < minAnswer || c.Timeout > maxAnswer {
			fail("agent_connections %q: timeout %v must be %v to %v", c.Name, c.Timeout, minAnswer, maxAnswer)
		}
	}
}

// checkAddress does not repeat the text of a bad address, because it can hold a password.
func checkAddress(text string) error {
	u, err := url.Parse(text)
	switch {
	case err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "":
		return errors.New("url must look like http://192.168.1.20:11434/v1")
	case u.User != nil || u.RawQuery != "" || u.Fragment != "":
		return errors.New("url must hold no login, ? or #. A key goes into the variable that key_env names")
	}
	return nil
}

// ToolAddress completes the address of a tool server. A path stays as it is, because some servers
// answer /mcp/ and not /mcp.
func ToolAddress(typed string) (string, error) {
	typed = strings.TrimSpace(typed)
	if typed != "" && !strings.Contains(typed, "://") {
		typed = "http://" + typed
	}
	if checkAddress(typed) != nil {
		return "", errors.New("url must look like http://192.168.1.20:9000/mcp, without a login, ? or #. A token has a field of its own")
	}
	return typed, nil
}

// Address completes an address that someone typed. The port is for one without any, or empty.
func Address(typed, port string) (string, error) {
	typed = strings.TrimSpace(typed)
	if typed != "" && !strings.Contains(typed, "://") {
		typed = "http://" + typed
	}
	typed = strings.TrimRight(typed, "/")
	if err := checkAddress(typed); err != nil {
		return "", err
	}
	u, err := url.Parse(typed)
	if err != nil {
		return "", errors.New("url cannot be read")
	}
	if u.Port() == "" && port != "" && u.Scheme == "http" {
		u.Host += ":" + port
	}
	if u.Path == "" {
		u.Path = "/v1"
	}
	return u.String(), nil
}

// OnPage is a connection that an owner set up without the configuration. It has no key, and
// stays inside of private networks.
func OnPage(name, address string) Connection {
	return Connection{Name: name, Type: OpenAICompatible, URL: address, Level: "read", Timeout: defaultAnswer, UsualTimeout: true}
}
