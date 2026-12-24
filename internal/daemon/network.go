package daemon

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

// How long to wait before trying again to open a port that did not open.
const (
	firstRetry = 500 * time.Millisecond
	lastRetry  = time.Minute
)

// serveNetwork keeps the optional port open until ctx ends. Its failures are logged and
// retried, never returned: an address that is not there yet must not stop the station
// from observing, and the owner's socket works without it.
func serveNetwork(ctx context.Context, n config.Network, h http.Handler, log *slog.Logger) {
	retry := firstRetry
	for ctx.Err() == nil {
		ln, err := openPort(ctx, n)
		if err == nil {
			log.Info("network API is open", "address", ln.Addr().String(), "tls", n.TLSCert != "")
			retry = firstRetry
			err = serveUntil(ctx, newServer(h, log), ln)
		}
		if ctx.Err() != nil {
			return
		}
		log.Error("network API is not available, will retry", "address", n.Listen, "retry_in", retry, "err", err)
		select {
		case <-ctx.Done():
		case <-time.After(retry):
		}
		retry = min(2*retry, lastRetry)
	}
}

func openPort(ctx context.Context, n config.Network) (net.Listener, error) {
	var cfg *tls.Config
	if n.TLSCert != "" {
		cert, err := tls.LoadX509KeyPair(n.TLSCert, n.TLSKey)
		if err != nil {
			return nil, err
		}
		cfg = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	}
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", n.Listen)
	if err != nil || cfg == nil {
		return ln, err
	}
	return tls.NewListener(ln, cfg), nil
}

func newServer(h http.Handler, log *slog.Logger) *http.Server {
	return &http.Server{
		Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10,
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelDebug),
	}
}

// serveUntil serves until ctx ends or the listener fails, and lets open requests finish.
func serveUntil(ctx context.Context, srv *http.Server, ln net.Listener) error {
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	drain, stop := context.WithTimeout(context.WithoutCancel(ctx), drainTime)
	defer stop()
	if srv.Shutdown(drain) != nil {
		_ = srv.Close()
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
