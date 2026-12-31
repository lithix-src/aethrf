// Command station is a whole AetherRF station for the browser tests: the real daemon with
// a scripted receiver and a made-up past, in a directory that is thrown away. Nothing it
// shows was ever measured, and its serial number says so.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/speech"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/testkit"
	"github.com/lithix-src/aetherrf/internal/voices"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "station:", err)
		os.Exit(1)
	}
}

func sweep(id, title string, startMHz, stopMHz, bin int64, sweeps int) profile.Profile {
	return profile.Profile{
		ID: id, Title: title, Class: profile.SpectrumSweep, MaxDuration: 30 * time.Second,
		Sweep: &profile.Sweep{
			StartHz: startMHz * 1e6, StopHz: stopMHz * 1e6, BinWidthHz: bin, Sweeps: sweeps,
			Gains: profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB},
		},
	}
}

func run() error {
	mode := flag.String("mode", "hackrf", "hackrf or simulation")
	empty := flag.Bool("empty", false, "start without a past")
	unattended := flag.Duration("unattended", 20*time.Second, "how long a live session goes on when nobody watches")
	mute := flag.Bool("mute", false, "start without a recipe for listening")
	aircraft := flag.Bool("aircraft", false, "read the messages of made-up aircraft, ships, sensors and remotes")
	television := flag.Bool("television", false, "receive a made-up television channel on every odd number")
	behind := flag.Bool("behind", false, "with -television: a computer that is too slow for it")
	space := flag.Bool("space", false, "receive made-up pictures of the space station on 437.55 MHz")
	flag.BoolVar(&jumping, "jumps", false, "let the level of 94.9 MHz fall by 25 dB three times a day")
	model := flag.String("model", "", "connect a scripted model: works, limited, missing, choose, find or away, which nobody set up, or agent, which answers questions")
	attic := flag.Bool("attic", false, "plug in a second made-up HackRF, and a radio that cannot be used")
	stick := flag.Bool("stick", false, "plug in a made-up RTL-SDR")
	far := flag.Bool("far", false, "put a made-up RTL-SDR on another computer, 192.168.1.20:1234")
	people := flag.Bool("people", false, "also open the port for links to other people's phones")
	direct := flag.Bool("direct", false, "also open the encrypted port for other devices")
	hears := flag.String("hears", "", "connect a scripted speech program that takes every sound for these words")
	mumbling := flag.Bool("mumbling", false, "connect a speech program that does not answer")
	quiet := flag.String("quiet", "", "let an owner turn speech on: works, slow or fails says how the download of its voices goes")
	flag.Parse()
	dir, err := os.MkdirTemp("", "aetherrf-ui-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	addr, err := freeAddress()
	if err != nil {
		return err
	}
	day := 24 * time.Hour
	cfg := config.Config{
		StationID: "test-station", Mode: evidence.Mode(*mode), DataDir: dir, Socket: filepath.Join(dir, "s.sock"),
		LogLevel: "error", Heartbeat: 5 * time.Second, Network: config.Network{Listen: addr},
		Retention: config.Retention{Spectra: 90 * day, Observations: 365 * day, Events: 90 * day, Interval: time.Hour, Audio: 30 * day, AudioMaxBytes: 1_000_000_000, Video: 30 * day, VideoMaxBytes: config.DefaultVideoBytes, Discussions: 30 * day},
		Live:      config.Live{MaxSession: time.Hour, Unattended: *unattended},
		Profiles: []profile.Profile{
			sweep("fm_baseline", "FM baseline", 88, 108, 100_000, 1),
			sweep("local_sensors_433", "433 MHz local sensors", 430, 440, 50_000, 1),
			sweep("focused_check", "Focused anomaly check", 97, 100, 25_000, 10),
		},
		Duties: []config.Duty{
			{ID: "fm", ProfileID: "fm_baseline", Cadence: 5 * time.Minute},
			{ID: "sensors", ProfileID: "local_sensors_433", Cadence: 15 * time.Minute},
		},
	}
	phone := ""
	if *direct {
		at, err := freeAddress()
		if err != nil {
			return err
		}
		cfg.Network.DirectListen, cfg.Network.DirectNames, phone = at, []string{"127.0.0.1"}, "https://"+at
		cfg.Network.Addresses = []string{"https://my-pc.example.net"}
	}
	guest := ""
	if *people {
		at, err := freeAddress()
		if err != nil {
			return err
		}
		cfg.Network.GuestListen, cfg.Network.GuestAddress, guest = at, "https://my-pc.example.net:8443", "http://"+at
	}
	if !*mute {
		cfg.Profiles = append(cfg.Profiles, profile.Profile{
			ID: "listen", Title: "Listen to a broadcast", Class: profile.BroadcastAudio, MaxDuration: 40 * time.Second,
			Audio: &profile.Audio{FrequencyHz: 98_500_000, Seconds: 5, Gains: profile.Gains{LNAGainDB: profile.DefaultLNAGainDB, VGAGainDB: profile.DefaultVGAGainDB}},
		})
	}
	if !*empty {
		if err := seed(cfg); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}
	if *television {
		channels = []float64{539, 479, 587}
		signals = append(signals, carrier{61.3, 0.1, -40, 99}) // A line in channel 3, which is no station.
	}
	rx := &testkit.Receiver{AsMode: cfg.Mode, Now: time.Now, Took: 300 * time.Millisecond, Reads: *aircraft, Shows: *television, Behind: *behind, Space: *space}
	heal(rx, 300*time.Millisecond)

	host := testkit.NewHost(rx)
	if *attic {
		const serial = "00000000000000000000000000000a11"
		second := host.Plug(serial)
		second.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			if req.Live || req.Profile.Sweep == nil {
				return second.Healthy(ctx, req)
			}
			e := measure(cfg.Mode, *req.Profile.Sweep, time.Now(), 0, 300*time.Millisecond)
			e.HardwareSerial = serial
			return e, nil
		})
		host.PlugOther(radios.Found{Model: "SDRplay", Serial: "1234", USBID: "1df7:3000", Detail: "The station cannot use this radio."})
	}
	tuner := func(rtl *testkit.Receiver, is string) {
		rtl.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			if req.Live || req.Profile.Sweep == nil {
				return rtl.Healthy(ctx, req)
			}
			e := measure(cfg.Mode, *req.Profile.Sweep, time.Now(), 0, 300*time.Millisecond)
			e.HardwareSerial, e.AppliedGains = is, profile.Gains{Tuner: true, TunerTenthsDB: 364}
			return e, nil
		})
	}
	if *stick {
		tuner(host.PlugRTLSDR("00000001"), "00000001")
	}
	if *far {
		tuner(host.Reach("192.168.1.20:1234"), "192.168.1.20:1234")
	}

	var voice speech.Program
	if *hears != "" || *mumbling {
		voice = &testkit.Speech{Hears: *hears, Down: *mumbling, Took: 100 * time.Millisecond}
	}
	outside := scripted(*model, &cfg)
	var pieces []voices.Piece
	if *quiet != "" {
		cfg.SpeechDir, pieces = filepath.Join(dir, "voices"), testkit.VoicePieces()
		if err := os.Mkdir(cfg.SpeechDir, 0o700); err != nil {
			return err
		}
		voice = &testkit.Speech{Hears: *hears, Dir: cfg.SpeechDir, Took: 100 * time.Millisecond}
		place := &testkit.VoicePlace{Slow: 300 * time.Millisecond}
		if *quiet == "slow" {
			place.Slow = 3 * time.Second
		}
		place.Wrong.Store(*quiet == "fails")
		m := &testkit.Model{Web: place.Web()}
		m.Web.Start()
		m.Start()
		outside = m
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() {
		done <- daemon.Run(ctx, station.Options{Config: cfg, Outside: outside, Speech: voice, Voices: pieces, Receiver: rx, Host: host, Version: "test", Logger: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))})
	}()
	token, err := enroll(cfg.Socket)
	if err != nil {
		return err
	}
	control, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	go func() { _ = http.Serve(control, controls(rx, cfg.Socket)) }() //nolint:gosec // Local and short-lived.
	if err := json.NewEncoder(os.Stdout).Encode(map[string]string{
		"url": "http://" + addr, "control": "http://" + control.Addr().String(), "token": token, "phone": phone, "guest": guest,
	}); err != nil {
		return err
	}
	return <-done
}

// scripted configures a connection to a made-up model, or none.
func scripted(kind string, cfg *config.Config) models.Network {
	if kind == "" {
		return nil
	}
	m := &testkit.Model{NoTools: kind == "limited"}
	if kind == "missing" {
		m.Names = []string{"another-model"}
	}
	name := "test-model"
	if kind == "choose" {
		m.Kind, name = "ollama", ""
	}
	if kind == "agent" {
		m.Script = agent
		m.Web = &testkit.Web{Answers: map[string]testkit.WebAnswer{"en.wikipedia.org": testkit.WikipediaSays("ACARS", "ACARS is a digital datalink for short messages between aircraft and ground stations, among others on 131.55 MHz.")}}
		m.Web.Start()
		m.Tools = &testkit.ToolServer{Tools: []testkit.OwnTool{
			{Name: "look_book", Description: "Looks something up in the notebook of the workshop, by a word.", OnlyReads: true, Says: "The notebook says: 98.5 MHz is the radio in the kitchen."},
			{Name: "lamp", Description: "Turns the lamp above the bench on or off.", Schema: `{"type":"object","properties":{"on":{"type":"boolean","description":"true is on"}},"required":["on"]}`, Says: "The lamp is on.", Wait: 300 * time.Millisecond},
		}}
		m.Tools.Start()
	}
	switch kind {
	case "find": // As a container finds Ollama on its computer.
		m.Kind, m.Hosts, m.Listens = "ollama", map[string]string{"host.docker.internal": "192.168.127.254"}, "192.168.127.254:11434"
	case "away":
		m.Kind, m.Hosts, m.Down = "ollama", map[string]string{}, true
	}
	m.Start()
	if kind == "find" || kind == "away" {
		return m
	}
	cfg.Connections = []config.Connection{{
		Name: "model", Type: config.OpenAICompatible, URL: "http://model.lan:11434/v1", Model: name, Level: "read", Timeout: time.Minute, Preset: true,
	}}
	return m
}

// agent looks at the newest record, proposes a scan and answers, with one figure and one
// source that it made up. It thinks long about a question with the word slowly, and after
// “Show me” it uses the tool for visuals with what follows.
func agent(a testkit.ModelAsk) testkit.ModelSay {
	switch last := asked(a.Last()); {
	case len(a.Tools) == 0:
		return testkit.ModelSay{Text: "ready"}
	case strings.Contains(last, "Show me "):
		_, what, _ := strings.Cut(last, "Show me ")
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "aetherrf_show_visual", Arguments: what}}}
	case strings.HasPrefix(last, "The person sees a visual"), strings.Contains(last, "does not fit"):
		return testkit.ModelSay{Text: "Look above."}
	case strings.Contains(last, "Done just now"):
		return testkit.ModelSay{Text: "It is open above."}
	case strings.Contains(last, "A button for the person"):
		return testkit.ModelSay{Text: "Press the button."}
	case strings.Contains(last, "The page stopped"):
		return testkit.ModelSay{Text: "It is quiet now."}
	case strings.Contains(last, "Nothing was opened"):
		return testkit.ModelSay{Text: "That is not possible."}
	case slices.Contains(a.Tools, "search_outside") && strings.Contains(last, "What is ACARS"):
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "search_outside", Arguments: `{"query":"ACARS aircraft"}`}}}
	case strings.Contains(last, "from the internet and not from this station"):
		return testkit.ModelSay{Text: "ACARS carries short messages between aircraft and the ground, says Wikipedia [4]. This station has recorded FM radio only [2]."}
	case strings.Contains(last, "Go on with the result"):
		return testkit.ModelSay{Text: "The lamp is on, says your workshop [4]."}
	case strings.Contains(last, "in the notebook"):
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "own_workshop_look_book", Arguments: `{"text":"98.5"}`}}}
	case strings.Contains(last, "Turn on the lamp"):
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "own_workshop_lamp", Arguments: `{"on":true}`}}}
	case strings.Contains(last, "Nothing was sent yet"):
		return testkit.ModelSay{Text: "Press the button, and your workshop turns the lamp on."}
	case strings.Contains(last, "a tool that the owner connected"):
		return testkit.ModelSay{Text: "Your notebook calls 98.5 MHz the radio in the kitchen [4]."}
	case strings.Contains(last, "slowly"):
		return testkit.ModelSay{Text: "At last.", Wait: time.Minute}
	case a.Messages[len(a.Messages)-1].Role == "tool" && strings.HasPrefix(last, "Source [") &&
		slices.ContainsFunc(a.Messages, func(m testkit.ModelMessage) bool { return strings.Contains(m.Content, "decide yourself") }):
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "propose_scan", Arguments: `{"profile_id":"look-closer","why":"Nobody has a name for it.","range":{"from_hz":380000000,"to_hz":390000000}}`}}}
	case slices.Contains(a.Tools, "start_scan") && a.Messages[len(a.Messages)-1].Role != "tool" && strings.Contains(a.Last(), "Look again"):
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "start_scan", Arguments: `{"profile_id":"focused_check","why":"The newest one is old."}`}}}
	case slices.Contains(a.Tools, "start_scan"):
		return testkit.ModelSay{Text: "I looked again [3]."}
	case a.Messages[len(a.Messages)-1].Role == "tool" && strings.HasPrefix(last, "Source ["):
		return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "propose_scan", Arguments: `{"profile_id":"focused_check","why":"A closer look shows whether 98.5 MHz stays."}`}}}
	case strings.HasPrefix(last, "The person sees the proposal"):
		return testkit.ModelSay{Text: "The newest scan covers FM radio from 88 to 108 MHz [2]. The strongest signal is most likely a broadcast station [2], and nothing says who sends it.\n\nA line at 123.4 MHz would be something else [9]."}
	}
	return testkit.ModelSay{Uses: []testkit.ModelUse{{Tool: "aetherrf_read_observations", Arguments: `{"profile_id":"fm_baseline","limit":1}`}}}
}

// asked is a message without what the station remembers, where earlier questions are quoted.
func asked(text string) string {
	before, rest, found := strings.Cut(text, "This is what you remember.")
	if !found {
		return text
	}
	_, after, _ := strings.Cut(rest, "\n\n")
	return before + after
}

// controls lets a test break, heal and slow down the receiver.
func controls(rx *testkit.Receiver, socket string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/owner/{path...}", asOwner(socket))
	mux.HandleFunc("POST /fail/{reason}", func(_ http.ResponseWriter, r *http.Request) {
		reason, kind := r.PathValue("reason"), evidence.HardwareFault
		if strings.Contains(reason, "missing") || strings.Contains(reason, "unavailable") {
			kind = evidence.ReceiverUnavailable
		}
		rx.Fail(kind, reason)
	})
	mux.HandleFunc("POST /heal/{ms}", func(w http.ResponseWriter, r *http.Request) {
		ms, err := strconv.Atoi(r.PathValue("ms"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		heal(rx, time.Duration(ms)*time.Millisecond)
	})
	return mux
}

func freeAddress() (string, error) {
	ln, err := new(net.ListenConfig).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	return ln.Addr().String(), ln.Close()
}

// enroll waits for the station's socket and creates an owner's login, as sign-in does.
func enroll(socket string) (string, error) {
	c := local(socket)
	var last error
	for range 200 {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://localhost/v1/admin/clients", strings.NewReader(`{"name":"test-browser","kind":"owner"}`))
		if err != nil {
			return "", err
		}
		resp, err := c.Do(req)
		if last = err; err != nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return "", err
		}
		var out struct{ Secret string }
		if err := json.Unmarshal(raw, &out); err != nil || out.Secret == "" {
			return "", fmt.Errorf("enroll answered %s: %s", resp.Status, raw)
		}
		return out.Secret, nil
	}
	return "", last
}

// local talks to the station as its own computer does.
func local(socket string) *http.Client {
	return &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", socket)
	}}}
}

// asOwner passes a test's request on to the socket, for what only the station's own computer may do.
func asOwner(socket string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequestWithContext(r.Context(), r.Method, "http://localhost/"+r.PathValue("path"), r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := local(socket).Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer func() { _ = resp.Body.Close() }()
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}
}
