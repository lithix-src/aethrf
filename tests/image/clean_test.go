// Package image tests what `task image:clean` removes from a container engine that other projects may use
// too. The engine is a stand-in that lists made-up build cache and writes down what it is asked to remove.
package image

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

const (
	goBuild  = `mount / from exec /bin/sh -c CGO_ENABLED=0     go build -o /out/aetherrf ./cmd/aetherrf`
	download = `mount / from exec /bin/sh -c go mod download`
	config   = `[stage-4 5/7] COPY config/station.yaml /etc/aetherrf/aetherrf.yaml`

	dockerfile = `FROM golang AS build
COPY go.mod go.sum ./
RUN go mod download
COPY internal ./internal
RUN CGO_ENABLED=0 \
    go build -o /out/aetherrf ./cmd/aetherrf
FROM ubuntu
COPY --from=build /out/aetherrf /usr/bin/aetherrf
COPY ${CONFIG} /etc/aetherrf/aetherrf.yaml
`
)

// A record of the build cache. The minute says when it was made.
type record struct {
	id, parent string
	minute     int
	text       string
}

// What one build of the station leaves, on top of a downloaded base image.
var base = []record{
	{"golang", "", 0, "pulled from docker.io/library/golang:1.27.5@sha256:1"},
	{"mod", "golang", 1, "[build 2/5] COPY go.mod go.sum ./"},
	{"download", "mod", 1, download},
	{"source1", "download", 1, "[build 4/5] COPY internal ./internal"},
	{"build1", "source1", 1, goBuild},
}

// What the next build adds after a change to the code.
var update = []record{
	{"source2", "download", 2, "[build 4/5] COPY internal ./internal"},
	{"build2", "source2", 2, goBuild},
}

func render(records []record, parents string) string {
	var b strings.Builder
	for _, r := range records {
		fmt.Fprintf(&b, "ID:           %s\n", r.id)
		if r.parent != "" {
			fmt.Fprintf(&b, parents, r.parent)
		}
		fmt.Fprintf(&b, "Created at:   2026-12-28 00:%02d:17.28 +0000 UTC\nMutable:      false\nReclaimable:  true\n"+
			"Shared:       false\nSize:         10MB\nDescription:  %s\nUsage count:  1\n\n", r.minute, r.text)
	}
	return b.String() + "Shared:\t\t0B\nTotal:\t\t10MB\n"
}

// clean runs the script and returns every change that it asked the engine for, and what it printed.
func clean(t *testing.T, cache, failing string) (changes []string, output string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("cache", cache)
	log := write("log", "")
	write("docker", `#!/bin/sh
case "$*" in
"`+failing+`"*) echo "engine says no" >&2; exit 1 ;;
"buildx du --verbose") cat "`+dir+`/cache" ;;
*) echo "$*" >> "`+log+`" ;;
esac
`)
	cmd := exec.Command("sh", filepath.Join(testkit.Root(), "tools", "image-clean", "clean.sh"), write("Dockerfile", dockerfile))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n"), string(out)
}

const pruneImages = "image prune --force --filter label=org.opencontainers.image.title=aetherrf"

func expect(t *testing.T, changes []string, ids ...string) {
	t.Helper()
	want := []string{pruneImages}
	for _, id := range ids {
		want = append(want, "buildx prune --all --force --filter id="+id)
	}
	if !reflect.DeepEqual(changes, want) {
		t.Errorf("asked for\n%s\nwant\n%s", strings.Join(changes, "\n"), strings.Join(want, "\n"))
	}
}

const newParents, oldParents = "Parents:\n - %s\n", "Parent:       %s\n"

func join(lists ...[]record) (all []record) {
	for _, l := range lists {
		all = append(all, l...)
	}
	return all
}

func TestTheFirstBuildLosesNothing(t *testing.T) {
	changes, _ := clean(t, render(base, newParents), "none")
	expect(t, changes)
}

// Only the newest build of a step stays. What depends on another step goes before it.
func TestAnEarlierBuildIsRemoved(t *testing.T) {
	for _, parents := range []string{newParents, oldParents} {
		changes, out := clean(t, render(join(base, update), parents), "none")
		expect(t, changes, "build1", "source1")
		if !strings.Contains(out, "20 MB") {
			t.Errorf("does not say how much it removed: %s", out)
		}
	}
}

func TestOtherProjectsAreLeftAlone(t *testing.T) {
	changes, _ := clean(t, render(join(base, update, []record{
		{"old-golang", "", 0, "pulled from docker.io/library/golang:1.26@sha256:2"},
		{"their-source1", "golang", 1, "[build 4/5] COPY internal ./internal"},
		{"their-build1", "their-source1", 1, "mount / from exec /bin/sh -c go build -o /out/soma"},
		{"their-source2", "golang", 2, "[build 4/5] COPY internal ./internal"},
		{"their-build2", "their-source2", 2, "mount / from exec /bin/sh -c go build -o /out/soma"},
	}), newParents), "none")
	expect(t, changes, "build1", "source1")
}

// A step that another project builds on is not only ours.
func TestASharedStepStays(t *testing.T) {
	changes, _ := clean(t, render(join(base, update, []record{
		{"theirs", "source1", 1, "mount / from exec /bin/sh -c make soma"},
	}), newParents), "none")
	expect(t, changes, "build1")
}

// A new step in the Dockerfile changes the numbers of the others.
func TestStepsAreRecognizedByWhatTheyDo(t *testing.T) {
	changes, _ := clean(t, render(join(base, []record{
		{"source2", "download", 2, "[linux/amd64 build 5/6] COPY internal ./internal"},
		{"build2", "source2", 2, goBuild},
	}), newParents), "none")
	expect(t, changes, "build1", "source1")
}

// The example configuration is copied in until someone has their own.
func TestAnotherConfigurationReplacesTheEarlierOne(t *testing.T) {
	changes, _ := clean(t, render(join(base, []record{
		{"example", "golang", 1, "[stage-4 5/7] COPY deploy/aetherrf.example.yaml /etc/aetherrf/aetherrf.yaml"},
		{"own", "golang", 2, config},
	}), newParents), "none")
	expect(t, changes, "example")
}

func TestAStepThatTheDockerfileNoLongerHasIsRemoved(t *testing.T) {
	changes, _ := clean(t, render(join(base, []record{
		{"config", "golang", 1, config},
		{"gone", "golang", 1, "mount / from exec /bin/sh -c go build -tags old -o /out/aetherrf ./cmd/aetherrf"},
	}), newParents), "none")
	expect(t, changes, "gone")
}

// The station is running by then, so a failure here is only reported.
func TestAFailureDoesNotStopTheRest(t *testing.T) {
	cache := render(join(base, update), newParents)
	changes, out := clean(t, cache, "image prune")
	if len(changes) != 2 || !strings.Contains(out, "engine says no") {
		t.Errorf("asked for %q and said %q", changes, out)
	}
	changes, out = clean(t, cache, "buildx du")
	expect(t, changes)
	if !strings.Contains(out, "engine says no") {
		t.Errorf("hides the failure: %q", out)
	}
}

// Cleaning comes last, once the new station answers. Until then the earlier image is kept.
func TestStartingAStationCleansUpAfterwards(t *testing.T) {
	for file, starts := range map[string]string{"station.yml": "docker compose up", "demo.yml": "{{.DEMO}} up"} {
		raw, err := os.ReadFile(filepath.Join(testkit.Root(), "taskfiles", file))
		if err != nil {
			t.Fatal(err)
		}
		var f struct {
			Tasks map[string]yaml.Node `yaml:"tasks"`
		}
		var up struct {
			Cmds []yaml.Node `yaml:"cmds"`
		}
		if err := yaml.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		node := f.Tasks["up"]
		if err := node.Decode(&up); err != nil {
			t.Fatal(err)
		}
		started, cleaned := -1, -1
		for i, c := range up.Cmds {
			text, _ := yaml.Marshal(&c)
			if strings.Contains(string(text), starts) {
				started = i
			}
			if strings.Contains(string(text), ":image:clean") {
				cleaned = i
			}
		}
		if started < 0 || cleaned < started {
			t.Errorf("%s: starts at step %d and cleans at step %d", file, started, cleaned)
		}
	}
}

// Task hands what follows "--" to every task that a command runs. `task phone:direct -- NAME` builds too, and
// Docker would take the name for a service.
func TestBuildingIgnoresWhatWasMeantForAnotherTask(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(testkit.Root(), "taskfiles", "image.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "CLI_ARGS") {
		t.Error("the build takes arguments")
	}
}
