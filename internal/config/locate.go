package config

import (
	"regexp"

	"go.yaml.in/yaml/v3"
)

// source says where the values came from: lines of the file, or variables of the environment.
type source struct {
	root      *yaml.Node
	variables map[string]string // The setting, such as network.listen, and its variable.
}

// value is what a section holds under a name, or nil.
func value(n *yaml.Node, name string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == name {
			return n.Content[i+1]
		}
	}
	return nil
}

// within looks for a name in a section and in those below it.
func within(n *yaml.Node, name string) *yaml.Node {
	if n == nil {
		return nil
	}
	if v := value(n, name); v != nil {
		return v
	}
	for _, inner := range n.Content {
		if v := within(inner, name); v != nil {
			return v
		}
	}
	return nil
}

var (
	inEntry = regexp.MustCompile(`^(profile|duplicate profile|duty|duty id|duplicate duty|agent_connections|agent_connections: name|agent_connections: duplicate name|scan_library):? "([^"]*)"(?s:(.*))$`)
	atPath  = regexp.MustCompile(`^[a-z_]+(?:\.[a-z_]+)*`)
	word    = regexp.MustCompile(`[a-z]+(?:_[a-z]+)*`)
)

// lists names the section of each kind of entry, and what its entries are told apart by.
var lists = map[string][2]string{
	"profile": {"profiles", "id"}, "duplicate profile": {"profiles", "id"},
	"duty": {"duties", "id"}, "duty id": {"duties", "id"}, "duplicate duty": {"duties", "id"},
	"agent_connections": {"agent_connections", "name"}, "agent_connections: name": {"agent_connections", "name"},
	"agent_connections: duplicate name": {"agent_connections", "name"}, "scan_library": {"scan_library", "id"},
}

// locate finds the line that a refused value stands on. The checks name the setting first, and
// what they say stays as it is.
func (s source) locate(err error) mistake {
	text := err.Error()
	if m := inEntry.FindStringSubmatch(text); m != nil {
		return s.entry(m[1], m[2], m[3], text)
	}
	path := atPath.FindString(text)
	for _, setting := range []string{path, path + "." + word.FindString(text[len(path):])} { // As in "limits: size".
		if variable, ok := s.variables[setting]; ok {
			return mistake{0, variable + ": " + text}
		}
	}
	n, known := s.root, false
	for _, name := range word.FindAllString(path, -1) {
		inner := value(n, name)
		if inner == nil {
			break
		}
		n, known = inner, true
	}
	if !known {
		return mistake{0, text}
	}
	return mistake{s.below(n, text[len(path):]), text}
}

// below is the line of the first setting in a section that the text names, or else of the section.
func (s source) below(n *yaml.Node, text string) int {
	for _, name := range word.FindAllString(text, -1) {
		if v := within(n, name); v != nil {
			return v.Line
		}
	}
	return n.Line
}

func (s source) entry(kind, id, rest, text string) mistake {
	at := lists[kind]
	list := value(s.root, at[0])
	var last *yaml.Node // Of two with one name, the second is the mistake.
	if list != nil {
		for _, item := range list.Content {
			if v := value(item, at[1]); v != nil && v.Value == id || v == nil && id == "" {
				last = item
			}
		}
	}
	if last == nil {
		if at[0] == "agent_connections" && id == EnvironmentConnection {
			return mistake{0, "AETHERRF_MODEL_URL, _NAME or _KEY: " + text}
		}
		return mistake{0, text}
	}
	return mistake{s.below(last, rest), text}
}

// flat takes joined errors apart.
func flat(err error) []error {
	if err == nil {
		return nil
	}
	if several, ok := err.(interface{ Unwrap() []error }); ok { //nolint:errorlint // Only the outermost one is joined.
		var out []error
		for _, e := range several.Unwrap() {
			out = append(out, flat(e)...)
		}
		return out
	}
	return []error{err}
}

func (s source) explain(errs ...error) error {
	var found []mistake
	for _, joined := range errs {
		for _, err := range flat(joined) {
			found = append(found, s.locate(err))
		}
	}
	return all(found)
}
