// Package daemon runs a station as a long-lived process with its owner socket.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/station"
)

const drainTime = 3 * time.Second

// Run opens the station, serves the owner socket, and blocks until ctx ends. If the
// socket fails, the station stops too, so that the service manager restarts both.
func Run(ctx context.Context, opts station.Options) (err error) {
	st, err := station.Open(ctx, opts)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, st.Close()) }()

	// Opened after the station: only the owner of the data lock may replace the socket.
	ln, err := listen(ctx, opts.Config.Socket)
	if err != nil {
		return fmt.Errorf("owner socket: %w", err)
	}
	srv := &http.Server{
		Handler: st.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10,
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	served := make(chan error, 1)
	go func() {
		served <- srv.Serve(ln)
		cancel()
	}()

	runErr := st.Run(ctx)
	drain, stop := context.WithTimeout(context.WithoutCancel(ctx), drainTime)
	defer stop()
	if srv.Shutdown(drain) != nil {
		_ = srv.Close()
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		runErr = errors.Join(runErr, fmt.Errorf("owner socket: %w", err))
	}
	return runErr
}

// listen creates the socket so that only the service user and group can open it.
func listen(ctx context.Context, path string) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	// A crash leaves the old socket behind. Remove that, but nothing else.
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	case info.Mode()&fs.ModeSocket == 0:
		return nil, fmt.Errorf("%s exists and is not a socket", path)
	default:
		if err := os.Remove(path); err != nil {
			return nil, err
		}
	}
	// With the umask there is no moment at which others could connect.
	old := syscall.Umask(0o117)
	defer syscall.Umask(old)
	return new(net.ListenConfig).Listen(ctx, "unix", path)
}
