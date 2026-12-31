// Package docs runs the samples in the documents, so that they cannot go out of date.
//
// A block of shell code is a sample if a comment stands above it:
//
//	<!-- sample, prints "held_by" -->
//
// The samples of one document run in order, in one shell, against a simulated station that
// uses the example configuration. A sample fails if a command in it fails, if a request is
// refused, or if it does not print the text in its comment.
//
// The logins that samples use are the ones that the document tells its reader to create, so
// that a step which such a login may not take fails here too. A comment marks the command:
//
//	<!-- login, sets TOKEN -->
package docs

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// documents have samples. Losing them all by accident is an error.
var documents = []string{
	"docs/CLIENTS.md",
	"docs/DECODERS.md",
	"docs/SHIPS.md",
	"docs/SENSORS.md",
	"docs/MAP.md",
	"docs/PLACE.md",
	"docs/MESH.md",
	"docs/PEOPLE.md",
	"docs/ROOT.md",
	"docs/DEVICES.md",
	"docs/PHONE_REQUESTS.md",
	"docs/HIGHLIGHTS.md",
	"docs/LOOKUP.md",
	"docs/LIBRARY.md",
	"docs/LOGS.md",
	"docs/SNAPSHOT.md",
	"docs/MODELS.md",
	"docs/DISCUSS.md",
	"docs/TOOL_SERVERS.md",
	"docs/INTERPRETATIONS.md",
	"docs/VOICE.md",
	"docs/ASK_SAMPLES.md",
	"docs/ASK_FROM_A_SERVICE.md",
	"docs/VISUALS.md",
	"docs/DASHBOARD.md",
	"docs/ON_THE_PAGE.md",
	"docs/STATION_TEXT.md",
	"docs/WEATHER_ALERTS.md",
	"docs/TELEVISION.md",
	"docs/RECORDINGS.md",
	"docs/PICTURES.md",
	"docs/OUTPUTS.md",
	"docs/START_FROM_A_SERVICE.md",
	"docs/FINDER.md",
	"docs/RECEIVERS.md",
	"docs/CHANNELS.md",
	"docs/REFRESH.md",
	"docs/SEVERAL_BROADCASTS.md",
	"docs/LIMITS.md",
	"docs/workflows/AGENTS.md",
	"docs/workflows/MANAGE.md",
	"docs/workflows/OPERATE.md",
	"docs/workflows/USE.md",
}

// usualLogins are for a document that has its reader create none, and says in words, or by a
// link, which ones it needs.
var usualLogins = map[string]string{
	"TOKEN":          "--name reader --kind standalone --scopes observe,submit,cancel,live --profiles finder",
	"MANAGER_SECRET": "--name helper --kind standalone --level manage",
	"OWNER_SECRET":   "--name me --kind owner",
}

type sample struct {
	code, prints string
}

var sampleBlock = regexp.MustCompile("(?s)<!-- sample, prints \"([^\"]+)\" -->\n+```sh\n(.*?)```")

var (
	loginBlock = regexp.MustCompile("(?s)<!-- login, sets ([A-Z_]+) -->\n+```sh\n(.*?)```")
	enrollArgs = regexp.MustCompile(`(?m)^task access:enroll -- ([^#\n]+)`)
)

// logins returns the options of the enroll command for each variable that holds a secret.
func logins(t *testing.T, doc string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(testkit.Root(), doc))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	found := loginBlock.FindAllStringSubmatch(string(raw), -1)
	if marks := strings.Count(string(raw), "<!-- login"); marks != len(found) {
		t.Fatalf("%s has %d login marks and %d logins", doc, marks, len(found))
	}
	for _, m := range found {
		args := enrollArgs.FindStringSubmatch(m[2])
		if args == nil || !strings.Contains(m[2], "export "+m[1]+"=") {
			t.Fatalf("%s: the login for %s has to enroll a client and export its secret:\n%s", doc, m[1], m[2])
		}
		out[m[1]] = args[1]
	}
	if len(found) == 0 {
		return usualLogins
	}
	return out
}

func samples(t *testing.T, doc string) []sample {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(testkit.Root(), doc))
	if err != nil {
		t.Fatal(err)
	}
	var out []sample
	for _, m := range sampleBlock.FindAllStringSubmatch(string(raw), -1) {
		out = append(out, sample{code: m[2], prints: m[1]})
	}
	if marks := strings.Count(string(raw), "<!-- sample"); marks != len(out) || marks == 0 {
		t.Fatalf("%s has %d marks and %d samples", doc, marks, len(out))
	}
	return out
}

func TestSamplesWork(t *testing.T) {
	program := filepath.Join(t.TempDir(), "aetherrf")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", program, "./cmd/aetherrf")
	build.Dir = testkit.Root()
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, doc := range documents {
		t.Run(filepath.Base(doc), func(t *testing.T) {
			t.Parallel()
			run(t, samples(t, doc), startStation(t, program, logins(t, doc)))
		})
	}
}

// run gives all samples to one shell, because later ones use the variables of earlier ones.
func run(t *testing.T, all []sample, env []string) {
	t.Helper()
	const mark = "@@ end of sample"
	// A refused request must not look like a result.
	script := "set -euo pipefail\ncurl() { command curl --fail-with-body --max-time 60 \"$@\"; }\n"
	for _, s := range all {
		script += s.code + "\necho '" + mark + "'\n"
	}
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", "-c", script)
	cmd.Dir, cmd.WaitDelay = t.TempDir(), time.Second
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	parts := strings.Split(string(out), mark+"\n")
	for i, s := range all {
		if i >= len(parts)-1 {
			t.Fatalf("this sample failed, %v:\n%s\nIt printed:\n%s", err, s.code, parts[len(parts)-1])
		}
		if !strings.Contains(parts[i], s.prints) {
			t.Errorf("this sample did not print %q:\n%s\nIt printed:\n%s", s.prints, s.code, parts[i])
		}
	}
}

// freeAddresses returns two that differ: both are taken before the first is given back.
func freeAddresses(t *testing.T) (string, string) {
	t.Helper()
	var free [2]string
	for i := range free {
		l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = l.Close() }()
		free[i] = l.Addr().String()
	}
	return free[0], free[1]
}

// startStation runs the example configuration with a simulated receiver, creates the logins with
// the station's own command, and returns the variables that the document tells readers to set.
func startStation(t *testing.T, program string, logins map[string]string) []string {
	t.Helper()
	addr, links := freeAddresses(t)
	dir := t.TempDir()
	socket := filepath.Join(dir, "s.sock")
	file := filepath.Join(testkit.Root(), "deploy/aetherrf.example.yaml")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"AETHERRF_MODE": "simulation", "AETHERRF_DATA_DIR": dir, "AETHERRF_SOCKET": socket,
		"AETHERRF_LISTEN": addr, "AETHERRF_MCP": "true",
		"AETHERRF_GUEST_LISTEN": links, "AETHERRF_GUEST_ADDRESS": "https://my-pc.example.net:8443",
		"AETHERRF_MODEL_URL": "http://model.lan:11434/v1", "AETHERRF_MODEL_NAME": "test-model",
	}
	cfg, err := config.Parse(raw, func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	voices := filepath.Join(dir, "voices")
	if err := os.Mkdir(voices, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.SpeechDir, cfg.SpeechOn = voices, true
	model := &testkit.Model{Web: new(testkit.VoicePlace).Web()}
	t.Cleanup(model.Web.Start())
	model.Serve(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, station.Options{
			Config: cfg, Receiver: simulated.New(time.Now), Host: simulated.Host{Now: time.Now}, Version: "test", Outside: model, Speech: &testkit.Speech{Hears: "What stands out?", Dir: voices}, Voices: testkit.VoicePieces(), Logger: slog.New(slog.DiscardHandler),
		})
	}()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("station: %v", err)
		}
	})
	owner := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", socket)
	}}}
	waitForFirstScans(t, owner, addr)
	vars := []string{"AETHERRF=http://" + addr, "ROOT_CODE=" + rootCode(t, owner)}
	owns := append(os.Environ(), "AETHERRF_CONFIG="+file)
	for k, v := range env {
		owns = append(owns, k+"="+v)
	}
	for name, args := range logins {
		vars = append(vars, name+"="+enroll(t, program, owns, args))
	}
	return vars
}

// rootCode is what "task root:setup" puts into its link. It changes nothing until somebody uses it.
func rootCode(t *testing.T, owner *http.Client) string {
	t.Helper()
	resp, err := owner.Post("http://localhost/v1/admin/root/setup-code", "application/json", strings.NewReader(`{"lasts":"usual"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	var made struct{ Code string }
	if err := json.NewDecoder(resp.Body).Decode(&made); err != nil || made.Code == "" {
		t.Fatalf("no code for root: %s, %v", resp.Status, err)
	}
	return made.Code
}

// waitForFirstScans waits until every duty has run once, so that there is something to read.
func waitForFirstScans(t *testing.T, owner *http.Client, addr string) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		var found struct{ Observations []struct{} }
		resp, err := owner.Get("http://localhost/v1/observations")
		if err != nil {
			continue
		}
		err = json.NewDecoder(resp.Body).Decode(&found)
		_ = resp.Body.Close()
		if err != nil || len(found.Observations) < 4 {
			continue
		}
		if resp, err = http.Get("http://" + addr + "/v1/health"); err == nil {
			_ = resp.Body.Close()
			return
		}
	}
	t.Fatal("the station did not get ready")
}

func enroll(t *testing.T, program string, env []string, args string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), program, append([]string{"enroll"}, strings.Fields(args)...)...)
	cmd.Env = env
	raw, err := cmd.Output()
	var client struct{ Secret string }
	if err != nil || json.Unmarshal(raw, &client) != nil || client.Secret == "" {
		t.Fatalf("enroll %s: %s, %v", args, raw, err)
	}
	return client.Secret
}
