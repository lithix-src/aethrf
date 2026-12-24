// Command aetherrf is the AetherRF observation station.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/station"
)

// version is set by the linker.
var version = "dev"

const usage = `Usage: aetherrf <command> [--config FILE]

Commands:
  serve         run the station
  status        ask the running station how it is, through its owner socket
  health        exit 0 if the running station answers (for health checks)
  check-config  validate the configuration and exit
  version       print the version

The config file defaults to $AETHERRF_CONFIG, then /etc/aetherrf/aetherrf.yaml.
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "aetherrf:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("no command; try: aetherrf help")
	}
	command := args[0]
	switch command {
	case "version":
		_, err := fmt.Fprintln(out, version)
		return err
	case "help", "-h", "--help":
		_, err := fmt.Fprint(out, usage)
		return err
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	path := flags.String("config", defaultConfig(), "configuration file")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	raw, err := os.ReadFile(*path)
	if err != nil {
		return err
	}
	cfg, err := config.Parse(raw, os.Getenv)
	if err != nil {
		return fmt.Errorf("%s: %w", *path, err)
	}
	switch command {
	case "serve":
		return serve(cfg)
	case "status":
		return ask(cfg.Socket, "/v1/station", out)
	case "health":
		return ask(cfg.Socket, "/v1/health", io.Discard)
	case "check-config":
		_, err := fmt.Fprintf(out, "%s is valid: station %s, mode %s, %d duties\n", *path, cfg.StationID, cfg.Mode, len(cfg.Duties))
		return err
	default:
		return fmt.Errorf("unknown command %q; try: aetherrf help", command)
	}
}

func defaultConfig() string {
	if p := os.Getenv("AETHERRF_CONFIG"); p != "" {
		return p
	}
	return "/etc/aetherrf/aetherrf.yaml"
}

func serve(cfg config.Config) error {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// WP3 chooses the hackrf_sweep or simulation adapter here.
	return daemon.Run(ctx, station.Options{
		Config: cfg, Version: version, Logger: log, Receiver: receiver.Unavailable{StationMode: cfg.Mode},
	})
}

// ask reads one resource from the running station and prints it.
func ask(socket, path string, out io.Writer) error {
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", socket)
		},
	}}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://localhost"+path, http.NoBody)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	var body any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	pretty, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("station answered %s: %s", resp.Status, pretty)
	}
	_, err = fmt.Fprintln(out, string(pretty))
	return err
}
