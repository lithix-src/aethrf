// Package receiver is the only path to radio hardware, and the only package allowed to
// start a process. It is receive-only: a request has nowhere to put a transmission, a
// command or a file path.
package receiver

import (
	"context"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Request asks for one bounded observation with a station-owned profile.
type Request struct {
	JobID   string
	Profile profile.Profile
}

// Receiver makes observations.
//
// Observe must return soon after ctx ends. It returns evidence or an error, never
// both. Errors should be *evidence.Fault. Anything else counts as an adapter error,
// not as a hardware fault.
type Receiver interface {
	Mode() evidence.Mode
	Observe(ctx context.Context, req Request) (evidence.Evidence, error)
}

// Unavailable is the receiver of a station that has no adapter for its hardware. It
// reports that fact on every attempt and never invents data.
type Unavailable struct {
	StationMode evidence.Mode
}

// Mode returns the station's mode.
func (u Unavailable) Mode() evidence.Mode { return u.StationMode }

// Observe always reports that no adapter is installed.
func (u Unavailable) Observe(context.Context, Request) (evidence.Evidence, error) {
	return evidence.Evidence{}, &evidence.Fault{
		Kind:   evidence.ReceiverUnavailable,
		Reason: evidence.ReasonAdapterUnavailable,
		Detail: "this build has no receiver adapter for mode " + string(u.StationMode),
	}
}
