// Command aetherrf-speech turns sound into words and words into sound, for the station beside it.
// It answers on one socket file, keeps nothing, and logs nothing of what was said.
// See docs/VOICE.md.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

const (
	mostSound = 2 << 20
	mostText  = 8 << 10
)

type voice struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type server struct {
	mu     sync.Mutex // One thing at a time: it uses all threads that it may.
	engine *engine
	list   *lexicon
}

func main() {
	socket := flag.String("socket", "/run/aetherrf-speech/speech.sock", "where it answers")
	models := flag.String("models", "/usr/share/aetherrf-speech", "the directory with the models")
	threads := flag.Int("threads", 2, "how many processors it may use")
	check := flag.Bool("check", false, "ask the running program whether it is ready, and exit")
	flag.Parse()
	log.SetFlags(0)
	if err := run(*socket, *models, *threads, *check); err != nil {
		log.Fatal(err)
	}
}

func run(socket, models string, threads int, check bool) error {
	if check {
		return ready(socket)
	}
	list, err := readLexicon(models + "/lexicon-en-us.txt")
	if err != nil {
		return err
	}
	e, err := open(models, threads)
	if err != nil {
		return err
	}
	s := &server{engine: e, list: list}
	if err := os.Remove(socket); err != nil && !os.IsNotExist(err) {
		return err
	}
	ln, err := net.Listen("unix", socket)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{Handler: s.handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() { <-ctx.Done(); _ = srv.Close() }()
	log.Print("ready")
	if err := srv.Serve(ln); err != http.ErrServerClosed {
		return err
	}
	return nil
}

// ready is for the health check of the container.
func ready(socket string) error {
	c := http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", socket)
	}}}
	r, err := c.Get("http://speech/about")
	if err != nil {
		return err
	}
	defer func() { _ = r.Body.Close() }()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("it answers with status %d", r.StatusCode)
	}
	return nil
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /about", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, map[string]any{"languages": []string{"en"}, "voices": voices})
	})
	mux.HandleFunc("POST /hear", s.hear)
	mux.HandleFunc("POST /say", s.say)
	return mux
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
	var b struct{ Text, Voice string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, mostText)).Decode(&b); err != nil {
		http.Error(w, "no text", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Context().Err() != nil {
		return
	}
	sound, rate, err := s.engine.say(s.list.known(b.Text), b.Voice)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	_, _ = w.Write(encode(sound, rate))
}
