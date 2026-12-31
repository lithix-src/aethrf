package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/speech"
)

func (s *Server) voice(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	return s.source.Speech().State(r.Context(), s.source.Live().UI.Agent()), nil
}

// putVoice answers at once. The download goes on by itself.
func (o operations) putVoice(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		On     *bool `json:"on"`
		Delete bool  `json:"delete_download"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	on := given(f, "on", b.On)
	if f.err != nil {
		return nil, f.err
	}
	if on && b.Delete {
		return nil, invalid("delete_download is only for turning it off")
	}
	if err := o.control.SetVoice(r.Context(), p, on, b.Delete); err != nil {
		return nil, err
	}
	return o.source.Speech().State(r.Context(), o.source.Live().UI.Agent()), nil
}

// transcribe keeps nothing: the sound is gone once this returns.
func (s *Server) transcribe(r *http.Request, _ authority.Principal) (any, error) {
	q := query(r, "wake")
	wake := q.values.Get("wake")
	if q.err != nil {
		return nil, q.err
	}
	if q.values.Has("wake") && !speech.Wakes(wake) {
		return nil, invalid("wake: there is no such word. GET /v1/voice has them")
	}
	raw, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, speech.MostBytes))
	if err != nil {
		return nil, invalid("the sound could not be read, or is longer than %d seconds", speech.Longest)
	}
	wav, seconds, err := speech.Check(raw)
	if err != nil {
		return nil, invalid("the sound cannot be used: %v", err)
	}
	if wake != "" {
		text, woken, err := s.source.Speech().HearAfter(r.Context(), wav, seconds, wake, s.source.Live().UI.Agent())
		return object{"text": text, "seconds": seconds, "woken": woken}, err
	}
	text, err := s.source.Speech().Hear(r.Context(), wav, seconds)
	return object{"text": text, "seconds": seconds}, err
}

func (f *fields) name(name string) {
	err := config.CheckAgentName(name)
	f.check(err == nil, "%v", err)
}

// checkName changes nothing. Only who can set the name can use the speech program for it.
func (s *Server) checkName(r *http.Request, _ authority.Principal) (any, error) {
	var b struct {
		Name *string `json:"name"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	name := given(f, "name", b.Name)
	if f.name(name); f.err != nil {
		return nil, f.err
	}
	return s.source.Speech().TryName(r.Context(), name)
}

func (o operations) speakAnswer(r *http.Request, p authority.Principal) (any, error) {
	q := query(r, "sentence", "voice")
	sentence, voice := q.integer("sentence", 1, 1, 10), q.values.Get("voice")
	if q.err != nil {
		return nil, q.err
	}
	question, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return nil, journal.ErrNotFound
	}
	text, err := o.control.Discussions().Sentence(r.Context(), p, r.PathValue("discussion_id"), question, sentence)
	if err != nil {
		return nil, err
	}
	return o.aloud(r, text, voice)
}

// speakSummary says a sentence of the view that is shown, if whoever arranged it asked for that.
func (s *Server) speakSummary(r *http.Request, p authority.Principal) (any, error) {
	q := query(r, "view", "sentence", "voice")
	view, sentence, voice := q.values.Get("view"), q.integer("sentence", 1, 1, 10), q.values.Get("voice")
	if q.err != nil {
		return nil, q.err
	}
	if view == "" {
		return nil, invalid("view: the ID of the view is needed")
	}
	now, err := s.shown(r.Context(), p)
	if err != nil {
		return nil, err
	}
	shown, _ := now.(object)["view"].(object)
	say, _ := shown["say"].([]string)
	if shown["id"] != view || sentence > len(say) {
		return nil, journal.ErrNotFound
	}
	return s.aloud(r, say[sentence-1], voice)
}

func (s *Server) aloud(r *http.Request, text, voice string) (any, error) {
	wav, err := s.source.Speech().Say(r.Context(), text, voice)
	if errors.Is(err, speech.ErrNoVoice) {
		return nil, invalid("voice: %v", err)
	} else if err != nil {
		return nil, err
	}
	return raw(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Content-Length", strconv.Itoa(len(wav)))
		if r.Method != http.MethodHead {
			_, _ = w.Write(wav)
		}
	}), nil
}
