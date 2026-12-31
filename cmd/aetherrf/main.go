// Command aetherrf is the AetherRF observation station.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/daemon"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/receiver/hackrf"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/station"
)

// version is set by the linker.
var version = "dev"

const usage = `Usage: aetherrf <command> [--config FILE]

Commands:
  serve         run the station
  check-config  validate the configuration and exit
  version       print the version
  speed         measure how fast this computer reads television, without a radio
  share-radio   --listen IP:PORT [--radio IP:PORT] [--show-key]
                beside rtl_tcp on another computer: let only your station use that radio

Commands for the owner, through the running station's local socket:
  sign-in       [--phone | --app] [--url URL]
                print a link that opens the web page, signed in as the owner; with --phone
                for another device, with a code to scan; with --app for the Android app
  status        how the station is
  problems      what went wrong in the last 24 hours, and what to do about it
  health        exit 0 if the station answers (for health checks)
  clients       list everyone who can log in over the network
  enroll        --name NAME --kind broker|standalone|owner [--level read|operate|manage|full]
                [--scopes A,B] [--profiles A,B]
                add a client and print its secret, once
  revoke-client ID
                end a client, its grants and its work
  voice         [on|off]
                turn hearing and speaking on or off, or print how it is
  root          whether an owner's rights have to be unlocked over the network, and with what
  root-setup    [--phone] [--url URL]
                print a link that unlocks root once, to set it up or for one more device
  root-reset    turn root off and forget every key and code
  hold          emergency stop: stop the receiver and keep it stopped
  release       end the emergency stop

The config file defaults to $AETHERRF_CONFIG, then /etc/aetherrf/aetherrf.yaml.
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if len(os.Args) > 1 && os.Args[1] == "serve" {
			// The same form as everything else that the station logs.
			logs.Open(screen(slog.LevelInfo), "", time.Now).Write(logs.StationFailed, logs.Fields{Err: err})
		} else {
			fmt.Fprintln(os.Stderr, "aetherrf:", err)
		}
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
	case "speed":
		return speed(out)
	case "share-radio":
		return shareRadio(args[1:], out)
	case "help", "-h", "--help":
		_, err := fmt.Fprint(out, usage)
		return err
	}
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	path := flags.String("config", defaultConfig(), "configuration file")
	page, phone, app := new(string), new(bool), new(bool)
	if command == "root-setup" {
		phone = flags.Bool("phone", false, "for another device, with a code to scan")
		page = flags.String("url", defaultPage(), "address of the web page, if not this computer")
	}
	if command == "sign-in" {
		phone = flags.Bool("phone", false, "a link for another device, with a code to scan")
		app = flags.Bool("app", false, "a code for the Android app, which can report and view, and is no owner")
		page = flags.String("url", defaultPage(), "address of the web page, if not this computer")
	}
	call, isCall := ownerCalls[command]
	var prepare func(args []string) (request, error)
	if isCall {
		prepare = call(flags)
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if !isCall && flags.NArg() > 0 {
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
	if isCall {
		req, err := prepare(flags.Args())
		if err != nil {
			return err
		}
		if command == "health" {
			out = io.Discard
		}
		return ask(cfg.Socket, req, out)
	}
	switch command {
	case "sign-in":
		if *phone || *app {
			given := named(flags, *page)
			if *app {
				return signInApp(cfg, given, out)
			}
			return signInPhone(cfg, given, out)
		}
		return signIn(cfg, *page, out)
	case "root-setup":
		if *phone {
			*page = named(flags, *page)
		}
		return rootSetup(cfg, *page, *phone, out)
	case "serve":
		return serve(cfg)
	case "check-config":
		text := fmt.Sprintf("%s is valid: station %s, mode %s, %d duties\n", *path, cfg.StationID, cfg.Mode, len(cfg.Duties))
		if len(cfg.FromEnvironment) > 0 {
			text += "These variables take the place of settings in it: " + strings.Join(cfg.FromEnvironment, ", ") + "\n"
		}
		_, err := io.WriteString(out, text)
		return err
	default:
		return fmt.Errorf("unknown command %q; try: aetherrf help", command)
	}
}

// named is the address that somebody gave, and not the default, which is only for this computer.
func named(flags *flag.FlagSet, page string) (given string) {
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "url" {
			given = page
		}
	})
	return given
}

func defaultConfig() string {
	if p := os.Getenv("AETHERRF_CONFIG"); p != "" {
		return p
	}
	return "/etc/aetherrf/aetherrf.yaml"
}

func screen(level slog.Level) *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

func serve(cfg config.Config) error {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return err
	}
	// Without it a crash is only on the screen. That is no reason not to start.
	_ = logs.CatchCrash(filepath.Dir(journal.Path(cfg.DataDir, cfg.Mode)))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	first, host := receiversFor(cfg.Mode)
	opts := station.Options{Config: cfg, Version: version, Logger: screen(level), Receiver: first, Host: host}
	if cfg.SpeechSocket != "" {
		opts.Speech = models.NewSpeech(cfg.SpeechSocket)
	}
	return daemon.Run(ctx, opts)
}

// receiversFor returns the first radio for a mode, and the computer that has the others.
// There is no fallback between the modes.
func receiversFor(m evidence.Mode) (receiver.Receiver, receiver.Host) {
	if m == evidence.ModeSimulation {
		return simulated.New(time.Now), simulated.Host{Now: time.Now}
	}
	host := hackrf.NewHost(hackrf.Options{})
	return host.Open(radios.HackRF, ""), host
}
