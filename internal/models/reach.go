package models

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

const mostReached = 4 << 20 // Bytes of one answer.

// Way leads to a program that an owner registered.
type Way struct {
	URL         string
	Key         config.Secret
	Header      string // That carries the key. Empty is the usual one.
	AllowPublic bool
}

// Reach is an HTTP client that leaves the station only for the address of one way. Whatever a
// server answers, it follows no redirect and takes the key nowhere else.
type Reach struct {
	HTTP *http.Client

	way  Way
	to   *url.URL
	next http.RoundTripper

	mu    sync.Mutex
	first *Failure // Because what uses the client may hide it.
	sent  bool
	said  int // The last status.
}

// NewReach connects to nothing. Everything through it ends after most.
func NewReach(w Way, n Network, most time.Duration) (*Reach, error) {
	to, err := url.Parse(w.URL)
	if err != nil {
		return nil, &Failure{Reason: "not_an_api", Detail: "The address cannot be used."}
	}
	t := transport(config.Connection{AllowPublic: w.AllowPublic}, n, to.Scheme == "https")
	t.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: n.Roots()}
	r := &Reach{way: w, to: to, next: t}
	r.HTTP = &http.Client{Transport: r, Timeout: most, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return r, nil
}

// RoundTrip implements http.RoundTripper.
func (r *Reach) RoundTrip(q *http.Request) (*http.Response, error) {
	resp, f := r.round(q)
	if f == nil {
		return resp, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.first == nil {
		r.first = f
	}
	return nil, f
}

func (r *Reach) round(q *http.Request) (*http.Response, *Failure) {
	if q.URL.Scheme != r.to.Scheme || q.URL.Host != r.to.Host {
		return nil, &Failure{Reason: "not_an_api", Detail: "It leads to another address. The station does not follow it."}
	}
	q = q.Clone(q.Context())
	q.Header.Set("User-Agent", "aetherrf")
	if key := string(r.way.Key); key != "" {
		if r.way.Header != "" {
			q.Header.Set(r.way.Header, key)
		} else {
			q.Header.Set("Authorization", "Bearer "+key)
		}
	}
	resp, err := r.next.RoundTrip(q)
	if err != nil {
		f := (&Client{}).failure(q.Context(), err, "the connection broke")
		r.mu.Lock()
		r.sent, r.said = !unsent[f.Reason], 0
		r.mu.Unlock()
		return nil, f
	}
	r.mu.Lock()
	r.sent, r.said = true, resp.StatusCode
	r.mu.Unlock()
	f := &Failure{Status: resp.StatusCode}
	switch s := resp.StatusCode; {
	case s >= 300 && s < 400:
		f.Reason, f.Detail = "not_an_api", "It leads to another address. The station does not follow it."
	case s == http.StatusUnauthorized || s == http.StatusForbidden:
		f.Reason, f.Detail = "key_refused", "The server does not accept the token."
		if r.way.Key == "" {
			f.Detail = "The server asks for a token, and none is set."
		}
	default:
		resp.Body = &capped{ReadCloser: resp.Body, left: mostReached}
		return resp, nil
	}
	_ = resp.Body.Close()
	return nil, f
}

// unsent are failures before a request can have arrived.
var unsent = map[string]bool{"public_address": true, "not_encrypted": true, "no_such_host": true, "bad_certificate": true, "refused": true}

// Failure names why something through this client did not work. sent is whether the last request
// can have been carried out: it left, and nothing said no to it.
func (r *Reach) Failure(ctx context.Context, err error, otherwise string) (f *Failure, sent bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sent = r.sent && (r.said < 300 || r.said >= 500)
	if r.first != nil && ctx.Err() == nil {
		return r.first, sent
	}
	if errors.As(err, &f) {
		return f, sent
	}
	if f = (&Client{}).failure(ctx, err, otherwise); f.Reason == "not_an_api" && r.said >= 400 {
		f.Detail = fmt.Sprintf("It answers with status %d.", r.said)
	}
	return f, sent
}

// Hide removes the key from a text of the server, because some repeat it.
func (r *Reach) Hide(text string) string {
	if key := string(r.way.Key); key != "" {
		return strings.ReplaceAll(text, key, "…")
	}
	return text
}

type capped struct {
	io.ReadCloser
	left int
}

func (c *capped) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, errors.New("the answer is too long")
	}
	n, err := c.ReadCloser.Read(p[:min(len(p), c.left)])
	c.left -= n
	return n, err
}
