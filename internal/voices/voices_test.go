package voices

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lithix-src/aetherrf/internal/logs"
)

func piece(name, text string) Piece {
	sum := sha256.Sum256([]byte(text))
	return Piece{Name: name, URL: "https://example.com/" + name + ".txt", SHA256: hex.EncodeToString(sum[:]), Bytes: int64(len(text)), Disk: int64(len(text)), Files: []string{name + ".txt"}}
}

// station runs a store until the test ends.
func station(t *testing.T, dir string, pieces []Piece, on bool, fetch Fetch) *Store {
	t.Helper()
	log := logs.Open(slog.New(slog.DiscardHandler), "", time.Now)
	s := Open(dir, pieces, on, fetch, log)
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { defer close(ended); s.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-ended; log.Close() })
	return s
}

// An update of the station may need other voices. It gets only those, and the program does not use
// the old ones meanwhile.
func TestAnotherVersionGetsWhatIsNew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dir, asked := t.TempDir(), []string{}
		texts := map[string]string{"a": "first", "b": "second"}
		fetch := func(_ context.Context, address string, _ int64) (io.ReadCloser, bool, error) {
			name := strings.TrimSuffix(filepath.Base(address), ".txt")
			asked = append(asked, name)
			if _, err := os.Stat(filepath.Join(dir, OnFile)); err == nil {
				t.Error("the program still uses what is about to change")
			}
			return io.NopCloser(strings.NewReader(texts[name])), false, nil
		}
		old := station(t, dir, []Piece{piece("a", "first"), piece("b", "second")}, true, fetch)
		synctest.Wait()
		if p := old.Progress(); !p.Ready || strings.Join(asked, "") != "ab" {
			t.Fatalf("%+v %v", p, asked)
		}
		before, _ := os.ReadFile(filepath.Join(dir, OnFile))
		asked, texts["b"] = nil, "third"
		s := station(t, dir, []Piece{piece("a", "first"), piece("b", "third")}, true, fetch)
		synctest.Wait()
		after, _ := os.ReadFile(filepath.Join(dir, OnFile))
		if p := s.Progress(); !p.Ready || strings.Join(asked, "") != "b" || string(before) == string(after) {
			t.Fatalf("%+v %v", p, asked)
		}
	})
}

// Some servers begin at the start again. The two parts must not be joined then.
func TestAServerThatCannotGoOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tries := 0
		fetch := func(_ context.Context, _ string, _ int64) (io.ReadCloser, bool, error) {
			if tries++; tries == 1 {
				return io.NopCloser(strings.NewReader("a who")), false, nil
			}
			return io.NopCloser(strings.NewReader("a whole text")), false, nil
		}
		dir := t.TempDir()
		s := station(t, dir, []Piece{piece("a", "a whole text")}, true, fetch)
		time.Sleep(time.Minute)
		if p := s.Progress(); !p.Ready || tries != 2 {
			t.Fatalf("%+v after %d", p, tries)
		}
		if left, _ := filepath.Glob(filepath.Join(dir, "*"+partEnd)); len(left) > 0 {
			t.Error("half a download stays on the disk")
		}
	})
}

// Turning it off while nothing arrives ends at once.
func TestOffWhileItWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fetch := func(ctx context.Context, _ string, _ int64) (io.ReadCloser, bool, error) {
			<-ctx.Done()
			return nil, false, errors.New("it was ended")
		}
		s := station(t, t.TempDir(), []Piece{piece("a", "x")}, true, fetch)
		synctest.Wait()
		began := time.Now()
		if err := s.Switch(t.Context(), false, true); err != nil || time.Since(began) > 0 {
			t.Fatal(err)
		}
		if p := s.Progress(); p.On || p.Failed != "" || p.Bytes != 0 {
			t.Errorf("%+v", p)
		}
	})
}
