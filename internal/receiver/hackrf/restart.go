package hackrf

import (
	"context"
	"io"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

const (
	// leaves is how long a board may take to vanish after it was told to restart.
	leaves = 3 * time.Second
	// looks is the pause between two looks at the list of USB devices, or two checks.
	looks = 200 * time.Millisecond
)

// Restart implements receiver.Restarter. On Windows, the board also has to be attached to WSL again,
// which usbipd does by itself if it was told to.
func (a *Adapter) Restart(ctx context.Context, serial string, others []string) error {
	path, err := a.tool(listenTool)
	if err != nil {
		return err
	}
	a.board = ""
	listed := a.lists(serial)
	// A board that has left by now restarts, even if it was gone before it could confirm that.
	if err := a.reset(ctx, path, serial); err != nil && (!listed || a.lists(serial)) {
		if _, fault := a.preflight(ctx, serial, others); fault != nil {
			return fault
		}
		return hardware(evidence.ReasonToolFailure, "The HackRF answers, but could not be restarted: "+err.Error())
	}
	if listed {
		// Only looking at the list, because opening the board could get in the way of its return.
		vanished, cancel := context.WithTimeout(ctx, leaves)
		defer cancel()
		a.wait(vanished, func() bool { return !a.lists(serial) })
		a.wait(ctx, func() bool { return a.lists(serial) })
	}
	fault := error(a.notFound())
	a.wait(ctx, func() bool {
		found, err := a.preflight(ctx, serial, others)
		if ctx.Err() == nil {
			a.board, fault = found, err
		}
		return err == nil
	})
	return fault
}

func (a *Adapter) reset(ctx context.Context, path, serial string) error {
	leave, err := a.gate.enter(ctx)
	if err != nil {
		return err
	}
	defer leave()
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	_, err = run(ctx, program{path: path}, func(r io.Reader) error {
		_, err := io.Copy(io.Discard, r)
		return err
	}, "-d", serial, "-r")
	return err
}

// lists says whether the system has this board, whoever may open it.
func (a *Adapter) lists(serial string) bool {
	found, err := receiver.OnUSB(a.opts.Root)
	return err == nil && slices.ContainsFunc(found, func(f radios.Found) bool { return f.Kind == radios.HackRF && f.Serial == serial })
}

// wait returns once what it waits for is so, or ctx ends.
func (a *Adapter) wait(ctx context.Context, so func() bool) {
	for ctx.Err() == nil && !so() {
		select {
		case <-ctx.Done():
		case <-time.After(looks):
		}
	}
}
