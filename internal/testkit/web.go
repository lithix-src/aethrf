package testkit

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"
)

// WebCall is one request that a made-up place on the internet got.
type WebCall struct {
	Host, Path string
	Query      url.Values
	Header     http.Header
}

// Web stands for the places on the internet that a model can search. The hosts that it knows
// lead there, encrypted, and everything else stays as it was.
type Web struct {
	// Answers by host. Status is 200 if it is zero.
	Answers map[string]WebAnswer
	// Instead answers for all of them, if it is there.
	Instead http.Handler

	mu    sync.Mutex
	calls []WebCall
	ln    *pipes
	roots *x509.CertPool
}

// WebAnswer is what a host says to every request.
type WebAnswer struct {
	Status int
	Body   string
	Header http.Header
}

const webAddress = "198.51.100.7"

// Calls returns every request so far.
func (w *Web) Calls() []WebCall {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]WebCall(nil), w.calls...)
}

// Say changes the answer of a host.
func (w *Web) Say(host string, a WebAnswer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.Answers[host] = a
}

func (w *Web) knows(host string) bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	_, ok := w.Answers[host]
	return ok
}

// Serve answers until a test in a synctest bubble ends. Both ends of a connection say
// goodbye when it closes, and give up after 5 s because a pipe holds nothing.
func (w *Web) Serve(t testing.TB) {
	stop := w.Start()
	t.Cleanup(func() { stop(); time.Sleep(10 * time.Second) })
}

// Start answers until stop is called.
func (w *Web) Start() (stop func()) {
	hosts := []string{}
	for host := range w.Answers {
		hosts = append(hosts, host)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	// The clock of a test starts in the year 2000.
	about := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: hosts, NotBefore: time.Unix(0, 0), NotAfter: time.Unix(1<<33, 0), IsCA: true, BasicConstraintsValid: true}
	raw, err := x509.CreateCertificate(rand.Reader, about, about, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}
	own, err := x509.ParseCertificate(raw)
	if err != nil {
		panic(err)
	}
	w.roots = x509.NewCertPool()
	w.roots.AddCert(own)
	w.ln = &pipes{conns: make(chan net.Conn), done: make(chan struct{})}
	srv := &http.Server{Handler: http.HandlerFunc(w.answer), ReadHeaderTimeout: time.Hour}
	secure := tls.NewListener(w.ln, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{raw}, PrivateKey: key}}})
	ended := make(chan struct{})
	go func() { defer close(ended); _ = srv.Serve(secure) }()
	return func() { _ = srv.Close(); <-ended }
}

func (w *Web) answer(out http.ResponseWriter, r *http.Request) {
	w.mu.Lock()
	w.calls = append(w.calls, WebCall{r.Host, r.URL.Path, r.URL.Query(), r.Header.Clone()})
	a := w.Answers[r.Host]
	w.mu.Unlock()
	if w.Instead != nil {
		w.Instead.ServeHTTP(out, r)
		return
	}
	for name, values := range a.Header {
		out.Header()[name] = values
	}
	if a.Status != 0 {
		out.WriteHeader(a.Status)
	}
	_, _ = out.Write([]byte(a.Body))
}

func jsonOf(v any) string { raw, _ := json.Marshal(v); return string(raw) }

// WikipediaSays is an answer of Wikipedia's search with one article.
func WikipediaSays(title, text string) WebAnswer {
	return WebAnswer{Body: jsonOf(map[string]any{"batchcomplete": true, "query": map[string]any{"pages": []any{
		map[string]any{"pageid": 1, "ns": 0, "title": title, "index": 1, "extract": text, "fullurl": "https://en.wikipedia.org/wiki/" + url.PathEscape(title)},
	}}})}
}

// BraveSays is an answer of Brave Search with one page.
func BraveSays(title, address, text string) WebAnswer {
	return WebAnswer{Body: jsonOf(map[string]any{"type": "search", "web": map[string]any{"type": "search", "results": []any{
		map[string]any{"title": title, "url": address, "description": text},
	}}})}
}
