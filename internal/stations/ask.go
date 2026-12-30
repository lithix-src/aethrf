package stations

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/models"
)

const (
	answerTime = 15 * time.Second // For a whole answer, with looking at the login.
	fileTime   = 10 * time.Minute
	trustTime  = time.Minute // How long a login that was looked at is used.
	mostAnswer = 16 << 20    // Bytes. Many spectra are the longest answer.
	mostDetail = 300         // Characters of an explanation.
)

var (
	// ErrUnknown means that there is no such station.
	ErrUnknown = errors.New("there is no such other station")
	// ErrNotPassedOn means that nothing was asked.
	ErrNotPassedOn = errors.New("this is not among what can be read at another station")
)

// Refusal is what the other station itself answered in place of data.
type Refusal struct {
	Status       int    `json:"-"`
	Code         string `json:"code"`
	Reason       string `json:"reason"`
	Detail       string `json:"detail"`
	OldestCursor string `json:"oldest_cursor"`
	MissedEvents int64  `json:"missed_events"`
}

func (r *Refusal) Error() string { return r.Code + ": " + r.Detail }

// passed are the refusals that make sense to whoever asked.
var passed = map[int][]string{
	http.StatusBadRequest: {"invalid_parameter", "window_too_large"},
	http.StatusNotFound:   {"not_found"},
	http.StatusConflict:   {"invalid_state"},
	http.StatusGone:       {"cursor_expired", "cursor_unknown_journal", "spectrum_expired", "audio_expired", "video_expired"},
}

// Read asks a station for one of Paths. The answer is one JSON object, which nobody checked.
func (s *Set) Read(ctx context.Context, id, path string) (json.RawMessage, State, error) {
	o, path, err := s.pick(id, path, Paths)
	if err != nil {
		return nil, State{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, answerTime)
	defer cancel()
	var out json.RawMessage
	if err := s.trusted(ctx, o); err != nil {
		return nil, State{}, err
	}
	err = o.object(ctx, path, &out)
	s.note(ctx, o, unlessRefused(err))
	at, _ := s.Find(id)
	return out, at, err
}

// File is a recording, a video or a picture, or a part of one. The caller closes the body.
type File struct {
	Status int
	Header http.Header
	Body   io.ReadCloser
}

// Types are the kinds of files that are passed on.
var types = []string{"audio/wav", "video/mp4", "image/png"}

// File asks a station for one of Files. part is a Range header, or empty.
func (s *Set) File(ctx context.Context, id, path, part string) (File, error) {
	o, path, err := s.pick(id, path, Files)
	if err != nil {
		return File{}, err
	}
	first, cancel := context.WithTimeout(ctx, answerTime)
	defer cancel()
	if err := s.trusted(first, o); err != nil {
		return File{}, err
	}
	whole, end := context.WithTimeout(ctx, fileTime)
	resp, err := o.ask(whole, path, part)
	if err == nil && !slices.Contains(types, resp.Header.Get("Content-Type")) {
		_ = resp.Body.Close()
		err = &Failure{NotUnderstood, "It sent something that is no recording, video or picture."}
	}
	s.note(ctx, o, unlessRefused(err))
	if err != nil {
		end()
		return File{}, err
	}
	return File{resp.StatusCode, resp.Header, &body{resp.Body, end}}, nil
}

type body struct {
	io.ReadCloser
	end func()
}

func (b *body) Close() error { defer b.end(); return b.ReadCloser.Close() }

func (s *Set) pick(id, wanted string, list []string) (*other, string, error) {
	o := s.find(id)
	if o == nil {
		return nil, "", ErrUnknown
	}
	path, ok := allowed(list, wanted)
	if !ok {
		return nil, "", ErrNotPassedOn
	}
	return o, path, nil
}

// unlessRefused is nil also if the station refused something, because then it answered.
func unlessRefused(err error) error {
	if r := (*Refusal)(nil); errors.As(err, &r) {
		return nil
	}
	return err
}

// trusted makes sure that the login may only read, and that this is another station of the same
// mode. Requests that come together look at it once.
func (s *Set) trusted(ctx context.Context, o *other) error {
	s.mu.Lock()
	looks := o.looks
	s.mu.Unlock()
	select {
	case o.gate <- struct{}{}:
	case <-ctx.Done():
		return &Failure{NotReached, "No answer came in time."}
	}
	defer func() { <-o.gate }()
	if !o.checked.IsZero() && time.Since(o.checked) < trustTime {
		return nil
	}
	s.mu.Lock()
	waited := o.looks != looks
	s.mu.Unlock()
	if waited && o.result != nil {
		return o.result
	}
	return s.check(ctx, o)
}

func (s *Set) check(ctx context.Context, o *other) error {
	err := s.look(ctx, o)
	s.note(ctx, o, err)
	s.mu.Lock()
	o.looks++
	s.mu.Unlock()
	o.result, o.checked = err, time.Now()
	if err != nil {
		o.checked = time.Time{}
	}
	return err
}

func (s *Set) look(ctx context.Context, o *other) error {
	var me struct {
		Kind   string   `json:"kind"`
		Scopes []string `json:"scopes"`
	}
	var station struct {
		StationID string `json:"station_id"`
		Mode      string `json:"mode"`
		Version   string `json:"version"`
		Journal   struct {
			ID    string `json:"id"` // Older versions do not say it.
			State string `json:"state"`
		} `json:"journal"`
	}
	if err := o.sure(ctx, "/v1/me", &me); err != nil {
		return err
	}
	if me.Kind != "standalone" || !slices.Equal(me.Scopes, []string{"observe"}) {
		return &Failure{LoginMayDoMore, "Its login is not of the kind standalone with only observe. Ask its owner for one that can only read."}
	}
	if err := o.sure(ctx, "/v1/station", &station); err != nil {
		return err
	}
	switch {
	case station.StationID == "" || station.Journal.State == "":
		return &Failure{NotUnderstood, "It is no AetherRF station that this version understands."}
	case station.Journal.ID == s.own.Journal:
		return &Failure{Itself, "This is the same station, or one that began with a copy of its records."}
	case station.Mode != string(s.own.Mode):
		return &Failure{OtherMode, "One of the two is a simulation. Made-up data is never shown beside real data."}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	o.state.StationID, o.state.Version = short(station.StationID), short(station.Version)
	return nil
}

// sure reads what every station has. That it refuses is a failure.
func (o *other) sure(ctx context.Context, path string, into any) error {
	var raw json.RawMessage
	err := o.object(ctx, path, &raw)
	if err == nil {
		err = json.Unmarshal(raw, into)
	}
	if f := (*Failure)(nil); err != nil && !errors.As(err, &f) {
		return &Failure{NotUnderstood, "It is no AetherRF station that this version understands."}
	}
	return err
}

func (o *other) object(ctx context.Context, path string, into *json.RawMessage) error {
	resp, err := o.ask(ctx, path, "")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, mostAnswer+1))
	switch {
	case err != nil:
		return &Failure{NotReached, "Its answer broke off."}
	case len(raw) > mostAnswer:
		return &Failure{NotUnderstood, "Its answer is too long. Ask for less."}
	case !bytes.HasPrefix(raw, []byte("{")) || !json.Valid(raw):
		return &Failure{NotUnderstood, "Its answer cannot be understood."}
	}
	*into = raw
	return nil
}

func (o *other) ask(ctx context.Context, path, part string) (*http.Response, error) {
	resp, err := o.way.Get(ctx, path, part)
	if err != nil {
		return nil, because(err)
	}
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusPartialContent && part != "" {
		return resp, nil
	}
	defer func() { _ = resp.Body.Close() }()
	switch status := resp.StatusCode; status {
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, &Failure{LoginRefused, "It does not accept the login, or that may not read. Its owner may have revoked it."}
	case http.StatusRequestedRangeNotSatisfiable:
		return nil, &Refusal{Status: http.StatusBadRequest, Code: "invalid_parameter", Detail: "the file has no such part"}
	default:
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		r := Refusal{Status: status}
		if err := json.Unmarshal(raw, &r); err != nil || !slices.Contains(passed[status], r.Code) {
			return nil, &Failure{NotUnderstood, fmt.Sprintf("It answers with status %d. It may be another version, or no AetherRF station.", status)}
		}
		r.Detail, r.Reason = short(r.Detail), short(r.Reason)
		return nil, &r
	}
}

// because says in the words of this package why no answer came.
func because(err error) error {
	var f *models.Failure
	if !errors.As(err, &f) {
		return &Failure{NotReached, "It cannot be reached."}
	}
	switch f.Reason {
	case models.OtherCertificate:
		return &Failure{OtherCertificate, "Whoever answers there has another certificate than the one that the owner compared, so nothing was sent."}
	case models.PublicAddress:
		return &Failure{NotPrivate, "Its name leads to an address outside of private networks, so nothing was sent."}
	case "not_an_api", "bad_certificate":
		return &Failure{NotUnderstood, f.Detail}
	}
	return &Failure{NotReached, f.Detail}
}

func short(s string) string {
	if r := []rune(s); len(r) > mostDetail {
		return string(r[:mostDetail]) + "…"
	}
	return s
}
