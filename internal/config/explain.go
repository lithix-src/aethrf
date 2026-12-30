package config

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// formatVersion is the number of the format that this program reads.
const formatVersion = 1

// mistake is something wrong in the file. Line is 0 if nothing in the file is to blame.
type mistake struct {
	line int
	text string
}

func (m mistake) Error() string {
	if m.line == 0 {
		return m.text
	}
	return fmt.Sprintf("line %d: %s", m.line, m.text)
}

// all joins mistakes, first line first.
func all(found []mistake) error {
	slices.SortStableFunc(found, func(a, b mistake) int { return cmp.Compare(a.line, b.line) })
	var errs []error
	for _, m := range found {
		errs = append(errs, m)
	}
	return errors.Join(errs...)
}

// read decodes the file. It names every setting that does not exist and every value that is of
// the wrong kind, each with its line. The node is what the lines of later mistakes come from.
func read(data []byte, into *file) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, inYAML(err, data)
	}
	if len(doc.Content) == 0 {
		return &yaml.Node{}, nil
	}
	root := doc.Content[0]
	if n := value(root, "version"); n != nil {
		number, err := strconv.Atoi(n.Value)
		if err != nil || number < 1 {
			return nil, mistake{n.Line, fmt.Sprintf("version %q must be %d", n.Value, formatVersion)}
		}
		if number > formatVersion {
			return nil, mistake{n.Line, fmt.Sprintf("version %d is the format of a newer AetherRF, and this one reads %d. Update AetherRF", number, formatVersion)}
		}
	}
	var found []mistake
	unknown(root, reflect.TypeFor[file](), "", &found)
	var wrong *yaml.TypeError
	if err := root.Decode(into); errors.As(err, &wrong) {
		for _, text := range wrong.Errors {
			if !strings.Contains(text, "already defined") { // Found above.
				found = append(found, inValue(text))
			}
		}
	} else if err != nil {
		found = append(found, inValue(strings.TrimPrefix(err.Error(), "yaml: ")))
	}
	return root, all(found)
}

var atLine = regexp.MustCompile(`^(?:yaml: )?line (\d+): (?s:(.*))$`)

func split(text string) mistake {
	if m := atLine.FindStringSubmatch(text); m != nil {
		line, _ := strconv.Atoi(m[1])
		return mistake{line, m[2]}
	}
	return mistake{0, text}
}

// inYAML explains a file that is no YAML. The reader often notices only one line later, so a tab
// is looked for in the file itself.
func inYAML(err error, data []byte) error {
	for i, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimLeft(line, " "), "\t") && strings.TrimSpace(line) != "" {
			return mistake{i + 1, "there is a tab at the start. Use spaces"}
		}
	}
	m := split(err.Error())
	m.text = "this is no valid YAML, here or just before: " + strings.TrimPrefix(m.text, "yaml: ")
	return m
}

var wrongKind = regexp.MustCompile("^cannot unmarshal !!(\\S+)(?: `(.*)`)? into (.*)$")

// inValue puts what the YAML package says into words for people.
func inValue(text string) mistake {
	at := split(text)
	m := wrongKind.FindStringSubmatch(at.text)
	if m == nil {
		return at
	}
	what := strconv.Quote(m[2])
	switch m[1] {
	case "map":
		what = "this section"
	case "seq":
		what = "this list"
	}
	switch kind := m[3]; {
	case strings.HasPrefix(kind, "int"):
		at.text = what + " must be a whole number"
	case kind == "bool":
		at.text = what + " must be true or false"
	case kind == "string" || strings.HasSuffix(kind, ".Class"):
		at.text = what + " must be a text"
	case strings.HasPrefix(kind, "[]"):
		at.text = what + " must be a list: one entry for each line, with a - in front"
	default:
		at.text = what + " must be a section, with settings of its own below"
	}
	return at
}

// wrong is a mistake that a type finds in its own value. The reader goes on to the next one.
func wrong(n *yaml.Node, format string, args ...any) error {
	return &yaml.TypeError{Errors: []string{mistake{n.Line, fmt.Sprintf(format, args...)}.Error()}}
}

// settings are the names that a section takes. Rest is the type of any other one, if they are free.
func settings(t reflect.Type) (names map[string]reflect.Type, rest reflect.Type) {
	names = map[string]reflect.Type{}
	for i := range t.NumField() {
		f := t.Field(i)
		name, flags, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		switch {
		case name == "-":
		case strings.Contains(flags, "inline") && f.Type.Kind() == reflect.Map:
			rest = f.Type.Elem()
		case strings.Contains(flags, "inline"):
			inner, _ := settings(f.Type)
			for k, v := range inner {
				names[k] = v
			}
		case name != "":
			names[name] = f.Type
		}
	}
	return names, rest
}

// plain looks through pointers, and is nil for a type that reads its value itself.
func plain(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if reflect.PointerTo(t).Implements(reflect.TypeFor[yaml.Unmarshaler]()) {
		return nil
	}
	return t
}

// unknown finds settings that do not exist, and those that are there twice.
func unknown(n *yaml.Node, t reflect.Type, path string, found *[]mistake) {
	if n.Kind == yaml.AliasNode {
		return // Looked at where it is defined.
	}
	if t = plain(t); t == nil {
		return
	}
	switch {
	case t.Kind() == reflect.Slice && n.Kind == yaml.SequenceNode:
		for _, item := range n.Content {
			unknown(item, t.Elem(), path, found)
		}
	case t.Kind() == reflect.Struct && n.Kind == yaml.MappingNode:
		names, rest := settings(t)
		seen := map[string]int{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, inner := n.Content[i], n.Content[i+1]
			if first, twice := seen[key.Value]; twice {
				*found = append(*found, mistake{key.Line, fmt.Sprintf("%q is there twice, also on line %d", path+key.Value, first)})
				continue
			}
			seen[key.Value] = key.Line
			if of, ok := names[key.Value]; ok {
				unknown(inner, of, path+key.Value+".", found)
			} else if rest == nil && key.Tag != "!!merge" {
				*found = append(*found, mistake{key.Line, fmt.Sprintf("there is no setting %q. %s", path+key.Value, meant(key.Value, path, names))})
			}
		}
	}
}

// meant says what someone probably wanted who wrote a name that does not exist.
func meant(name, path string, here map[string]reflect.Type) string {
	best, off := "", len(name)/3+1
	for _, k := range sorted(here) {
		if d := distance(name, k); d < off {
			best, off = k, d
		}
	}
	if best == "" { // Something left out, as in bin_width for bin_width_hz.
		for _, k := range sorted(here) {
			if len(name) > 3 && (strings.HasPrefix(k, name) || strings.HasPrefix(name, k)) {
				best = k
			}
		}
	}
	if best != "" {
		return fmt.Sprintf("Did you mean %q?", best)
	}
	if other := elsewhere(name, reflect.TypeFor[file](), ""); other != "" && other != path+name {
		return fmt.Sprintf("It belongs into its section, as %q", other)
	}
	return "docs/CONFIGURATION.md has all that this version knows"
}

// elsewhere is the place of a setting in the sections that are there once.
func elsewhere(name string, t reflect.Type, path string) string {
	if t = plain(t); t == nil || t.Kind() != reflect.Struct {
		return ""
	}
	names, _ := settings(t)
	if _, ok := names[name]; ok {
		return path + name
	}
	for _, k := range sorted(names) {
		if at := elsewhere(name, names[k], path+k+"."); at != "" {
			return at
		}
	}
	return ""
}

func sorted(names map[string]reflect.Type) []string {
	var out []string
	for k := range names {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// distance is how many letters have to be changed, added or removed to get from a to b. Two that
// changed places count once.
func distance(a, b string) int {
	rows := make([][]int, len(a)+1)
	for i := range rows {
		rows[i] = make([]int, len(b)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(a)][len(b)]
}
