package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	"go.yaml.in/yaml/v3"

	contract "github.com/lithix-src/aetherrf/api/mcp"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/processing"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	submit = "aetherrf_submit_scan"
	// key is made for each reading of a method, so that no two scans share one.
	key = "idempotency_key"
	// most is how many characters an owner's method may have, so that a small model can read it.
	most = 6000
)

// tool is what the contract says about the arguments of a tool.
type tool struct {
	required []string
	names    map[string]*jsonschema.Schema
	partial  *jsonschema.Resolved // Without the required ones, because a step may leave them to be filled in.
}

// tools reads the contract once. An error is a mistake in this program.
var tools = sync.OnceValues(func() (map[string]tool, error) {
	var doc struct{ Read, Find, Lookup, Library, Logs, Visuals, Operate, Manage []map[string]any }
	if err := yaml.Unmarshal(contract.Document(), &doc); err != nil {
		return nil, err
	}
	out := map[string]tool{}
	for _, t := range slices.Concat(doc.Read, doc.Find, doc.Lookup, doc.Library, doc.Logs, doc.Visuals, doc.Operate, doc.Manage) {
		raw, err := json.Marshal(t["inputSchema"])
		if err != nil {
			return nil, err
		}
		var s jsonschema.Schema
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		one := tool{required: s.Required, names: s.Properties}
		s.Required = nil
		if one.partial, err = s.Resolve(nil); err != nil {
			return nil, err
		}
		out[fmt.Sprint(t["name"])] = one
	}
	return out, nil
})

// Check says what is wrong with a library. has reports whether the station has a recipe.
func (l Library) Check(has func(recipe string) bool) error {
	known, err := tools()
	if err != nil {
		return err
	}
	var errs []error
	seen := map[string]bool{}
	for _, m := range l {
		fail := func(format string, args ...any) {
			errs = append(errs, fmt.Errorf("scan_library %q: "+format, append([]any{m.ID}, args...)...))
		}
		if !profile.ValidSlug(m.ID) {
			fail("id is missing or not a lowercase slug")
		}
		if seen[m.ID] {
			fail("this id is there twice")
		}
		seen[m.ID] = true
		m.check(fail)
		for _, r := range m.Recipes {
			if !has(r) {
				fail("recipe %q is neither in profiles nor in the finder", r)
			}
		}
		for i, s := range m.Steps {
			s.check(known, m.Recipes, func(format string, args ...any) { fail("step %d: "+format, append([]any{i + 1}, args...)...) })
		}
		for _, id := range m.SeeAlso {
			if _, ok := With(l).Of(id); !ok {
				fail("see_also: there is no method %q", id)
			}
		}
	}
	return errors.Join(errs...)
}

func (m Method) check(fail func(string, ...any)) {
	for name, text := range map[string]string{
		"title": m.Title, "use_when": m.UseWhen, "needs": m.Needs, "time": m.Time, "complete_when": m.Complete, "cannot_tell": m.CannotTell,
	} {
		if strings.TrimSpace(text) == "" {
			fail("%s is missing", name)
		}
	}
	if len(m.Steps) == 0 || len(m.Results) == 0 {
		fail("it needs at least one step and one result")
	}
	for i, r := range m.Results {
		if r.See == "" || r.Means == "" || r.Then == "" {
			fail("result %d needs see, means and then", i+1)
		}
	}
	for _, id := range m.Signals {
		if !slices.ContainsFunc(finder.Entries, func(e finder.Entry) bool { return e.ID == id }) {
			fail("signals: the finder has no entry %q", id)
		}
	}
	if m.Processing != "" {
		if _, ok := processing.Of(m.Processing); !ok {
			fail("processing: there is no %q", m.Processing)
		}
	}
	if m.Tried != (Tried{}) && (!slices.Contains([]string{"yes", "partly", "no"}, m.Tried.WithRadio) || m.Tried.Detail == "") {
		fail("tried needs with_radio, which is yes, partly or no in quotes, and detail")
	}
	if raw, err := json.Marshal(m); err != nil || len(raw) > most {
		fail("it is too long for a small model: at most %d characters", most)
	}
}

func (s Step) check(known map[string]tool, recipes []string, fail func(string, ...any)) {
	if s.Do == "" {
		fail("do is missing")
	}
	if s.Tool == "" {
		if len(s.Arguments)+len(s.FillIn) > 0 {
			fail("it has arguments and no tool")
		}
		return
	}
	t, ok := known[s.Tool]
	if !ok {
		fail("there is no tool %q", s.Tool)
		return
	}
	raw, err := json.Marshal(s.Arguments)
	given := map[string]any{}
	if err == nil && s.Arguments != nil {
		err = json.Unmarshal(raw, &given)
	}
	if err == nil {
		err = t.partial.Validate(given)
	}
	if err != nil {
		fail("arguments: %v", err)
	}
	for name := range s.FillIn {
		if t.names[name] == nil {
			fail("fill_in: %s has no argument %q", s.Tool, name)
		}
	}
	for _, name := range t.required {
		if given[name] == nil && s.FillIn[name] == "" && (s.Tool != submit || name != key) {
			fail("%s needs %q, in arguments or in fill_in", s.Tool, name)
		}
	}
	if given[key] != nil {
		fail("leave out %s: each reading of the method gets a new one", key)
	}
	if id, ok := given["profile_id"].(string); ok && s.Scans() && !slices.Contains(recipes, id) {
		fail("name %q in recipes too", id)
	}
}
