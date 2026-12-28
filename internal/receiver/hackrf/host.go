package hackrf

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Host is a computer with any number of HackRFs and RTL-SDRs.
type Host struct {
	opts Options
	gate gate // For the HackRFs.
	// sticks is for the RTL-SDRs, which are found in the same way by another program.
	sticks gate
}

// NewHost returns the computer that the station runs on. It touches no hardware.
func NewHost(o Options) *Host { return &Host{opts: o, gate: make(gate, 1), sticks: make(gate, 1)} }

// Connected implements receiver.Host.
func (h *Host) Connected() ([]radios.Found, error) { return receiver.OnUSB(h.opts.Root) }

// Open implements receiver.Host.
func (h *Host) Open(kind radios.Kind, _ string) receiver.Receiver {
	if kind == radios.RTLSDR {
		a := NewRTLSDR(h.opts)
		a.gate = h.sticks
		return a
	}
	if kind.Remote() {
		a := NewRTLSDR(h.opts) // It has a gate of its own: no other radio is opened to find it.
		a.kind = kind
		return a
	}
	if kind != radios.HackRF {
		return receiver.Unavailable{StationMode: evidence.ModeHackRF}
	}
	a := New(h.opts)
	a.gate = h.gate
	return a
}

// opening is how long a program may keep the others waiting while it opens its board.
const opening = 3 * time.Second

// gate lets one program at a time open boards. To find a board by its serial, each of them
// opens every free one for a moment, and would get in the way of another that is starting.
type gate chan struct{}

// enter waits for its turn. The caller must call leave, which can be called twice.
func (g gate) enter(ctx context.Context) (leave func(), err error) {
	select {
	case g <- struct{}{}:
		return sync.OnceFunc(func() { <-g }), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// open is for a program that keeps its board. Others may go on at its first data, and at the
// latest after a few seconds. The caller must call ended.
func (g gate) open(ctx context.Context, read func(io.Reader) error) (_ func(io.Reader) error, ended func(), err error) {
	leave, err := g.enter(ctx)
	if err != nil {
		return nil, nil, err
	}
	late := time.AfterFunc(opening, leave)
	watched := func(from io.Reader) error {
		return read(readerFunc(func(p []byte) (int, error) {
			n, err := from.Read(p)
			if n > 0 {
				leave()
			}
			return n, err
		}))
	}
	return watched, func() { late.Stop(); leave() }, nil
}
