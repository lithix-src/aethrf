package testkit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/speech"
	"github.com/lithix-src/aetherrf/internal/voices"
)

// WAV is a body that is sent as sound and not as JSON.
type WAV []byte

// Sound is made-up sound of a voice in the format that the station takes.
func Sound(seconds float64) WAV {
	samples := make([]int16, int(seconds*speech.Rate))
	for i := range samples {
		samples[i] = int16(i%200) - 100
	}
	return WAV(speech.Encode(samples, speech.Rate))
}

// Speech is a scripted speech program. The zero value understands nothing.
type Speech struct {
	// Hears is what it takes every sound for.
	Hears string
	Down  bool
	Took  time.Duration
	// Dir is where the station puts its voices. It loads nothing without them, like the real one.
	Dir string

	mu    sync.Mutex
	heard [][]byte
	said  []string
}

// About implements speech.Program.
func (s *Speech) About(context.Context) (speech.About, error) {
	if s.Down {
		return speech.About{}, errors.New("nothing listens")
	}
	if s.Dir != "" {
		if _, err := os.Stat(filepath.Join(s.Dir, voices.OnFile)); err != nil {
			return speech.About{Loading: true}, nil
		}
	}
	return speech.About{Languages: []string{"en"}, Voices: []speech.Voice{{ID: "anna", Title: "Anna"}, {ID: "ben", Title: "Ben", Group: "British, male"}}}, nil
}

func (s *Speech) work(ctx context.Context) error {
	if s.Down {
		return errors.New("nothing listens")
	}
	select {
	case <-time.After(s.Took):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Hear implements speech.Program.
func (s *Speech) Hear(ctx context.Context, wav []byte) (string, error) {
	s.mu.Lock()
	s.heard = append(s.heard, bytes.Clone(wav))
	s.mu.Unlock()
	return s.Hears, s.work(ctx)
}

// Say implements speech.Program.
func (s *Speech) Say(ctx context.Context, words string, how speech.Sound) ([]byte, error) {
	s.mu.Lock()
	voice := how.Voice
	if how.Speed != 100 || how.Pitch != 100 {
		voice += fmt.Sprintf(" %d/%d", how.Speed, how.Pitch)
	}
	s.said = append(s.said, voice+": "+words)
	s.mu.Unlock()
	return Sound(1), s.work(ctx)
}

// Said returns what it was asked to say, each with its voice in front, and
// speed and pitch if they are not the usual ones.
func (s *Speech) Said() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.said...)
}

// Heard returns every sound that it got.
func (s *Speech) Heard() [][]byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]byte(nil), s.heard...)
}

// Marked is Sound with samples that can be found again, wherever they are kept.
func Marked(seconds float64) (sound WAV, mark []byte) {
	sound = Sound(seconds)
	mark = []byte("no-voice-is-kept-anywhere-in-here")
	copy(sound[len(sound)/2:], mark)
	return sound, mark
}
