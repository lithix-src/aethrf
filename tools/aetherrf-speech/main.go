// Command aetherrf-speech turns sound into words and words into sound, for the station beside it.
// It answers on one socket file, keeps nothing, and logs nothing of what was said.
// See docs/VOICE.md.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	mostSound = 2 << 20
	mostText  = 8 << 10
)

type server struct {
	mu     sync.Mutex // One thing at a time: it uses all threads that it may.
	engine *engine    // Nil until the voices are loaded.
	list   *lexicon
	quick  *lexicon
	state  atomic.Int32
}

// States. It sleeps and needs almost no memory until the station puts the file “on” beside the voices.
const (
	asleep = iota
	awake
	broken // The voices are there and cannot be used. The log says why.
)

func main() {
	socket := flag.String("socket", "/run/aetherrf-speech/speech.sock", "where it answers")
	models := flag.String("models", "/usr/share/aetherrf-speech", "the directory that the station puts the voices into")
	threads := flag.Int("threads", 2, "how many processors it may use")
	flag.Parse()
	log.SetFlags(0)
	if err := run(*socket, *models, *threads); err != nil {
		log.Fatal(err)
	}
}

func run(socket, models string, threads int) error {
	if err := os.Remove(socket); err != nil && !os.IsNotExist(err) {
		return err
	}
	ln, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	s := &server{}
	srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		s.follow(ctx, models, func() error { return s.load(models, threads) })
		_ = srv.Close()
	}()
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// follow loads the voices once the station says so, and returns when it takes that back or has other
// voices. The program then ends, which gives all memory back, and the container starts it anew.
func (s *server) follow(ctx context.Context, models string, load func() error) {
	loaded := ""
	for {
		raw, err := os.ReadFile(filepath.Join(models, "on"))
		now := string(raw)
		switch {
		case err != nil && !os.IsNotExist(err):
			// Not known. It stays as it is.
		case loaded != "" && now != loaded:
			log.Print("the voices were turned off or changed")
			return
		case loaded == "" && now != "":
			log.Print("loading the voices")
			loaded = now
			if err := load(); err != nil {
				log.Print(err)
				s.state.Store(broken)
				break
			}
			s.state.Store(awake)
			log.Print("ready")
		}
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return
		}
	}
}

func (s *server) load(models string, threads int) error {
	list, err := readLexicon(models + "/" + words)
	if err != nil {
		return err
	}
	short, err := readLexicon(models + "/" + quickWords)
	if err != nil {
		return err
	}
	e, err := open(models, threads)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.engine, s.list, s.quick = e, list, short
	return nil
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /about", func(w http.ResponseWriter, _ *http.Request) {
		state, can := s.state.Load(), voices
		if state != awake {
			can = []voice{}
		}
		answer(w, map[string]any{"languages": []string{"en"}, "voices": can, "loading": state == asleep})
	})
	mux.HandleFunc("POST /hear", s.awake(s.hear))
	mux.HandleFunc("POST /say", s.awake(s.say))
	return mux
}

func (s *server) awake(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.state.Load() != awake {
			http.Error(w, "the voices are not loaded", http.StatusServiceUnavailable)
			return
		}
		f(w, r)
	}
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) hear(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, mostSound))
	if err != nil || len(raw) < 46 { // The station sends a plain header and 16-bit samples.
		http.Error(w, "no sound", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Context().Err() != nil {
		return // Nobody waits for it any more.
	}
	answer(w, map[string]string{"text": s.engine.hear(samples(raw[44:]))})
}

func (s *server) say(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Text, Voice  string
		Speed, Pitch int // In percent. Zero is as usual.
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, mostText)).Decode(&b); err != nil {
		http.Error(w, "no text", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Context().Err() != nil {
		return
	}
	v, list := chosen(b.Voice), s.list
	if v.ID == quick {
		list = s.quick
	}
	sound, rate, err := s.engine.say(list.known(b.Text), v, percent(b.Speed), percent(b.Pitch))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	_, _ = w.Write(encode(sound, rate))
}

// percent keeps a number within what a model can speak at all. The station has narrower bounds.
func percent(n int) float64 {
	if n == 0 {
		n = 100
	}
	return float64(min(max(n, 50), 200)) / 100
}
