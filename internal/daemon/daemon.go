// Package daemon runs a station as a long-lived process with its owner socket and,
// if configured, a network port.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/mcp"
	"github.com/lithix-src/aetherrf/internal/station"
	"github.com/lithix-src/aetherrf/internal/ui"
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
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}
	// The servers outlive the station by a moment, so that it can answer until it stops.
	serving, stopServing := context.WithCancel(context.WithoutCancel(ctx))
	defer stopServing()
	running, cancel := context.WithCancel(ctx)
	defer cancel()
	var servers sync.WaitGroup
	var socketErr error
	servers.Go(func() {
		socketErr = serveUntil(serving, newServer(st.Handler(), log), ln)
		cancel()
	})
	if n := opts.Config.Network; n.Listen != "" {
		h := ui.Handler(st.NetworkHandler())
		if opts.Config.MCP.Enabled {
			h = mcp.Handler(h, st, opts.Version, log)
			log.Info("agents can connect through MCP", "path", mcp.Path)
		}
		servers.Go(func() { serveNetwork(serving, n, h, log) })
	} else if opts.Config.MCP.Enabled {
		log.Warn("MCP is turned on, but agents cannot reach it: no network port is open")
	}

	runErr := st.Run(running)
	stopServing()
	servers.Wait()
	if socketErr != nil {
		runErr = errors.Join(runErr, fmt.Errorf("owner socket: %w", socketErr))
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
