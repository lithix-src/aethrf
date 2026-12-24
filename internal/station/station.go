// Package station runs the observation station: it schedules standing duties, records
// what happened, and accounts for the time when nothing did.
package station

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Options configures a Station.
type Options struct {
	Config   config.Config
	Receiver receiver.Receiver
	Version  string
	Logger   *slog.Logger
	// Now is the wall clock. It defaults to time.Now.
	Now func() time.Time
}

// Station owns the receiver and the journal.
type Station struct{}

// Open locks the data directory, opens the journal, and records how the previous
// session ended. The receiver is not touched until Run.
func Open(ctx context.Context, opts Options) (*Station, error) {
	return nil, errors.New("not implemented")
}

// Handler serves the read API.
func (s *Station) Handler() http.Handler { return nil }

// Run performs standing duties until ctx ends, then closes the session cleanly.
func (s *Station) Run(ctx context.Context) error { return errors.New("not implemented") }

// Close releases the journal and the data directory. Call it after Run returns.
func (s *Station) Close() error { return nil }
