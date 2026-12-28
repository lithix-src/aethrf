// Package hackrf observes with a HackRF One by running hackrf_sweep, and listens, watches or reads
// messages by running aetherrf-rx. It never transmits: apart from these, the only programs it
// can start are hackrf_info and rtl_433, which gets samples, and ffmpeg, which
// gets a television program. None of them can transmit, and their arguments are built here
// from checked numbers.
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
	board   string
	classes []profile.Class
	gate    gate // Shared with the adapters of the other boards.
}

// New returns an adapter. It does not touch the hardware.
func New(o Options) *Adapter {
	o.Root = cmp.Or(o.Root, "/")
	a := &Adapter{opts: o, gate: make(gate, 1), classes: []profile.Class{profile.SpectrumSweep}}
	// Without its program the station still scans, and says what it cannot do.
	if _, err := a.tool(listenTool); err == nil {
		a.classes = append(a.classes, profile.BroadcastAudio, profile.ISSPictures, profile.AviationADSB, profile.MaritimeAIS)
		if _, err := a.tool(sensorTool); err == nil {
			a.classes = append(a.classes, profile.ISMSensors)
		}
		if _, err := a.tool(videoTool); err == nil {
			a.classes = append(a.classes, profile.BroadcastTV)
		}
	}
	return a
}

// Mode implements receiver.Receiver.
func (a *Adapter) Mode() evidence.Mode { return evidence.ModeHackRF }

// Classes implements receiver.Receiver.
func (a *Adapter) Classes() []profile.Class { return a.classes }

// tool returns the path of a program.
func (a *Adapter) tool(name string) (string, error) {
	path := name
	if a.opts.ToolDir != "" {
		path = filepath.Join(a.opts.ToolDir, name)
	}
	path, err := exec.LookPath(path)
	if err != nil {
		if name == listenTool {
			return "", unavailable(evidence.ReasonToolMissing, name+" is not installed. It is part of AetherRF's container image, and tools/aetherrf-rx says how to build it.")
		}
		pack := "hackrf"
		switch name {
		case sensorTool:
			pack = "rtl-433"
		case videoTool:
			pack = "ffmpeg"
		}
		return "", unavailable(evidence.ReasonToolMissing, name+" is not installed. It is part of the package "+pack+".")
	}
	return path, nil
}

// Observe implements receiver.Receiver.
func (a *Adapter) Observe(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
	name := "hackrf_sweep"
	switch {
	case req.Profile.Audio != nil, req.Profile.TV != nil, req.Profile.SSTV != nil, req.Profile.Reading() != nil:
		name = listenTool
	case req.Profile.Sweep == nil:
		return evidence.Evidence{}, fmt.Errorf("profile %s has nothing that this receiver can do", req.Profile.ID)
	}
	path, err := a.tool(name)
	if err != nil {
		return evidence.Evidence{}, err
	}
	if a.board == "" || req.Serial != "" && req.Serial != a.board {
		a.board = ""
		if a.board, err = a.preflight(ctx, req.Serial, req.Others); err != nil {
			return evidence.Evidence{}, err
		}
	}
	var e evidence.Evidence
	switch {
	case req.Profile.Audio != nil:
		e, err = a.listen(ctx, path, a.board, req)
	case req.Profile.TV != nil:
		e, err = a.watch(ctx, path, a.board, req)
	case req.Profile.SSTV != nil:
		e, err = a.lookForPictures(ctx, path, a.board, req)
	case req.Profile.Reading() != nil:
		e, err = a.read(ctx, path, a.board, req)
	case req.Live:
		e, err = a.sweepOn(ctx, path, a.board, req)
	default:
		e, err = a.sweep(ctx, path, a.board, *req.Profile.Sweep, req.Progress)
	}
	if err == nil {
		return e, nil
	}
	a.board = ""
	if ctx.Err() != nil {
		return evidence.Evidence{}, ctx.Err()
	}
	if f := (*evidence.Fault)(nil); errors.As(err, &f) {
		return evidence.Evidence{}, f // It is known already, and the board has nothing to do with it.
	}
	return evidence.Evidence{}, a.diagnose(ctx, req, err)
}

// diagnose asks the board itself why a program failed.
func (a *Adapter) diagnose(ctx context.Context, req receiver.Request, failure error) error {
	var began *startedError
	_, err := a.preflight(ctx, req.Serial, req.Others)
	var f *evidence.Fault
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.As(err, &f):
		if f.Reason == evidence.ReasonDeviceNotFound && errors.As(failure, &began) {
			f.Reason, f.Detail = evidence.ReasonUSBDisconnected, "The HackRF disappeared while it was measuring. "+f.Detail
		}
		return f
	case err != nil:
		return err
	}
	return &evidence.Fault{
		Kind: evidence.HardwareFault, Reason: evidence.ReasonToolFailure,
		Detail: "The HackRF answers, but measuring failed: " + failure.Error(),
	}
}

// startedError is a failure after the board had begun to send data.
type startedError struct{ error }

func (e *startedError) Unwrap() error { return e.error }

func flag(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

// warmup is how many sweeps to leave out. The tool turns the amplifier and the bias-tee on
// after sweeping began, so the first sweep is partly measured without them.
func warmup(g profile.Gains) int {
	if g.AmpEnabled || g.BiasTeeEnabled {
		return 1
	}
	return 0
}

// sweepArgs returns the arguments without the number of sweeps. Without one, the tool goes
// on until it is told to stop.
func sweepArgs(serial string, s profile.Sweep) []string {
	return append(gainArgs(serial, s.Gains),
		"-f", fmt.Sprintf("%d:%d", s.StartHz/1_000_000, s.StopHz/1_000_000),
		"-w", strconv.FormatInt(s.BinWidthHz, 10))
}

// gainArgs says which board and which gains. The programs' own defaults are never used.
func gainArgs(serial string, g profile.Gains) []string {
	return []string{
		"-d", serial, "-a", flag(g.AmpEnabled), "-p", flag(g.BiasTeeEnabled),
		"-l", strconv.Itoa(g.LNAGainDB), "-g", strconv.Itoa(g.VGAGainDB),
	}
}

func (a *Adapter) sweep(ctx context.Context, path, serial string, s profile.Sweep, progress func(int)) (evidence.Evidence, error) {
	want := s.Sweeps + warmup(s.Gains)
	data := newRows(s, warmup(s.Gains), progress)
	read, ended, err := a.gate.open(ctx, data.read)
	if err != nil {
		return evidence.Evidence{}, err
	}
	defer ended()
	out, err := run(ctx, path, read, append(sweepArgs(serial, s), "-N", strconv.Itoa(want))...)
	if err == nil {
		// The exit code alone proves nothing: it is 0 even if the board was unplugged.
		if done := out.sweeps(); done != want {
			err = fmt.Errorf("it finished %d of %d sweeps%s", max(done, 0), want, out.because())
		}
	}
	if err == nil && progress != nil {
		progress(s.Sweeps)
	}
	return data.evidence(serial, s.Sweeps, err)
}

// evidence is what was measured, unless err says that something went wrong.
func (r *rows) evidence(serial string, sweeps int, err error) (evidence.Evidence, error) {
	if err != nil {
		if !r.first.IsZero() {
			err = &startedError{err}
		}
		return evidence.Evidence{}, err
	}
	summary, spectrum := r.pack()
	if spectrum == nil {
		return evidence.Evidence{}, errors.New("it printed no measurement")
	}
	return evidence.Evidence{
		Mode: evidence.ModeHackRF, HardwareSerial: serial, AppliedGains: r.sweep.Gains, Sweeps: sweeps,
		// The tool stamps a transfer when it arrives, which is after it was measured.
		StartedAt: r.first.Add(-transferTime), EndedAt: r.last,
		Summary: summary, Spectrum: spectrum,
	}, nil
}

// transferTime is how long one USB transfer of 16 blocks of 8192 samples takes to measure.
const transferTime = 16 * 8192 * time.Second / 20_000_000
