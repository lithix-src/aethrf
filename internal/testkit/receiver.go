package testkit

import (
	"cmp"
	"context"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Serial is the hardware serial the scripted receiver reports.
const Serial = "0000000000000000fake0000testonly"

// Call records one use of the receiver.
type Call struct {
	ProfileID string
	JobID     string
	Sweep     profile.Sweep
	Audio     profile.Audio
	Live      bool
	Expected  string // The serial that the station asked for.
	Key       string // For a radio on another computer. Empty if there is none.
	At        time.Time
	CenterHz  int64 // Where the station wants a broadcast received. Zero is up to the receiver.
}

// Receiver is a scripted receiver. It stands in for hardware in tests, so it can claim
// either mode. It is not the product's simulation mode, internal/receiver/simulated.
type Receiver struct {
	AsMode evidence.Mode
	Now    func() time.Time
	// Took is how long a successful observation lasts.
	Took time.Duration
	// Deaf means that it cannot listen to broadcasts.
	Deaf bool
	// Shows means that it can receive television. Channels with an odd number are on the air.
	Shows bool
	// Behind means that its computer is too slow for television, so no picture comes.
	Behind bool
	// Space means that it can receive the pictures of the space station, which sends on 437.55 MHz.
	Space bool
	// Says, if set, is what an FM station says about itself in each second. False is nothing new.
	Says func(second int) (evidence.Said, bool)
	// Warns, if set, is what weather radio sends in each second. False is on any other station.
	Warns func(second int) ([]evidence.HeardAlert, bool)
	// Reads means that it can read the messages of aircraft, ships, sensors and remotes.
	Reads bool
	// Tuner means that it is an RTL-SDR, with one gain.
	Tuner bool
	// Remote means that it is one on another computer, which never supplies an antenna amplifier.
	Remote bool
	// Restarts is how long it is away after a restart.
	Restarts time.Duration
	// Line, if set, is a frequency at which a reading of messages shows one more signal.
	Line int64

	mu     sync.Mutex
	board  string
	script func(ctx context.Context, req receiver.Request) (evidence.Evidence, error)
	lines  func(second int) []string // See Hears.
	calls  []Call
	moved  []time.Time // When it was tuned anew for one more television channel. That takes a second.
	again  []string    // The serial of each restart.
	active int
	peak   int
}

// Mode implements receiver.Receiver.
func (r *Receiver) Mode() evidence.Mode { return r.AsMode }

// Classes implements receiver.Receiver.
func (r *Receiver) Classes() []profile.Class {
	out := []profile.Class{profile.SpectrumSweep}
	if !r.Deaf {
		out = append(out, profile.BroadcastAudio)
	}
	if r.Shows && !r.Tuner {
		out = append(out, profile.BroadcastTV)
	}
	if r.Space {
		out = append(out, profile.ISSPictures)
	}
	if r.Reads {
		out = append(out, profile.AviationADSB, profile.MaritimeAIS, profile.ISMSensors)
	}
	return out
}

// applied is what a radio of its kind makes of the gains of a recipe.
func (r *Receiver) applied(g profile.Gains) profile.Gains {
	if r.Tuner {
		return profile.Gains{Tuner: true, TunerTenthsDB: 364, BiasTeeEnabled: g.BiasTeeEnabled && !r.Remote}
	}
	return g
}

// Script replaces the behavior of later calls. Nil restores the healthy default.
func (r *Receiver) Script(f func(ctx context.Context, req receiver.Request) (evidence.Evidence, error)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.script = f
}

// Connect replaces the connected HackRF by one with this serial.
func (r *Receiver) Connect(serial string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.board = serial
}

func (r *Receiver) connected() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cmp.Or(r.board, Serial)
}

// Fail makes later calls return a fault.
func (r *Receiver) Fail(kind evidence.FaultKind, reason string) {
	r.Script(func(context.Context, receiver.Request) (evidence.Evidence, error) {
		return evidence.Evidence{}, &evidence.Fault{Kind: kind, Reason: reason, Detail: "scripted"}
	})
}

// Restart implements receiver.Restarter.
func (r *Receiver) Restart(ctx context.Context, serial string, _ []string) error {
	r.mu.Lock()
	r.again = append(r.again, serial)
	r.mu.Unlock()
	select {
	case <-time.After(r.Restarts):
		return nil
	case <-ctx.Done():
		return &evidence.Fault{Kind: evidence.HardwareFault, Reason: evidence.ReasonDeviceNotFound, Detail: "scripted"}
	}
}

// Restarted returns the serial of each restart.
func (r *Receiver) Restarted() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.again...)
}

// Calls returns every call so far.
func (r *Receiver) Calls() []Call {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Call(nil), r.calls...)
}

// Peak returns the largest number of calls that were ever in flight together.
func (r *Receiver) Peak() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.peak
}

// Observe implements receiver.Receiver.
func (r *Receiver) Observe(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	call := Call{ProfileID: req.Profile.ID, JobID: req.JobID, Live: req.Live, Expected: req.Serial, At: r.Now(), CenterHz: req.CenterHz}
	if req.Key.Given() {
		call.Key = req.Key.Reveal()
	}
	if req.Profile.Sweep != nil {
		call.Sweep = *req.Profile.Sweep
	}
	if req.Profile.Audio != nil {
		call.Audio = *req.Profile.Audio
	}
	r.mu.Lock()
	if n := len(r.calls); r.active > 0 && req.Profile.TV != nil && r.calls[n-1].CenterHz != call.CenterHz {
		r.moved = append(r.moved, call.At)
	}
	r.calls = append(r.calls, call)
	r.active++
	r.peak = max(r.peak, r.active)
	script := r.script
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		r.active--
		r.mu.Unlock()
	}()
	if script != nil {
		return script(ctx, req)
	}
	return r.Healthy(ctx, req)
}

// Healthy produces a plausible observation. A scan lasts Took.
func (r *Receiver) Healthy(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	if req.Profile.Reading() != nil {
		return r.read(ctx, req)
	}
	if req.Live || req.Profile.Audio != nil || req.Profile.TV != nil || req.Profile.SSTV != nil {
		return r.stream(ctx, req)
	}
	start := r.Now()
	select {
	case <-ctx.Done():
		return evidence.Evidence{}, ctx.Err()
	case <-time.After(r.Took):
	}
	sw := req.Profile.Sweep
	bins := int((sw.StopHz - sw.StartHz) / sw.BinWidthHz)
	data := make([]byte, bins)
	for i := range data {
		data[i] = byte(20 + i%7)
	}
	data[bins/2] = 120
	return evidence.Evidence{
		Mode:           r.AsMode,
		HardwareSerial: r.connected(),
		StartedAt:      start,
		EndedAt:        r.Now(),
		AppliedGains:   r.applied(sw.Gains),
		Summary: &evidence.Summary{
			PeakDB:   -110 + 0.5*120,
			PeakHz:   sw.StartHz + int64(bins/2)*sw.BinWidthHz,
			MedianDB: -110 + 0.5*23,
		},
		Spectrum: &evidence.Spectrum{
			StartHz: sw.StartHz, BinWidthHz: float64(sw.BinWidthHz),
			OffsetDB: -110, ScaleDB: 0.5, Data: data,
		},
	}, nil
}

// Unplug lets later calls work until this much time has passed from now, and then disappears for all
// of them at once.
func (r *Receiver) Unplug(after time.Duration) {
	at := time.Now().Add(after)
	r.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		ctx, cancel := context.WithDeadline(ctx, at)
		defer cancel()
		if e, err := r.Healthy(ctx, req); err == nil {
			return e, nil
		}
		return evidence.Evidence{}, &evidence.Fault{Kind: evidence.HardwareFault, Reason: evidence.ReasonUSBDisconnected, Detail: "scripted"}
	})
}

// FailAlone makes later calls return a fault that is not the radio's.
func (r *Receiver) FailAlone(kind evidence.FaultKind, reason string) {
	r.Script(func(context.Context, receiver.Request) (evidence.Evidence, error) {
		return evidence.Evidence{}, &evidence.Fault{Kind: kind, Reason: reason, Detail: "scripted", Alone: true}
	})
}
