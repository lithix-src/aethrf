package hackrf

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"iter"
	"math"
	"math/rand/v2"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/adsb/adsbtest"
	"github.com/lithix-src/aetherrf/internal/ais/aistest"
)

const serial = "00000000000000000123456789abcdef"

// fake is what the pretend hackrf tools do. They are this test binary under another name:
// they get no special environment or argument, because the adapter must not pass any.
type fake struct {
	Info        string // A capture in testdata: hackrf_info's answer.
	InfoAfter   string // The same once a sweep has run, if it differs.
	Sweep       string // "", or a capture to replay, or hang, stubborn, garbage.
	Rx          string // What aetherrf-rx does: "", or silent, unplug, hang, refuse.
	Says        string // What aetherrf-rtl says went wrong, if Rx is far.
	Sensors     string // What rtl_433 does: "", or crash, hang.
	Video       string // What ffmpeg does: "", or crash.
	Rows        int    // Sweeps to print. 0 means as many as were asked for.
	SlowMS      int    // Pause after each sweep.
	Dir         string
	TestdataDir string
}

func TestMain(m *testing.M) {
	switch filepath.Base(os.Args[0]) {
	case "hackrf_info", "hackrf_sweep", listenTool, sensorTool, videoTool, tunerTool:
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
	for _, tool := range []string{"hackrf_info", "hackrf_sweep", listenTool, sensorTool, videoTool, tunerTool} {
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
	for _, other := range []string{"hackrf_sweep", listenTool} {
		if _, err := os.Stat(filepath.Join(dir, other+".log")); err == nil {
			swept = true
		}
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
	switch tool {
	case listenTool:
		return f.listen()
	case tunerTool:
		return f.stick()
	case sensorTool:
		return f.sensors()
	case videoTool:
		return f.video()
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

func arg(name string) string { return os.Args[slices.Index(os.Args, name)+1] }

// listen behaves like aetherrf-rx with an FM station that plays one tone.
func (f fake) listen() int {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	const rate = 8_000_000
	if slices.Contains(os.Args, "-r") {
		if f.Rx == "refuse" {
			fmt.Fprintln(os.Stderr, "hackrf_open() failed: HACKRF_ERROR_NOT_FOUND (-5)")
			return 1
		}
		return 0
	}
	if slices.Contains(os.Args, "-o") {
		if f.Rx == "refuse" {
			fmt.Fprintln(os.Stderr, "hackrf_set_antenna_enable() failed: HACKRF_ERROR_LIBUSB (-1000)")
			return 1
		}
		return 0
	}
	if slices.Contains(os.Args, "-u") {
		return f.traffic(os.Args[len(os.Args)-1], stop)
	}
	iq, phase := make([]byte, rate/100*2), 0.0 // 10 ms, in which everything turns a whole number of times.
	for n := range rate / 100 {
		iq[2*n], iq[2*n+1] = byte(int8(60*math.Cos(phase))), byte(int8(60*math.Sin(phase)))
		phase += 2 * math.Pi * (300_000 + 50_000*math.Sin(2*math.Pi*1000*float64(n)/rate)) / rate
	}
	for n := 0; ; n++ {
		switch {
		case f.Rx == "hang" && n == 50:
			time.Sleep(time.Minute)
		case f.Rx == "silent":
			fmt.Fprintln(os.Stderr, "Couldn't transfer any data for one second.")
			return 1
		case f.Rx == "unplug" && n == 50:
			fmt.Fprintln(os.Stderr, "hackrf_is_streaming() result: HACKRF_ERROR_STREAMING_STOPPED (-1003)\nLost samples: unknown")
			return 1
		}
		select {
		case <-stop:
			fmt.Fprintln(os.Stderr, "Lost samples: 2 times")
			return 0
		default:
			_, _ = os.Stdout.Write(iq)
		}
	}
}

// traffic behaves like aetherrf-rx near two aircraft that send 500 messages a second each, or
// near two ships that send 8.
func (f fake) traffic(use string, stop <-chan os.Signal) int {
	random := rand.New(rand.NewPCG(1, 2))
	var iq []byte
	switch use {
	case "ism":
		iq = pulses()
	case "tv", "iss":
		name := onAir
		if arg("-s") == "20000000" {
			name = onAirPair
		}
		iq, _ = os.ReadFile(filepath.Join(f.Dir, name))
	case "ais":
		var sent []aistest.Message
		for _, m := range []string{"15RTgt0PAso;90TKcjM8h6g208CQ", "B52K>;h00Fc>jpUlNV@ikwpUoP06"} {
			sent = append(sent, aistest.Message{Bits: aistest.Bits(m, 0), Upper: len(sent) == 1, Off: 1200, Amplitude: 50})
		}
		iq = aistest.IQ(sent, 2, random)
	default:
		var sent [][]byte
		for _, m := range []string{"8D4840D6202CC371C32CE0576098", "8D485020994409940838175B284F"} {
			raw, _ := hex.DecodeString(m)
			sent = append(sent, raw)
		}
		iq = adsbtest.IQ(slices.Repeat(sent, 5), 50, 2, random)
	}
	for part := range forever(iq) {
		select {
		case <-stop:
			fmt.Fprintln(os.Stderr, "Lost samples: 0 times")
			return 0
		default:
			_, _ = os.Stdout.Write(part)
		}
	}
	return 1
}

// forever repeats iq in pieces as small as those of a real board, so that a stop is noticed soon.
func forever(iq []byte) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for {
			for part := range slices.Chunk(iq, 1<<18) {
				if !yield(part) {
					return
				}
			}
		}
	}
}

// sweep behaves like hackrf_sweep with a healthy board: every bin is -60 dB, and in the
// first sweep, before the amplifier is on, -90 dB.
func (f fake) sweep() int {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	var low, high int64
	_, _ = fmt.Sscanf(arg("-f"), "%d:%d", &low, &high)
	width, _ := strconv.Atoi(arg("-w"))
	want := 1 << 30
	if slices.Contains(os.Args, "-N") {
		want, _ = strconv.Atoi(arg("-N"))
	}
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
