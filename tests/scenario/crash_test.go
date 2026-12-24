package scenario

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const crashEnv = "AETHERRF_TEST_CRASH_DIR"

// TestMain lets this binary act as a real daemon, so that a test can kill it.
func TestMain(m *testing.M) {
	if dir := os.Getenv(crashEnv); dir != "" {
		os.Exit(crashDaemon(dir))
	}
	os.Exit(m.Run())
}

func crashDaemon(dir string) int {
	cfg, err := config.Parse([]byte(`
station_id: crash-test
mode: hackrf
data_dir: `+dir+`
heartbeat: 1s
profiles:
  - id: fm
    class: spectrum_sweep
    max_duration: 1s
    spectrum_sweep: { start_hz: 88000000, stop_hz: 108000000, bin_width_hz: 100000 }
duties:
  - { id: fm, profile: fm, cadence: 1s }
`), func(string) string { return "" })
	if err != nil {
		slog.Error("config", "err", err)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	err = daemon.Run(ctx, station.Options{
		Config: cfg, Version: "crash-test", Logger: slog.New(slog.NewTextHandler(os.Stderr, nil)),
		Receiver: &testkit.Receiver{AsMode: evidence.ModeHackRF, Now: time.Now, Took: 500 * time.Millisecond},
	})
	if err != nil {
		slog.Error("daemon", "err", err)
		return 1
	}
	return 0
}

type process struct {
	t    *testing.T
	cmd  *exec.Cmd
	http *http.Client
}

func spawn(t *testing.T, dir string) *process {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), crashEnv+"="+dir)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	sock := filepath.Join(dir, "aetherrf.sock")
	p := &process{t: t, cmd: cmd, http: &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", sock)
		},
	}}}
	p.until("the station answers", func() bool { return p.get("/v1/health", nil) })
	return p
}

func (p *process) get(path string, out any) bool {
	resp, err := p.http.Get("http://localhost" + path)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		return false
	}
	testkit.CheckResponse(p.t, resp.Request, resp.StatusCode, resp.Header, body)
	return out == nil || json.Unmarshal(body, out) == nil
}

func (p *process) until(what string, ok func() bool) {
	p.t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	p.t.Fatalf("timed out waiting until %s", what)
}

func (p *process) observations() []testkit.Observation {
	var out struct{ Observations []testkit.Observation }
	p.get("/v1/observations?limit=1000", &out)
	return out.Observations
}

// A real process, a real socket and a real kill -9, while an observation is running.
func TestA_KillMinusNine(t *testing.T) {
	testkit.Validator(t)
	dir := t.TempDir()
	first := spawn(t, dir)
	first.until("two observations exist", func() bool { return len(first.observations()) >= 2 })
	first.until("an observation is running", func() bool {
		var s testkit.StationStatus
		return first.get("/v1/station", &s) && s.Receiver.ActiveJobID != ""
	})
	before := first.observations()
	if err := first.cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = first.cmd.Wait()
	killed := time.Now()
	time.Sleep(1500 * time.Millisecond)

	second := spawn(t, dir)
	second.until("the duty resumed", func() bool {
		o := second.observations()
		return len(o) > 0 && o[0].StartedAt.After(killed)
	})
	after := second.observations()
	kept := map[string]bool{}
	for _, o := range after {
		kept[o.ID] = true
	}
	for _, o := range before {
		if !kept[o.ID] {
			t.Errorf("observation %s was served and then lost", o.ID)
		}
	}
	var jobs struct{ Jobs []testkit.Job }
	second.get("/v1/jobs?state=interrupted", &jobs)
	if len(jobs.Jobs) != 1 || jobs.Jobs[0].Reason != "unclean_shutdown" {
		t.Errorf("interrupted jobs: %+v", jobs.Jobs)
	}
	var cov testkit.Coverage
	from, to := testkit.Stamp(killed.Add(-10*time.Second)), testkit.Stamp(time.Now())
	if !second.get("/v1/coverage?from="+from+"&to="+to, &cov) {
		t.Fatal("no coverage")
	}
	checkTiling(t, cov)
	gaps := 0
	for _, s := range cov.Segments {
		if s.State == "station_offline" {
			gaps++
			if s.Reason != "unclean_shutdown" || s.From.After(killed) || killed.Sub(s.From) > 2500*time.Millisecond || s.To.Sub(killed) < 1500*time.Millisecond {
				t.Errorf("gap %+v does not match a kill at %v", s, killed)
			}
		}
	}
	if gaps != 1 {
		t.Errorf("%d offline gaps, want 1", gaps)
	}

	if info, err := os.Stat(filepath.Join(dir, "aetherrf.sock")); err != nil || info.Mode().Perm()&0o007 != 0 {
		t.Errorf("socket is open to everyone: %v %v", info, err)
	}
	if err := second.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := second.cmd.Wait(); err != nil {
		t.Errorf("SIGTERM did not end the daemon cleanly: %v", err)
	}
}
