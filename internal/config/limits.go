package config

import (
	"fmt"
	"strconv"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/limits"
)

// amount is the value of a limit: a whole number, or for seconds also a duration such as 10m.
type amount struct {
	number int64
	time   bool
}

func (a *amount) UnmarshalYAML(n *yaml.Node) error {
	if v, err := strconv.ParseInt(n.Value, 10, 64); err == nil {
		a.number = v
		return nil
	}
	var d duration
	if err := d.UnmarshalText([]byte(n.Value)); err != nil || time.Duration(d)%time.Second != 0 {
		return fmt.Errorf("line %d: %q must be a whole number, or whole seconds like 10m", n.Line, n.Value)
	}
	a.number, a.time = int64(time.Duration(d)/time.Second), true
	return nil
}

// limitsOf reads the section limits. A size of the environment comes before that of the file.
func limitsOf(f *file, getenv func(string) string) (limits.Settings, error) {
	s := limits.Settings{Size: limits.Size(f.Limits.Size)}
	if v := getenv("AETHERRF_LIMITS_SIZE"); v != "" {
		s.Size = limits.Size(v)
	}
	for key, a := range f.Limits.Own {
		name := limits.Name(key)
		if l, known := limits.Find(name); known && a.time && l.Unit != limits.Seconds {
			return s, fmt.Errorf("limits.%s must be a whole number", name)
		}
		s = s.With(name, a.number)
	}
	for _, old := range []struct {
		key  string
		set  bool
		name limits.Name
	}{{"max_session", f.Live.MaxSession != nil, limits.LiveSession}, {"unattended", f.Live.Unattended != nil, limits.LiveUnattended}} {
		if _, both := s.Own[old.name]; both && old.set {
			return s, fmt.Errorf("live.%s and limits.%s are the same limit: keep one of them", old.key, old.name)
		}
	}
	if err := s.Check(); err != nil {
		return s, fmt.Errorf("limits: %w", err)
	}
	return s, nil
}

// The usual values of the section live, which is older than the section limits.
const (
	defaultMaxSession = time.Hour
	defaultUnattended = 20 * time.Second
)

// LimitSettings are the limits that the configuration chooses, also those that it still sets
// in the section live.
func (c Config) LimitSettings() limits.Settings {
	s := c.Limits
	if l := c.Live.MaxSession; l != 0 && l != defaultMaxSession {
		s = s.With(limits.LiveSession, int64(l/time.Second))
	}
	if l := c.Live.Unattended; l != 0 && l != defaultUnattended {
		s = s.With(limits.LiveUnattended, int64(l/time.Second))
	}
	return s
}
