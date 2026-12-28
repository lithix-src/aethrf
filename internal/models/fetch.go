package models

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

const (
	fetchTime = 15 * time.Second
	mostFetch = 1 << 20 // Bytes.
)

// Fetch reads one page of the internet, always encrypted. It follows no redirect, keeps no
// cookie, and an error holds neither the address nor the headers.
func Fetch(ctx context.Context, n Network, address string, headers http.Header) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTime)
	defer cancel()
	way := transport(config.Connection{AllowPublic: true}, n, true)
	way.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: n.Roots()}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil || r.URL.Scheme != "https" {
		return nil, &Failure{Reason: "not_encrypted", Detail: "The address cannot be used."}
	}
	r.Header = headers
	resp, err := (&http.Client{Transport: way, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(r)
	if err != nil {
		return nil, (&Client{}).failure(ctx, err, "the connection broke")
	}
	defer func() { _ = resp.Body.Close() }()
	switch s := resp.StatusCode; {
	case s == http.StatusOK:
	case s == http.StatusTooManyRequests:
		return nil, &Failure{Reason: "server_error", Status: s, Wait: resp.Header.Get("Retry-After"), Detail: "It asks to wait before the next search."}
	case s == http.StatusUnauthorized || s == http.StatusForbidden:
		return nil, &Failure{Reason: "key_refused", Status: s, Detail: "It does not let this station search."}
	default:
		return nil, &Failure{Reason: "server_error", Status: s, Detail: fmt.Sprintf("It answers with status %d.", s)}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, mostFetch))
	if err != nil {
		return nil, (&Client{}).failure(ctx, err, "its answer broke off")
	}
	return body, nil
}
