package docs

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/outputs"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// These are not outputs, with the reason. Everything else that can be read has to belong to one.
var notOutputs = map[string]string{
	"/v1/health":    "whether it runs",
	"/v1/station":   "its state, for the program and not as a result",
	"/v1/receivers": "its radios, for the program and not as a result",
	"/v1/together":  "whether something can be received, and nothing received",
	"/v1/me":        "about the login",
	"/v1/outputs":   "the list itself",
	"/v1/root":      "whether an owner's rights are unlocked",
	"/v1/limits":    "how much the station may do",
	"/v1/voice":     "whether the station can hear and speak",
	"/v1/discussions/{discussion_id}/questions/{number}/speech": "an answer read aloud, and nothing that was received",
	"/v1/capabilities":                       "what recipes and levels exist",
	"/v1/profiles":                           "recipes to choose from",
	"/v1/profiles/{profile_id}/estimate":     "the cost of a scan",
	"/v1/duties":                             "the schedule",
	"/v1/jobs":                               "work, whose result is a record",
	"/v1/jobs/{job_id}":                      "work, whose result is a record",
	"/v1/grants/{grant_id}":                  "about access",
	"/v1/visuals":                            "picks among outputs",
	"/v1/dashboard":                          "how the first page is arranged, over results that are outputs themselves",
	"/v1/voice/sample":                       "a sentence of the station, to choose a voice",
	"/v1/dashboard/speech":                   "the summary of a view read aloud, and nothing that was received",
	"/v1/dashboard/changes":                  "who arranged the first page",
	"/v1/page":                               "what the page can show and do, and no result",
	"/v1/channels":                           "picks among signals and records that are outputs themselves",
	"/v1/situation":                          "one line each about results that are outputs themselves",
	"/v1/place":                              "where the people are, and nothing received",
	"/v1/people":                             "where people are, and nothing received",
	"/v1/place/around":                       "distances to results that are outputs themselves",
	"/v1/mesh":                               "what other sources say, which is no record of this station",
	"/v1/me/device/requests":                 "what a phone is asked for, and nothing received",
	"/v1/device-logins/{client_id}/requests": "what was asked of a phone, whose report is the result",
	"/v1/logs":                               "what failed, and no result",
	"/v1/logs/problems":                      "what failed, and no result",
	"/v1/processing":                         "knowledge about the station, the same everywhere",
	"/v1/bands":                              "a table of knowledge, the same everywhere",
	"/v1/refresh":                            "how current everything is, and pointers to records",
	"/v1/finder":                             "a table to choose from",
	"/v1/library":                            "instructions for tasks",
	"/v1/library/{method_id}":                "instructions for tasks",
	"/v1/kinds":                              "a table of knowledge, the same everywhere",
	"/v1/kinds/{kind_id}":                    "a table of knowledge, the same everywhere",
}

var notOutputTools = map[string]string{
	"aetherrf_get_status":        "the station's state",
	"aetherrf_list_outputs":      "the list itself",
	"aetherrf_check_together":    "whether something can be received",
	"aetherrf_read_limits":       "how much the station may do",
	"aetherrf_list_profiles":     "recipes to choose from",
	"aetherrf_estimate_scan":     "the cost of a scan",
	"aetherrf_read_jobs":         "work, whose result is a record",
	"aetherrf_read_bands":        "a table of knowledge",
	"aetherrf_find_signals":      "a table to choose from",
	"aetherrf_describe_page":     "what the page can show and do",
	"aetherrf_read_mesh":         "what other sources say, which is no record of this station",
	"aetherrf_list_channels":     "picks among signals and records",
	"aetherrf_read_logs":         "what failed, and no result",
	"aetherrf_read_processing":   "knowledge about the station",
	"aetherrf_read_library":      "instructions for tasks",
	"aetherrf_read_surroundings": "distances from the people to results that are outputs themselves",
	"aetherrf_read_refresh":      "how current everything is, and pointers to records",
}

// Lines of the live stream about the stream itself. The status line also has what an FM station says,
// and the names of television programs.
var notOutputLines = []string{"end"}

// operation is what these tests need of one in the contract.
type operation struct {
	tier  string
	media []string
}

// contract reads every operation, as "GET /v1/…".
func contract(t *testing.T) map[string]operation {
	t.Helper()
	parts := map[string]map[string]map[string]any{}
	var main struct {
		Paths map[string]map[string]string `yaml:"paths"`
	}
	if err := yaml.Unmarshal([]byte(text(t, "api/openapi.yaml")), &main); err != nil {
		t.Fatal(err)
	}
	out := map[string]operation{}
	for path, ref := range main.Paths {
		file, name, _ := strings.Cut(ref["$ref"], "#/")
		if parts[file] == nil {
			var part map[string]map[string]any
			if err := yaml.Unmarshal([]byte(text(t, filepath.Join("api", file))), &part); err != nil {
				t.Fatal(err)
			}
			parts[file] = part
		}
		for method, raw := range parts[file][name] {
			o, ok := raw.(map[string]any)
			if !ok || o["x-aetherrf-tier"] == nil {
				continue
			}
			one := operation{tier: o["x-aetherrf-tier"].(string)}
			answers, _ := o["responses"].(map[string]any)
			for status, a := range answers {
				if a, ok := a.(map[string]any); ok && strings.HasPrefix(status, "2") {
					content, _ := a["content"].(map[string]any)
					for media := range content {
						one.media = append(one.media, media)
					}
				}
			}
			out[strings.ToUpper(method)+" "+path] = one
		}
	}
	if len(out) < 70 {
		t.Fatalf("found only %d operations", len(out))
	}
	return out
}

// Whoever adds something to read decides whether services have to hear of it.
func TestWhatCanBeReadBelongsToAnOutput(t *testing.T) {
	paths, tools := map[string]bool{}, map[string]bool{}
	for _, o := range outputs.All {
		for _, d := range o.Data {
			paths[d.Path], tools[d.Tool] = true, true
		}
	}
	const advice = "Put it in internal/outputs, or in this test with the reason why it is none"
	operations := contract(t)
	for name, o := range operations {
		path, reads := strings.CutPrefix(name, "GET ")
		if !reads || o.tier == "admin" {
			continue
		}
		if paths[path] == (notOutputs[path] != "") {
			t.Errorf("%s belongs to an output: %v, and is said to be none: %v. %s", name, paths[path], notOutputs[path] != "", advice)
		}
	}
	for path := range notOutputs {
		if _, ok := operations["GET "+path]; !ok {
			t.Errorf("%s is not in the contract any more", path)
		}
	}
	known := map[string]bool{}
	for _, tool := range testkit.ContractTools(t) {
		known[tool.Name] = true
		if tool.Needs == "observe" && tools[tool.Name] == (notOutputTools[tool.Name] != "") {
			t.Errorf("%s belongs to an output: %v, and is said to be none: %v. %s", tool.Name, tools[tool.Name], notOutputTools[tool.Name] != "", advice)
		}
	}
	for name := range notOutputTools {
		if !known[name] {
			t.Errorf("%s is no tool any more", name)
		}
	}
}

// What a record holds and what a live stream sends are outputs, too.
func TestRecordsAndLiveLinesBelongToAnOutput(t *testing.T) {
	var holds, lines []string
	for _, o := range outputs.All {
		holds = append(holds, o.Holds...)
		for _, d := range o.Data {
			if d.When == outputs.Live {
				lines = append(lines, d.Field)
			}
		}
	}
	var schemas struct {
		Output struct {
			Enum []string `yaml:"enum"`
		} `yaml:"Output"`
	}
	raw := text(t, "api/schemas/live.yaml")
	if err := yaml.Unmarshal([]byte(raw), &schemas); err != nil || len(schemas.Output.Enum) == 0 {
		t.Fatalf("no values of holds: %v", err)
	}
	for _, name := range schemas.Output.Enum {
		if !slices.Contains(holds, name) {
			t.Errorf("no output says that a record holds %s", name)
		}
	}
	sent := regexp.MustCompile(`type: \{ type: string, const: ([a-z_]+) \}`).FindAllStringSubmatch(raw, -1)
	if len(sent) < 7 {
		t.Fatalf("found only %d types of live lines", len(sent))
	}
	for _, m := range sent {
		if slices.Contains(lines, m[1]) == slices.Contains(notOutputLines, m[1]) {
			t.Errorf("the live lines %s belong to no output, or are on both lists", m[1])
		}
	}
}

// An output leads to what is there, and the guide shows it at work.
func TestEveryOutputLeadsSomewhere(t *testing.T) {
	operations := contract(t)
	guide := text(t, "docs/OUTPUTS.md")
	tools := map[string]bool{"": true}
	for _, tool := range testkit.ContractTools(t) {
		tools[tool.Name] = true
	}
	for _, o := range outputs.All {
		_, section, found := strings.Cut(guide, "\n### "+o.Name+"\n")
		if section, _, _ = strings.Cut(section, "\n### "); !found || !strings.Contains(section, "<!-- sample, prints") {
			t.Errorf("docs/OUTPUTS.md has no section %s with a sample", o.Name)
		}
		for _, d := range o.Data {
			op, ok := operations[d.Method+" "+d.Path]
			if !ok || !slices.Contains(op.media, d.Media) || !tools[d.Tool] {
				t.Errorf("%s: %+v does not fit the contract, which has %v", o.Name, d, op.media)
			}
			// A sample may have a variable or a number where the contract has a name.
			if !anyValue(d.Path).MatchString(section) {
				t.Errorf("the section %s in docs/OUTPUTS.md does not show %s", o.Name, d.Path)
			}
		}
	}
}

func anyValue(path string) *regexp.Regexp {
	named := regexp.MustCompile(`\\\{[^}]*\\\}`)
	return regexp.MustCompile(named.ReplaceAllString(regexp.QuoteMeta(path), `[^/\s]+`) + `(?:[^/a-z_-]|$)`)
}

// The brief is pasted into other systems, where nobody would notice a wrong name.
func TestTheBriefNamesWhatIsThere(t *testing.T) {
	brief := text(t, "docs/workflows/SERVICE_BRIEF.md")
	operations := contract(t)
	named := regexp.MustCompile(`\b(GET|POST|PUT|DELETE) (/v1/[a-z_/{}.]+)`).FindAllStringSubmatch(brief, -1)
	if len(named) < 12 {
		t.Errorf("the brief names only %d operations", len(named))
	}
	short := regexp.MustCompile(`\{[^}]*\}`)
	there := map[string]bool{}
	for name := range operations {
		there[short.ReplaceAllString(name, "{}")] = true
	}
	for _, m := range named {
		if name := m[1] + " " + strings.TrimRight(m[2], "."); !there[short.ReplaceAllString(name, "{}")] {
			t.Errorf("the brief names %s, which is not in the contract", name)
		}
	}
	tools := map[string]bool{}
	for _, tool := range testkit.ContractTools(t) {
		tools[tool.Name] = true
	}
	for _, name := range regexp.MustCompile(`\baetherrf_[a-z_]+\b`).FindAllString(brief, -1) {
		if !tools[name] {
			t.Errorf("the brief names the tool %s, which is not there", name)
		}
	}
	_, today, _ := strings.Cut(brief, "Today: ")
	today, _, _ = strings.Cut(today, ".")
	if named := strings.Fields(strings.ReplaceAll(today, ",", " ")); !slices.Equal(slices.Sorted(slices.Values(named)), slices.Sorted(slices.Values(outputs.Names()))) {
		t.Errorf("the brief lists %v, and there are %v", named, outputs.Names())
	}
	for _, must := range []string{"GET /v1/outputs", "outputs_revision", "aetherrf_list_outputs"} {
		if !strings.Contains(brief, must) {
			t.Errorf("the brief does not say %s", must)
		}
	}
}

// Whoever adds a class says what a job for it needs.
func TestTheGuideSaysHowToStartEachOutput(t *testing.T) {
	guide := text(t, "docs/START_FROM_A_SERVICE.md")
	_, table, _ := strings.Cut(guide, "| Output | Job")
	table, _, _ = strings.Cut(table, "\n\n")
	for _, o := range outputs.All {
		if o.Classes != nil && !strings.Contains(table, "`"+o.Name+"`") {
			t.Errorf("docs/START_FROM_A_SERVICE.md does not say how to start %s", o.Name)
		}
	}
}
