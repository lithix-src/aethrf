// Package daemon runs a station as a long-lived process with its owner socket and,
// if configured, a network port.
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
	"sync"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/logs"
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
	defer func() {
		if err != nil {
			st.Log().Keep(logs.StationFailed, logs.Fields{Err: err})
		}
		err = errors.Join(err, st.Close())
	}()

	// Opened after the station: only the owner of the data lock may replace the socket.
	ln, err := listen(ctx, opts.Config.Socket)
	if err != nil {
		return fmt.Errorf("owner socket: %w", err)
	}
	log := st.Log()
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
	n := opts.Config.Network
	if n.Listen != "" || n.DirectListen != "" {
		h := agentsIfAllowed(st, ui.Handler(st.NetworkHandler()), opts.Version, log)
		on := st.Live().AgentAccess
		log.Write(logs.AgentAccess, logs.Fields{Enabled: &on})
		if n.Listen != "" {
			servers.Go(func() { serveNetwork(serving, "network", ordinary(n), h, log) })
		}
		if n.DirectListen != "" {
			servers.Go(func() {
				serveNetwork(serving, "direct", direct(n, opts.Config.DataDir), privateOnly(h), log)
			})
		}
	} else if st.Live().AgentAccess {
		log.Write(logs.AgentsCutOff, logs.Fields{})
	}

	if n.GuestListen != "" {
		servers.Go(func() { serveGuests(serving, n.GuestListen, st, log) })
	}

	runErr := st.Run(running)
	stopServing()
	servers.Wait()
	if socketErr != nil {
		runErr = errors.Join(runErr, fmt.Errorf("owner socket: %w", socketErr))
	}
	return runErr
}

// agentsIfAllowed adds the MCP endpoint while the owner allows it. Otherwise its path is as
// unknown as any other.
func agentsIfAllowed(st *station.Station, page http.Handler, version string, log *logs.Log) http.Handler {
	agents := mcp.Handler(page, st, version, log)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if st.Live().AgentAccess {
			agents.ServeHTTP(w, r)
			return
		}
		page.ServeHTTP(w, r)
	})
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
