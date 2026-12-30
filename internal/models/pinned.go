package models

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

// The reasons of a Failure that only a Pinned has.
const (
	OtherCertificate = "other_certificate"
	PublicAddress    = "public_address"
)

const (
	headerTime = 10 * time.Second
	idleTime   = 30 * time.Second
	mostAtOnce = 8
)

var errOtherCertificate = errors.New("the certificate is not the one that the owner compared")

// Pinned reads from one address of a private network, always encrypted, and only if whoever is
// there has one certain certificate. Nothing is sent to anybody else.
type Pinned struct {
	address, login string
	way            *http.Transport
	client         *http.Client
}

// NewPinned connects to nothing yet. fingerprint is the SHA-256 of the certificate in hexadecimal.
func NewPinned(n Network, address, fingerprint, login string) *Pinned {
	way := transport(config.Connection{}, n, true)
	way.DisableKeepAlives, way.IdleConnTimeout, way.ResponseHeaderTimeout = false, idleTime, headerTime
	way.MaxConnsPerHost, way.MaxIdleConnsPerHost = mostAtOnce, mostAtOnce
	way.TLSClientConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		// The station made its certificate itself, so nobody vouches for it. VerifyConnection, which
		// also runs for a resumed session, accepts exactly that one.
		InsecureSkipVerify: true, //nolint:gosec // See above.
		VerifyConnection: func(s tls.ConnectionState) error {
			if len(s.PeerCertificates) == 0 || mark(s.PeerCertificates[0]) != fingerprint {
				return errOtherCertificate
			}
			return nil
		},
	}
	return &Pinned{address: address, login: login, way: way, client: &http.Client{
		Transport: way, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func mark(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return hex.EncodeToString(sum[:])
}

// Get reads path, which begins with a slash, or the part of it that a Range header names. The
// caller closes the body. An error is a *Failure, without the address and the login.
func (p *Pinned) Get(ctx context.Context, path, part string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+p.address+path, nil)
	if err != nil {
		return nil, &Failure{Reason: "not_an_api", Detail: "The address cannot be used."}
	}
	r.Header.Set("Authorization", "Bearer "+p.login)
	if part != "" {
		r.Header.Set("Range", part)
	}
	resp, err := p.client.Do(r)
	if errors.Is(err, errOtherCertificate) {
		return nil, &Failure{Reason: OtherCertificate, Detail: "Whoever answers there has another certificate."}
	}
	if err != nil {
		return nil, (&Client{}).failure(ctx, err, "the connection broke")
	}
	return resp, nil
}

// Close ends the connections that nobody uses.
func (p *Pinned) Close() { p.way.CloseIdleConnections() }
