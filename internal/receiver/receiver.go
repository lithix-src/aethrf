// Package receiver is the only path to radio hardware, and the only package allowed to
// start a process. It is receive-only: a request has nowhere to put a transmission, a
// command or a file path.
package receiver

import (
	"context"

	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// Request asks for one bounded observation with a station-owned profile.
type Request struct {
	JobID   string
	Profile profile.Profile
	// Serial is the only device that may be used. Empty means none is expected yet.
	Serial string
	// Key opens a radio on another computer that is shared with one. Without it the link is not protected.
	Key radios.Key
	// Others are the serials of the station's other radios, which this one must not touch.
	Others []string
	// CenterHz is where to tune for a public broadcast. The station gives the same one to all that
	// it wants received at once, and calls Observe for each of them, also while others run. Zero
	// means that the receiver chooses, for one broadcast alone.
	CenterHz int64
	// Progress, if set, is told how many sweeps are done. It must return at once.
	Progress func(done int)
	// Live means that the observation has no length of its own. It runs until Finish is
	// closed, and then returns what it measured until then.
	Live   bool
	Finish <-chan struct{}
	// Stream, if set, gets what is measured as it comes.
	Stream Stream
	// Decoded, if set, is told about once a second what was read lately. It must return at once.
	Decoded func(evidence.Decoded)
	// Registered are the remotes that a reading shall recognize as the owner's.
	Registered []devices.Registered
	// Pressed, if set, is told about every remote, with its code. It is set only while an owner
	// searches for their own remote. It must return at once.
	Pressed func(devices.Press)
}

// Stream takes live measurements. Its methods return at once and keep nothing they are
// given.
type Stream interface {
	Spectrum(s evidence.Spectrum)
	// Audio takes 16-bit mono sound at AudioRateHz.
	Audio(pcm []int16)
	// Reception is reported about once a second while listening.
	Reception(r evidence.Reception)
	// Said is reported with it on FM radio: what the station says about itself, if anything.
	Said(s evidence.Said)
	// Alerts is told on weather radio when a message comes, or something about it is new. It is
	// also told about once a second without any, which says that someone listens for them.
	Alerts(news []evidence.HeardAlert)
	// Television is reported about once a second while a television channel is received.
	Television(t evidence.Television)
	// Video takes a piece of an MP4 file. The first one says what is in the video, and each of
	// the others is about a second of it.
	Video(piece []byte, first bool)
	// Picture is told whenever new lines of a picture came, with the first of them, and once more
	// with all of it when it is done.
	Picture(p evidence.Picture, from int)
}

// AudioRateHz is the sample rate of all sound.
const AudioRateHz = evidence.AudioRateHz

// Receiver makes observations.
//
// Observe must return soon after ctx ends. It returns evidence or an error, never
// both. Errors should be *evidence.Fault. Anything else counts as an adapter error,
// not as a hardware fault.
type Receiver interface {
	Mode() evidence.Mode
	// Classes lists the profile classes this receiver can observe.
	Classes() []profile.Class
	Observe(ctx context.Context, req Request) (evidence.Evidence, error)
}

// Restarter is a receiver whose radio can be restarted without unplugging it. The caller makes sure
// that nothing else uses the radio.
type Restarter interface {
	// Restart returns once the radio can be used again, or a *evidence.Fault when ctx ends before that.
	Restart(ctx context.Context, serial string, others []string) error
}

// Unavailable is the receiver of a station that has no adapter for its hardware. It
// reports that fact on every attempt and never invents data.
type Unavailable struct {
	StationMode evidence.Mode
}

// Mode returns the station's mode.
func (u Unavailable) Mode() evidence.Mode { return u.StationMode }

// Classes returns nothing: no adapter is installed.
func (u Unavailable) Classes() []profile.Class { return nil }

// Observe always reports that no adapter is installed.
func (u Unavailable) Observe(context.Context, Request) (evidence.Evidence, error) {
	return evidence.Evidence{}, &evidence.Fault{
		Kind:   evidence.ReceiverUnavailable,
		Reason: evidence.ReasonAdapterUnavailable,
		Detail: "this build has no receiver adapter for mode " + string(u.StationMode),
	}
}
