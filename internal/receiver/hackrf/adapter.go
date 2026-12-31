// Package hackrf observes with a HackRF One by running hackrf_sweep, and listens, watches or reads
// messages by running aetherrf-rx. With an RTL-SDR, here or on another computer,
// aetherrf-rtl does all of it but television. The package never transmits: apart from these, the only programs it can start are hackrf_info and
// rtl_433, which gets samples, and ffmpeg, which gets a television program. None of them can
// transmit, and their arguments are built here from checked numbers.
package hackrf

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/netip"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// Options says where things are. The zero value is right outside of tests.
type Options struct {
	ToolDir string // Where the HackRF programs are. Empty means PATH.
	Root    string // Where /proc and /sys are. Empty means /.
	// Lookup finds the addresses of a name. Nil means the system's way.
	Lookup func(ctx context.Context, host string) ([]netip.Addr, error)
}

// Adapter is a receiver.Receiver. The station calls Observe again while it runs only for broadcasts
// that can be received together, see reception.
type Adapter struct {
	opts Options
	kind radios.Kind
	// board is the serial of the board that passed the pre-flight checks, until something
	// goes wrong.
	board   string
	classes []profile.Class
	// at is where a radio on another computer is, as a number that was checked.
	at netip.AddrPort
	// protected says that the program gets a link instead of the address.
	protected bool
	gate      gate // Shared with the adapters of the other boards.

	mu sync.Mutex
	on *reception // The broadcasts that are received now, or nil.
}

// New returns an adapter. It does not touch the hardware.
func New(o Options) *Adapter {
	o.Root = cmp.Or(o.Root, "/")
	a := &Adapter{opts: o, kind: radios.HackRF, gate: make(gate, 1), classes: []profile.Class{profile.SpectrumSweep}}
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
		if name == tunerTool {
			return "", unavailable(evidence.ReasonToolMissing, name+" is not installed. It is part of AetherRF's container image, and docs/RECEIVERS.md says how to build it.")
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
	case req.Profile.Audio != nil, req.Profile.TV != nil:
		return a.receive(ctx, req)
	case req.Profile.SSTV != nil, req.Profile.Reading() != nil:
		name = listenTool
	case req.Profile.Sweep == nil:
		return evidence.Evidence{}, fmt.Errorf("profile %s has nothing that this receiver can do", req.Profile.ID)
	}
	what, err := a.ready(ctx, name, req)
	if err != nil {
		return evidence.Evidence{}, err
	}
	defer what.done()
	var e evidence.Evidence
	switch {
	case req.Profile.SSTV != nil:
		e, err = a.lookForPictures(ctx, what, a.board, req)
	case req.Profile.Reading() != nil:
		e, err = a.read(ctx, what, a.board, req)
	case req.Live:
		e, err = a.sweepOn(ctx, what, a.board, req)
	case a.kind.Tuner():
		e, err = a.tunerSweep(ctx, what, a.board, *req.Profile.Sweep, req.Progress)
	default:
		e, err = a.sweep(ctx, what, a.board, *req.Profile.Sweep, req.Progress)
	}
	if err == nil {
		return e, nil
	}
	return evidence.Evidence{}, a.failed(ctx, req, err)
}

// ready returns the program that does the work, once the radio passed its checks. The caller must call done.
func (a *Adapter) ready(ctx context.Context, name string, req receiver.Request) (program, error) {
	if a.kind.Tuner() {
		name = tunerTool
	}
	path, err := a.tool(name)
	if err != nil {
		return program{}, err
	}
	if a.board == "" || req.Serial != "" && req.Serial != a.board {
		a.board = ""
		if a.board, err = a.check(ctx, req); err != nil {
			return program{}, err
		}
	}
	if a.protected = a.kind.Remote() && req.Key.Given(); a.protected {
		return linked(ctx, path, a.at.String(), req.Key)
	}
	return program{path: path}, nil
}

// failed says why there is no evidence. The radio is checked again before its next use.
func (a *Adapter) failed(ctx context.Context, req receiver.Request, err error) error {
	a.board = ""
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if f := (*evidence.Fault)(nil); errors.As(err, &f) {
		return f // It is known already, and the board has nothing to do with it.
	}
	return a.diagnose(ctx, req, err)
}

// check returns the serial of the radio to use, or a fault that says what to do.
func (a *Adapter) check(ctx context.Context, req receiver.Request) (string, error) {
	if a.kind.Remote() {
		return req.Serial, a.locate(ctx, req.Serial)
	}
	if a.kind.Tuner() {
		return a.find(req.Serial)
	}
	return a.preflight(ctx, req.Serial, req.Others)
}

// diagnose asks the board itself why a program failed.
func (a *Adapter) diagnose(ctx context.Context, req receiver.Request, failure error) error {
	var began *startedError
	if a.kind.Remote() {
		return diagnoseRemote(failure)
	}
	if a.kind.Tuner() {
		return a.diagnoseTuner(req.Serial, failure, errors.As(failure, &began))
	}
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
// on until it is told to stop. If rests is true, the amplifier and the bias-tee are off already.
func sweepArgs(serial string, s profile.Sweep, rests bool) []string {
	args := gainArgs(serial, s.Gains)
	if rests {
		args = []string{"-d", serial, "-l", strconv.Itoa(s.Gains.LNAGainDB), "-g", strconv.Itoa(s.Gains.VGAGainDB)}
	}
	return append(args,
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

func (a *Adapter) sweep(ctx context.Context, what program, serial string, s profile.Sweep, progress func(int)) (evidence.Evidence, error) {
	want := s.Sweeps + warmup(s.Gains)
	rests, err := a.rest(ctx, serial, s.Gains)
	if err != nil {
		return evidence.Evidence{}, err
	}
	return a.counted(ctx, what, serial, s, s.Sweeps, warmup(s.Gains), progress, append(sweepArgs(serial, s, rests), "-N", strconv.Itoa(want)))
}

// rows reads what the program of this kind of radio prints.
func (a *Adapter) rows(s profile.Sweep, skip int, progress func(int)) *rows {
	r := newRows(s, skip, progress)
	if a.kind.Tuner() {
		r.shape = tunerRows
	}
	return r
}

// counted sweeps a number of times, after some that are left out.
func (a *Adapter) counted(ctx context.Context, what program, serial string, s profile.Sweep, sweeps, skip int, progress func(int), args []string) (evidence.Evidence, error) {
	want := sweeps + skip
	data := a.rows(s, skip, progress)
	read, ended, err := a.gate.open(ctx, data.read)
	if err != nil {
		return evidence.Evidence{}, err
	}
	defer ended()
	out, err := run(ctx, what, read, args...)
	if err == nil {
		// The exit code alone proves nothing: it is 0 even if the board was unplugged.
		if done := out.sweeps(); done != want {
			err = fmt.Errorf("it finished %d of %d sweeps%s", max(done, 0), want, out.because())
		}
	}
	if err == nil && progress != nil {
		progress(sweeps)
	}
	return a.measured(data, serial, sweeps, out, err)
}

// measured is what a sweep found, unless err says that something went wrong.
func (a *Adapter) measured(r *rows, serial string, sweeps int, out output, err error) (evidence.Evidence, error) {
	gains := r.sweep.Gains
	if err == nil {
		gains, err = a.applied(gains, out)
	}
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
		Mode: evidence.ModeHackRF, HardwareSerial: serial, AppliedGains: gains, Sweeps: sweeps,
		// A row is stamped when it arrives, which is after it was measured.
		StartedAt: r.first.Add(-r.took), EndedAt: r.last,
		Summary: summary, Spectrum: spectrum,
	}, nil
}
