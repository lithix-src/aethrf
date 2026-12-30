package api

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/speech"
)

func (s *Server) voice(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	return s.source.Speech().State(r.Context()), nil
}

// transcribe keeps nothing: the sound is gone once this returns.
func (s *Server) transcribe(r *http.Request, _ authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	raw, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, speech.MostBytes))
	if err != nil {
		return nil, invalid("the sound could not be read, or is longer than %d seconds", speech.Longest)
	}
	wav, seconds, err := speech.Check(raw)
	if err != nil {
		return nil, invalid("the sound cannot be used: %v", err)
	}
	text, err := s.source.Speech().Hear(r.Context(), wav, seconds)
	return object{"text": text, "seconds": seconds}, err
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
	text, err := o.control.Discussions().Sentence(r.Context(), p, r.PathValue("discussion_id"), question, int(sentence))
	if err != nil {
		return nil, err
	}
	wav, err := o.source.Speech().Say(r.Context(), text, voice)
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
