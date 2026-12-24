package hackrf

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const serial = "00000000000000000123456789abcdef"

// fake is what the pretend hackrf tools do. They are this test binary under another name:
// they get no special environment or argument, because the adapter must not pass any.
type fake struct {
	Info        string // A capture in testdata: hackrf_info's answer.
	InfoAfter   string // The same once a sweep has run, if it differs.
	Sweep       string // "", or a capture to replay, or hang, stubborn, garbage.
	Rows        int    // Sweeps to print. 0 means as many as were asked for.
	SlowMS      int    // Pause after each sweep.
	Dir         string
	TestdataDir string
}

func TestMain(m *testing.M) {
	switch filepath.Base(os.Args[0]) {
	case "hackrf_info", "hackrf_sweep":
		// Not os.Exit: with the race detector, that takes a second longer.
		syscall.Exit(pretend(filepath.Base(os.Args[0]), filepath.Dir(os.Args[0])))
	}
	os.Exit(m.Run())
}

// install puts the pretend tools in a directory and returns it.
func install(t *testing.T, f fake) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f.Dir = t.TempDir()
	if f.TestdataDir, err = filepath.Abs("testdata"); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"hackrf_info", "hackrf_sweep"} {
		if err := os.Symlink(self, filepath.Join(f.Dir, tool)); err != nil {
			t.Fatal(err)
		}
	}
	change(t, f)
	return f.Dir
}

func change(t *testing.T, f fake) {
	t.Helper()
	raw, err := json.Marshal(f)
	if err == nil {
		err = os.WriteFile(filepath.Join(f.Dir, "fake.json"), raw, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// ran returns one line per run of a tool: its environment and arguments.
func ran(t *testing.T, dir, tool string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, tool+".log"))
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func pretend(tool, dir string) int {
	var f fake
	raw, err := os.ReadFile(filepath.Join(dir, "fake.json"))
	if err != nil || json.Unmarshal(raw, &f) != nil {
		return 99
	}
	swept := false
	if _, err := os.Stat(filepath.Join(dir, "hackrf_sweep.log")); err == nil {
		swept = true
	}
	log, err := os.OpenFile(filepath.Join(dir, tool+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return 99
	}
	_, _ = fmt.Fprintf(log, "env=%v args=%s\n", os.Environ(), strings.Join(os.Args[1:], " "))
	_ = log.Close()
	if tool == "hackrf_info" {
		if swept && f.InfoAfter != "" {
			f.Info = f.InfoAfter
		}
		return f.replay(f.Info)
	}
	switch f.Sweep {
	case "":
		return f.sweep()
	case "hang":
		time.Sleep(time.Minute)
	case "stubborn":
		signal.Ignore(syscall.SIGTERM)
		time.Sleep(time.Minute)
	case "garbage":
		fmt.Println("what is this, 1, 2, 3")
		fmt.Fprintln(os.Stderr, "Total sweeps: 1 in 0.05 seconds (20.00 sweeps/second)")
	default:
		return f.replay(f.Sweep)
	}
	return 0
}

// replay prints what the real tool printed, and exits as it did.
func (f fake) replay(name string) int {
	for ext, to := range map[string]*os.File{".out": os.Stdout, ".err": os.Stderr} {
		raw, err := os.ReadFile(filepath.Join(f.TestdataDir, name+ext))
		if err != nil {
			return 99
		}
		_, _ = to.Write(raw)
	}
	if slices.Contains([]string{"info-none", "sweep-busy", "sweep-denied", "sweep-silent"}, name) {
		return 1
	}
	return 0
}

// sweep behaves like hackrf_sweep with a healthy board: every bin is -60 dB, and in the
// first sweep, before the amplifier is on, -90 dB.
func (f fake) sweep() int {
	arg := func(name string) string { return os.Args[slices.Index(os.Args, name)+1] }
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	var low, high int64
	_, _ = fmt.Sscanf(arg("-f"), "%d:%d", &low, &high)
	width, _ := strconv.Atoi(arg("-w"))
	want, _ := strconv.Atoi(arg("-N"))
	n := 20_000_000 / width
	for (n+4)%8 != 0 {
		n++
	}
	sweeps := want
	if f.Rows > 0 {
		sweeps = f.Rows
	}
	for s := range sweeps {
		level := ", -60.00"
		if s == 0 && want > 1 {
			level = ", -90.00"
		}
		for hz := low; hz < high; hz += 20 {
			for _, step := range []int64{0, 10, 5, 15} {
				fmt.Printf("%s, %d, %d, %.2f, %d%s\n", time.Now().UTC().Format("2006-01-02, 15:04:05.000000"),
					(hz+step)*1e6, (hz+step+5)*1e6, 20e6/float64(n), n, strings.Repeat(level, n/4))
			}
		}
		select {
		case <-stop:
			fmt.Fprintf(os.Stderr, "Caught signal 15\nTotal sweeps: %d in 1.0 seconds (1.00 sweeps/second)\n", s)
			return 0
		case <-time.After(time.Duration(f.SlowMS) * time.Millisecond):
		}
	}
	fmt.Fprintf(os.Stderr, "\nExiting...\nTotal sweeps: %d in 0.05 seconds (20.00 sweeps/second)\n", sweeps)
	return 0
}
