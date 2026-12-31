package models_test

import (
	"github.com/lithix-src/aetherrf/internal/speech"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/models"
)

// The station and the speech program meet in one socket file.
func TestSpeechOverASocket(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s.sock")
	program := models.NewSpeech(socket)
	if _, err := program.About(t.Context()); err == nil {
		t.Error("nothing listens yet")
	}
	ln, err := new(net.ListenConfig).Listen(t.Context(), "unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	broken := false
	srv := &http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch {
		case broken:
			http.Redirect(w, r, "http://elsewhere.example/", http.StatusFound)
		case r.URL.Path == "/about":
			_, _ = io.WriteString(w, `{"languages":["en"],"voices":[{"id":"anna","title":"Anna"}]}`)
		case r.URL.Path == "/hear" && string(body) == "sound":
			_, _ = io.WriteString(w, `{"text":"hello"}`)
		case r.URL.Path == "/say" && strings.Contains(string(body), `"voice":"anna"`):
			_, _ = io.WriteString(w, "RIFF")
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	})}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	if about, err := program.About(t.Context()); err != nil || len(about.Voices) != 1 || about.Voices[0].ID != "anna" {
		t.Errorf("%+v %v", about, err)
	}
	if text, err := program.Hear(t.Context(), []byte("sound")); err != nil || text != "hello" {
		t.Errorf("%q %v", text, err)
	}
	if wav, err := program.Say(t.Context(), "Hello there.", speech.Sound{Voice: "anna"}); err != nil || string(wav) != "RIFF" {
		t.Errorf("%q %v", wav, err)
	}
	if _, err := program.Say(t.Context(), "my secret words", speech.Sound{Voice: "ben"}); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("%v", err)
	}
	broken = true
	if _, err := program.Hear(t.Context(), []byte("sound")); err == nil {
		t.Error("a redirect is followed")
	}
}
