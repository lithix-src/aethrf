// Package speech is how the station hears and speaks. A program beside the station does the
// work. This package decides what it gets, how long it may take, and what is kept: nothing.
package speech

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/voices"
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
	Say(ctx context.Context, words string, how Sound) ([]byte, error)
}

// About is what a program can do.
type About struct {
	Languages []string `json:"languages"`
	Voices    []Voice  `json:"voices"`
	// Loading says that it is there and cannot work yet.
	Loading bool `json:"loading,omitempty"`
}

// Voice is one that speaks. The first one of a program is the usual one.
type Voice struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Group string `json:"group,omitempty"`
}

// Sound is how something is said. Speed and pitch are in percent, and zero is as usual.
type Sound struct {
	Voice string `json:"voice"`
	Speed int    `json:"speed"`
	Pitch int    `json:"pitch"`
}

// among fills in what nobody chose. It is false if there is no such voice.
func (s Sound) among(all []Voice) (Sound, bool) {
	s.Speed, s.Pitch = cmp.Or(s.Speed, 100), cmp.Or(s.Pitch, 100)
	for i, one := range all {
		if one.ID == s.Voice || s.Voice == "" && i == 0 {
			s.Voice = one.ID
			return s, true
		}
	}
	return s, false
}

// State is how it is, in the form of the contract.
type State struct {
	State     string     `json:"state"`
	Detail    string     `json:"detail,omitempty"`
	CanSwitch bool       `json:"can_switch,omitempty"`
	Download  *Download  `json:"download,omitempty"`
	Longest   int        `json:"longest_seconds"`
	Languages []string   `json:"languages"`
	Voices    []Voice    `json:"voices"`
	Usual     *Sound     `json:"usual,omitempty"`
	WakeWords []WakeWord `json:"wake_words"`
}

// Download is how far the voices are.
type Download struct {
	Bytes     int64 `json:"bytes"`
	Total     int64 `json:"total_bytes"`
	Disk      int64 `json:"disk_bytes"`
	Unpacking bool  `json:"unpacking,omitempty"`
	Failed    bool  `json:"failed,omitempty"`
}

// Set is what the station has for speech. Without a program it refuses everything.
type Set struct {
	program Program
	store   *voices.Store // Nil if the program has its own voices and is always on.
	log     *logs.Log
	turn    chan struct{} // Full while the program works.
}

// New starts nothing. A nil program is normal.
func New(p Program, store *voices.Store, log *logs.Log) *Set {
	return &Set{program: p, store: store, log: log, turn: make(chan struct{}, 1)}
}

// State asks the program whether it is there. name is that of the agent, and usual
// how it sounds.
func (s *Set) State(ctx context.Context, name string, usual Sound) State {
	out := State{State: "off", Longest: Longest, Languages: []string{}, Voices: []Voice{}, WakeWords: wakeWords(name)}
	if s.program == nil {
		out.Detail = "Nobody turned speech on for this station. docs/VOICE.md says how."
		return out
	}
	recent := false
	if s.store != nil {
		now := s.store.Progress()
		recent, out.CanSwitch = now.Starting, true
		out.Download = &Download{now.Bytes, now.Total, now.Disk, now.Unpacking, now.Failed != ""}
		switch {
		case !now.On:
			out.Detail = "An owner can turn it on under Settings, Voice."
			return out
		case now.Failed != "":
			out.State, out.Detail = "unavailable", "Speech is on, but "+now.Failed+"."
			return out
		case !now.Ready:
			out.State = "downloading"
			return out
		}
	}
	ctx, cancel := context.WithTimeout(ctx, lookTime)
	defer cancel()
	about, err := s.program.About(ctx)
	switch {
	case err == nil && about.Loading || err != nil && recent:
		out.State = "starting"
	case err != nil || len(about.Voices) == 0:
		out.State, out.Detail = "unavailable", "The speech program does not answer. After a start it needs up to a minute."
	default:
		out.State, out.Languages, out.Voices = "ready", about.Languages, about.Voices
		usual = usual.known(about.Voices)
		out.Usual = &usual
	}
	return out
}

// ErrNoSwitch is for a station whose speech cannot be turned on or off while it runs.
var ErrNoSwitch = refuse("voice_not_installed", "this station was started without its speech program, or with one that is always on. docs/VOICE.md says how to change that")

// CanSwitch says whether Switch works.
func (s *Set) CanSwitch() bool { return s.program != nil && s.store != nil }

// Switch turns it on or off, and forget deletes the voices.
func (s *Set) Switch(ctx context.Context, on, forget bool) error {
	if !s.CanSwitch() {
		return ErrNoSwitch
	}
	return s.store.Switch(ctx, on, forget)
}

// Run downloads the voices whenever they are needed, until ctx ends.
func (s *Set) Run(ctx context.Context) {
	if s.CanSwitch() {
		s.store.Run(ctx)
	}
}

// known is how it sounds if the station's own choice may be of an older version, with other voices.
func (s Sound) known(all []Voice) Sound {
	out, ok := s.among(all)
	if !ok {
		out, _ = Sound{Speed: s.Speed, Pitch: s.Pitch}.among(all)
	}
	return out
}

func refuse(reason, detail string) error {
	return &authority.Refusal{Code: "invalid_state", Reason: reason, Detail: detail}
}

// work runs f alone, and for a limited time.
func (s *Set) work(ctx context.Context, doing string, f func(ctx context.Context) error) error {
	if s.program == nil || s.store != nil && !s.store.Progress().On {
		return refuse(off, "speech is off on this station. docs/VOICE.md says how to turn it on")
	}
	if s.store != nil && !s.store.Progress().Ready {
		return refuse(unavailable, "the voices are not complete yet. GET /v1/voice says how far they are")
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

// Say returns the sound of a sentence. What how leaves open is as usual.
func (s *Set) Say(ctx context.Context, sentence string, how, usual Sound) (wav []byte, err error) {
	unknown := false
	err = s.work(ctx, "speaking", func(ctx context.Context) error {
		about, err := s.program.About(ctx)
		if err != nil {
			return err
		}
		if about.Loading || len(about.Voices) == 0 {
			return errors.New("it has no voices yet")
		}
		usual = usual.known(about.Voices)
		how = Sound{cmp.Or(how.Voice, usual.Voice), cmp.Or(how.Speed, usual.Speed), cmp.Or(how.Pitch, usual.Pitch)}
		if how, ok := how.among(about.Voices); ok {
			wav, err = s.program.Say(ctx, Words(sentence), how)
			return err
		}
		unknown = true
		return nil
	})
	if err == nil && unknown {
		err = ErrNoVoice
	}
	return wav, err
}

// Sample is what someone hears who chooses a voice.
func Sample(agent string) string {
	return "Hello, I am " + agent + ". 90.3 MHz is on the air."
}
