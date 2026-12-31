package models

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"

	"github.com/lithix-src/aetherrf/internal/speech"
)

// mostSpeech is in bytes: a minute of the best voice.
const mostSpeech = 60 * 2 * 48000

// Speech is the program for speech in the container beside the station. The two share one
// socket file and no network, so nothing that is said can go elsewhere.
type Speech struct{ client http.Client }

// NewSpeech connects only when something is asked.
func NewSpeech(socket string) *Speech {
	return &Speech{http.Client{
		Transport: &http.Transport{
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return new(net.Dialer).DialContext(ctx, "unix", socket)
			},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// ask never returns an error with what was sent in it.
func (s *Speech) ask(ctx context.Context, method, path, kind string, body []byte) ([]byte, error) {
	r, err := http.NewRequestWithContext(ctx, method, "http://speech"+path, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("the request could not be made")
	}
	if kind != "" {
		r.Header.Set("Content-Type", kind)
	}
	resp, err := s.client.Do(r)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the speech program answers %s with status %d", path, resp.StatusCode)
	}
	got, err := io.ReadAll(io.LimitReader(resp.Body, mostSpeech+1))
	if err == nil && len(got) > mostSpeech {
		err = errors.New("the answer of the speech program is too long")
	}
	return got, err
}

// About implements speech.Program.
func (s *Speech) About(ctx context.Context) (out speech.About, err error) {
	raw, err := s.ask(ctx, http.MethodGet, "/about", "", nil)
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	return out, err
}

// Hear implements speech.Program.
func (s *Speech) Hear(ctx context.Context, wav []byte) (string, error) {
	raw, err := s.ask(ctx, http.MethodPost, "/hear", "audio/wav", wav)
	if err != nil {
		return "", err
	}
	var out struct {
		Text string `json:"text"`
	}
	return out.Text, json.Unmarshal(raw, &out)
}

// Say implements speech.Program.
func (s *Speech) Say(ctx context.Context, words string, how speech.Sound) ([]byte, error) {
	body, err := json.Marshal(map[string]any{"text": words, "voice": how.Voice, "speed": how.Speed, "pitch": how.Pitch})
	if err != nil {
		return nil, err
	}
	return s.ask(ctx, http.MethodPost, "/say", "application/json", body)
}
