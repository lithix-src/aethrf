// Package daemon runs a station as a long-lived process with its owner socket.
package daemon

import (
	"context"
	"errors"

	"github.com/lithix-src/aetherrf/internal/station"
)

// Run opens the station, serves the owner socket, and blocks until ctx ends.
func Run(ctx context.Context, opts station.Options) error { return errors.New("not implemented") }
