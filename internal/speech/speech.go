// Package speech is how the station hears and speaks. A program beside the station does the
// work. This package decides what it gets, how long it may take, and what is kept: nothing.
package speech

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/logs"
)

const (
	// Rate is how many samples each second has, in all that the station hears.
	Rate = 16000
	// Longest is the longest sound that is taken, in seconds.
	Longest = 30
	// MostText is in characters, like the longest question.
	MostText = 2000

	// Together these stay below the 30 seconds after which the server ends an answer.
	lookTime = 2 * time.Second
	waitTime = 5 * time.Second
	workTime = 18 * time.Second
)

// Reasons of a refusal.
const (
	off         = "voice_off"
	busy        = "voice_busy"
	unavailable = "voice_unavailable"
)

// Program turns sound into words and words into sound.
type Program interface {
	About(ctx context.Context) (About, error)
	// Hear returns the words in a WAV file, or nothing if there are none.
	Hear(ctx context.Context, wav []byte) (string, error)
	// Say returns a WAV file. The words have no figures and no signs any more.
	Say(ctx context.Context, words, voice string) ([]byte, error)
}

// About is what a program can do.
type About struct {
	Languages []string `json:"languages"`
	Voices    []Voice  `json:"voices"`
}

// Voice is one that speaks. The first one of a program is the usual one.
type Voice struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// State is how it is, in the form of the contract.
type State struct {
	State   string `json:"state"`
	Detail  string `json:"detail,omitempty"`
	Longest int    `json:"longest_seconds"`
	About
	WakeWords []WakeWord `json:"wake_words"`
}

// Set is what the station has for speech. Without a program it refuses everything.
type Set struct {
	program Program
	log     *logs.Log
	turn    chan struct{} // Full while the program works.
}

// New starts nothing. A nil program is normal.
func New(p Program, log *logs.Log) *Set {
	return &Set{program: p, log: log, turn: make(chan struct{}, 1)}
}

// State asks the program whether it is there. name is that of the agent.
func (s *Set) State(ctx context.Context, name string) State {
	out := State{State: "off", Longest: Longest, About: About{Languages: []string{}, Voices: []Voice{}}, WakeWords: wakeWords(name)}
	if s.program == nil {
		out.Detail = "Nobody turned speech on for this station. docs/VOICE.md says how."
		return out
	}
	ctx, cancel := context.WithTimeout(ctx, lookTime)
	defer cancel()
	about, err := s.program.About(ctx)
	if err != nil || len(about.Voices) == 0 {
		out.State, out.Detail = "unavailable", "The speech program does not answer. After a start it needs up to a minute."
		return out
	}
	out.State, out.About = "ready", about
	return out
}

func refuse(reason, detail string) error {
	return &authority.Refusal{Code: "invalid_state", Reason: reason, Detail: detail}
}

// work runs f alone, and for a limited time.
func (s *Set) work(ctx context.Context, doing string, f func(ctx context.Context) error) error {
	if s.program == nil {
		return refuse(off, "speech is off on this station. docs/VOICE.md says how to turn it on")
	}
	select {
	case s.turn <- struct{}{}:
		defer func() { <-s.turn }()
	case <-time.After(waitTime):
		return refuse(busy, "the speech program works for someone else. Try again in a moment")
	case <-ctx.Done():
		return ctx.Err()
	}
	limited, cancel := context.WithTimeout(ctx, workTime)
	defer cancel()
	err := f(limited)
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err() // Whoever asked is gone. That is no fault.
	case errors.Is(limited.Err(), context.DeadlineExceeded):
		err = fmt.Errorf("no answer after %v", workTime)
	}
	s.log.Write(logs.VoiceFailed, logs.Fields{Doing: doing, Reason: unavailable, Err: err})
	return refuse(unavailable, "the speech program does not answer. After a start it needs up to a minute")
}

// Hear returns what someone said. Nothing of it is kept, and the log has no word of it.
func (s *Set) Hear(ctx context.Context, wav []byte, seconds float64) (string, error) {
	text, _, err := s.hear(ctx, wav, seconds, "", "")
	return text, err
}

// HearAfter returns what follows a wake word, and whether the sound begins with it. If not, it was
// not meant for the station, and nobody learns that anything was said.
func (s *Set) HearAfter(ctx context.Context, wav []byte, seconds float64, wake, name string) (text string, woken bool, err error) {
	return s.hear(ctx, wav, seconds, wake, name)
}

func (s *Set) hear(ctx context.Context, wav []byte, seconds float64, wake, name string) (text string, woken bool, err error) {
	began := time.Now()
	err = s.work(ctx, "hearing", func(ctx context.Context) (err error) {
		text, err = s.program.Hear(ctx, wav)
		return err
	})
	if err != nil {
		return "", false, err
	}
	text = strings.Join(strings.Fields(text), " ")
	if wake != "" {
		if text, woken = after(wake, name, text); !woken {
			return "", false, nil
		}
	}
	text = Figures(text)
	if all := []rune(text); len(all) > MostText {
		text = string(all[:MostText])
	}
	s.log.Write(logs.VoiceHeard, logs.Fields{
		Count:  len(strings.Fields(text)),
		Detail: fmt.Sprintf("%.1f s of sound took %.1f s. count is the number of words.", seconds, time.Since(began).Seconds()),
	})
	return text, woken, nil
}

// ErrNoVoice is for a voice that the program does not have.
var ErrNoVoice = errors.New("there is no such voice. GET /v1/voice has them")

// Say returns the sound of a sentence. An empty voice is the usual one.
func (s *Set) Say(ctx context.Context, sentence, voice string) (wav []byte, err error) {
	unknown := false
	err = s.work(ctx, "speaking", func(ctx context.Context) error {
		about, err := s.program.About(ctx)
		if err != nil {
			return err
		}
		unknown = true
		for i, one := range about.Voices {
			if one.ID == voice || voice == "" && i == 0 {
				unknown, voice = false, one.ID
				break
			}
		}
		if unknown {
			return nil
		}
		wav, err = s.program.Say(ctx, Words(sentence), voice)
		return err
	})
	if err == nil && unknown {
		err = ErrNoVoice
	}
	return wav, err
}
