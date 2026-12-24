// Package hackrf observes with a HackRF One by running hackrf_sweep. It never transmits:
// the only programs it can start are hackrf_info and hackrf_sweep, and their arguments are
// built here from checked numbers.
package hackrf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Options says where things are. The zero value is right outside of tests.
type Options struct {
	ToolDir string // Where the HackRF programs are. Empty means PATH.
	Root    string // Where /proc and /sys are. Empty means /.
}

// Adapter is a receiver.Receiver. The station calls Observe from one goroutine at a time.
type Adapter struct {
	opts Options
	// board is the serial of the board that passed the pre-flight checks, until something
	// goes wrong.
	board string
}

// New returns an adapter. It does not touch the hardware.
func New(o Options) *Adapter {
	o.Root = cmp.Or(o.Root, "/")
	return &Adapter{opts: o}
}

// Mode implements receiver.Receiver.
func (a *Adapter) Mode() evidence.Mode { return evidence.ModeHackRF }

// Classes implements receiver.Receiver.
func (a *Adapter) Classes() []profile.Class { return []profile.Class{profile.SpectrumSweep} }

// tool returns the path of a program.
func (a *Adapter) tool(name string) (string, error) {
	path := name
	if a.opts.ToolDir != "" {
		path = filepath.Join(a.opts.ToolDir, name)
	}
	path, err := exec.LookPath(path)
	if err != nil {
		return "", &evidence.Fault{
			Kind: evidence.ReceiverUnavailable, Reason: evidence.ReasonToolMissing,
			Detail: name + " is not installed. It is part of the package hackrf.",
		}
	}
	return path, nil
}

// Observe implements receiver.Receiver.
func (a *Adapter) Observe(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	if req.Profile.Sweep == nil {
		return evidence.Evidence{}, fmt.Errorf("profile %s has no sweep", req.Profile.ID)
	}
	path, err := a.tool("hackrf_sweep")
	if err != nil {
		return evidence.Evidence{}, err
	}
	if a.board == "" || req.Serial != "" && req.Serial != a.board {
		a.board = ""
		if a.board, err = a.preflight(ctx, req.Serial); err != nil {
			return evidence.Evidence{}, err
		}
	}
	e, err := a.sweep(ctx, path, a.board, *req.Profile.Sweep, req.Progress)
	if err == nil {
		return e, nil
	}
	a.board = ""
	if ctx.Err() != nil {
		return evidence.Evidence{}, ctx.Err()
	}
	return evidence.Evidence{}, a.diagnose(ctx, req.Serial, err)
}

// diagnose asks the board itself why a sweep failed.
func (a *Adapter) diagnose(ctx context.Context, expected string, failure error) error {
	var began *startedError
	_, err := a.preflight(ctx, expected)
	var f *evidence.Fault
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.As(err, &f):
		if f.Reason == evidence.ReasonDeviceNotFound && errors.As(failure, &began) {
			f.Reason, f.Detail = evidence.ReasonUSBDisconnected, "The HackRF disappeared during a sweep. "+f.Detail
		}
		return f
	case err != nil:
		return err
	}
	return &evidence.Fault{
		Kind: evidence.HardwareFault, Reason: evidence.ReasonToolFailure,
		Detail: "The HackRF answers, but the sweep failed: " + failure.Error(),
	}
}

// startedError is a sweep that failed after the board had begun to send data.
type startedError struct{ error }

func flag(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

func (a *Adapter) sweep(ctx context.Context, path, serial string, s profile.Sweep, progress func(int)) (evidence.Evidence, error) {
	// The tool turns the amplifier and the bias-tee on after sweeping began, so the first
	// sweep is partly measured without them.
	warmup := 0
	if s.Gains.AmpEnabled || s.Gains.BiasTeeEnabled {
		warmup = 1
	}
	want := s.Sweeps + warmup
	data := newRows(s, warmup, progress)
	out, err := run(ctx, path, data.read,
		"-d", serial, "-a", flag(s.Gains.AmpEnabled), "-p", flag(s.Gains.BiasTeeEnabled),
		"-l", strconv.Itoa(s.Gains.LNAGainDB), "-g", strconv.Itoa(s.Gains.VGAGainDB),
		"-f", fmt.Sprintf("%d:%d", s.StartHz/1_000_000, s.StopHz/1_000_000),
		"-w", strconv.FormatInt(s.BinWidthHz, 10), "-N", strconv.Itoa(want))
	if err == nil {
		// The exit code alone proves nothing: it is 0 even if the board was unplugged.
		if done := out.sweeps(); done != want {
			err = fmt.Errorf("it finished %d of %d sweeps%s", max(done, 0), want, out.because())
		}
	}
	if err != nil {
		if !data.first.IsZero() {
			err = &startedError{err}
		}
		return evidence.Evidence{}, err
	}
	if progress != nil {
		progress(s.Sweeps)
	}
	summary, spectrum := data.pack()
	if spectrum == nil {
		return evidence.Evidence{}, errors.New("it printed no measurement")
	}
	return evidence.Evidence{
		Mode: evidence.ModeHackRF, HardwareSerial: serial, AppliedGains: s.Gains,
		// The tool stamps a transfer when it arrives, which is after it was measured.
		StartedAt: data.first.Add(-transferTime), EndedAt: data.last,
		Summary: summary, Spectrum: spectrum,
	}, nil
}

// transferTime is how long one USB transfer of 16 blocks of 8192 samples takes to measure.
const transferTime = 16 * 8192 * time.Second / 20_000_000
