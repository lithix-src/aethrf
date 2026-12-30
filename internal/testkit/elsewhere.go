package testkit

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"testing"
	"time"
)

// FarHost is where the other station is.
const FarHost = "cabin.lan:8443"

// Elsewhere is a network with another station in it, behind its encrypted port. It implements
// models.Network.
type Elsewhere struct {
	// Model is what every other address leads to, if anything.
	*Model
	// Station is who answers, unless Say was called.
	Station *World

	mu      sync.Mutex
	cert    tls.Certificate
	asked   []*http.Request
	down    bool
	instead http.HandlerFunc
	address string
	ln      *pipes
}

// ServeElsewhere answers until a test in a synctest bubble ends.
func ServeElsewhere(t testing.TB, far *World) *Elsewhere {
	e := &Elsewhere{Model: &Model{Down: true}, Station: far, address: "192.168.7.7", ln: &pipes{conns: make(chan net.Conn), done: make(chan struct{})}}
	e.Renew()
	srv := &http.Server{Handler: http.HandlerFunc(e.answer), ReadHeaderTimeout: time.Hour}
	secure := tls.NewListener(e.ln, &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
		e.mu.Lock()
		defer e.mu.Unlock()
		c := e.cert
		return &c, nil
	}})
	ended := make(chan struct{})
	go func() { defer close(ended); _ = srv.Serve(secure) }()
	// Both ends of a connection say goodbye, and give up after 5 s because a pipe holds nothing.
	t.Cleanup(func() { _ = srv.Close(); <-ended; time.Sleep(10 * time.Second) })
	return e
}

func (e *Elsewhere) answer(w http.ResponseWriter, r *http.Request) {
	e.mu.Lock()
	e.asked = append(e.asked, r.Clone(context.Background()))
	instead := e.instead
	e.mu.Unlock()
	if instead != nil {
		instead(w, r)
		return
	}
	e.Station.st.NetworkHandler().ServeHTTP(w, r)
}

// Asked returns every request that arrived there.
func (e *Elsewhere) Asked() []*http.Request {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]*http.Request(nil), e.asked...)
}

// Renew gives the station another certificate, as if it had been set up anew.
func (e *Elsewhere) Renew() {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	about := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"another-name"}, NotBefore: time.Unix(0, 0), NotAfter: time.Unix(1<<33, 0)}
	raw, err := x509.CreateCertificate(rand.Reader, about, about, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.cert = tls.Certificate{Certificate: [][]byte{raw}, PrivateKey: key}
}

// Fingerprint is that of the certificate now.
func (e *Elsewhere) Fingerprint() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	sum := sha256.Sum256(e.cert.Certificate[0])
	return hex.EncodeToString(sum[:])
}

// Say lets somebody else answer in the place of the station.
func (e *Elsewhere) Say(instead http.HandlerFunc) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.instead = instead
}

// Unplug makes it unreachable, or reachable again.
func (e *Elsewhere) Unplug(down bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.down = down
}

// Lead makes its name lead to another address.
func (e *Elsewhere) Lead(address string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.address = address
}

// Lookup implements models.Network.
func (e *Elsewhere) Lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	if host == "cabin.lan" {
		e.mu.Lock()
		defer e.mu.Unlock()
		return []netip.Addr{netip.MustParseAddr(e.address)}, nil
	}
	return e.Model.Lookup(ctx, host)
}

// Dial implements models.Network.
func (e *Elsewhere) Dial(ctx context.Context, address string) (net.Conn, error) {
	e.mu.Lock()
	down, here := e.down, address == net.JoinHostPort(e.address, "8443")
	e.mu.Unlock()
	switch {
	case !here:
		return e.Model.Dial(ctx, address)
	case down:
		return nil, errors.New("connection refused")
	}
	return e.ln.dial(ctx)
}

// OtherStation is one that an owner added.
type OtherStation struct {
	ID, Name, State, Reason, Detail, Address, Fingerprint, Version string
	StationID                                                      string    `json:"station_id"`
	AskedAt                                                        time.Time `json:"asked_at"`
	AnsweredAt                                                     time.Time `json:"answered_at"`
}

// FromElsewhere is what another station answered.
type FromElsewhere[T any] struct {
	Station struct{ ID, Name string }
	AskedAt time.Time `json:"asked_at"`
	Path    string
	Answer  T
}
