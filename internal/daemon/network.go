package daemon

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/devicecert"
	"github.com/lithix-src/aetherrf/internal/logs"
)

// How long to wait before trying again to open a port that did not open.
const (
	firstRetry = 500 * time.Millisecond
	lastRetry  = time.Minute
)

// opener opens a port. It is called again after each failure.
type opener func(ctx context.Context) (net.Listener, error)

// serveNetwork keeps an optional port open until ctx ends. Its failures are logged and
// retried, never returned: an address that is not there yet must not stop the station
// from observing, and the owner's socket works without it.
func serveNetwork(ctx context.Context, port string, open opener, h http.Handler, log *logs.Log) {
	retry := firstRetry
	for ctx.Err() == nil {
		ln, err := open(ctx)
		if err == nil {
			log.Write(logs.PortOpen, logs.Fields{Port: port, Address: ln.Addr().String()})
			retry = firstRetry
			err = serveUntil(ctx, newServer(h, log), ln)
		}
		if ctx.Err() != nil {
			return
		}
		log.Write(logs.PortFailed, logs.Fields{Port: port, RetrySeconds: retry.Seconds(), Err: err})
		select {
		case <-ctx.Done():
		case <-time.After(retry):
		}
		retry = min(2*retry, lastRetry)
	}
}

// ordinary opens network.listen, encrypted if the owner gave a certificate.
func ordinary(n config.Network) opener {
	return func(ctx context.Context) (net.Listener, error) {
		if n.TLSCert == "" {
			return new(net.ListenConfig).Listen(ctx, "tcp", n.Listen)
		}
		cert, err := tls.LoadX509KeyPair(n.TLSCert, n.TLSKey)
		if err != nil {
			return nil, err
		}
		return encrypted(ctx, n.Listen, cert)
	}
}

// direct opens the port for the owner's other devices, with the station's own certificate.
func direct(n config.Network, dir string) opener {
	return func(ctx context.Context) (net.Listener, error) {
		cert, err := devicecert.Load(dir, n.DirectNames, time.Now())
		if err != nil {
			return nil, err
		}
		return encrypted(ctx, n.DirectListen, cert)
	}
}

func encrypted(ctx context.Context, address string, cert tls.Certificate) (net.Listener, error) {
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	return tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}), nil
}

// privateOnly refuses senders on the internet, for example if a router passes the port on. A
// container engine may show its own address instead of theirs. So this is a second barrier,
// and the first is not to pass the port on.
func privateOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if from, err := netip.ParseAddrPort(r.RemoteAddr); err != nil || !config.Private(from.Addr()) {
			http.Error(w, "This port is only for private networks.", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func newServer(h http.Handler, log *logs.Log) *http.Server {
	return &http.Server{
		Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10,
		ErrorLog: log.Lines(logs.ConnectionTrouble),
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
