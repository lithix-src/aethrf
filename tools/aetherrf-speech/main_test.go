package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// It sleeps until the station says so, and ends when that is taken back.
func TestItWakesAndEnds(t *testing.T) {
	dir, loads := t.TempDir(), 0
	on := filepath.Join(dir, "on")
	s := &server{}
	ended := make(chan struct{})
	go func() {
		s.follow(context.Background(), dir, func() error { loads++; return nil })
		close(ended)
	}()
	ask := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	time.Sleep(100 * time.Millisecond)
	if got := ask("GET", "/about"); !strings.Contains(got.Body.String(), `"loading":true`) || ask("POST", "/hear").Code != 503 {
		t.Fatal(got.Body)
	}
	if err := os.WriteFile(on, []byte("one"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 0; s.state.Load() != awake; i++ {
		if i > 50 {
			t.Fatal("it does not wake up")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := ask("GET", "/about").Body.String(); !strings.Contains(got, `"loading":false`) || !strings.Contains(got, "am_adam") {
		t.Error(got)
	}
	if err := os.Remove(on); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("it goes on")
	}
	if loads != 1 {
		t.Errorf("it loaded %d times", loads)
	}
}
