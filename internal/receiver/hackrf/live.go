package hackrf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/adsb"
	"github.com/lithix-src/aetherrf/internal/ais"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// listenTool passes samples of a public broadcast, or of messages that a decoder reads, on. Its source is
// in tools/aetherrf-rx.
const listenTool = "aetherrf-rx"

// stalledAfter is how long a program without an end may print nothing. A scan needs no such
// limit, because it has a deadline.
const stalledAfter = 5 * time.Second

// stuckAfter is how long the work on one piece of what it printed may take. A slow computer is no
// fault of the radio, so this is much longer, and says something else.
const stuckAfter = time.Minute

var (
	errStalled = errors.New("it measured nothing for 5 seconds")
	errStuck   = unavailable(evidence.ReasonAdapterError, "The station did not get on with what it received for a minute. This computer may be too slow or too busy. The radio is not the cause.")
)

// endless runs a program that goes on until it is told to stop. That happens when finish is
// closed, but not before there is something to keep. If the program ends without being told,
// something is wrong, whatever its exit code says.
func endless(ctx context.Context, finish, enough <-chan struct{}, stderr *tail, path string, read func(io.Reader) error, args ...string) (output, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stop := make(chan struct{})
	go func() {
		for _, c := range []<-chan struct{}{finish, enough} {
			select {
			case <-c:
			case <-ctx.Done():
				return
			}
		}
		close(stop)
	}()
	idle := time.AfterFunc(stalledAfter, func() { cancel(errStalled) })
	defer idle.Stop()
	stuck := time.AfterFunc(stuckAfter, func() { cancel(errStuck) })
	defer stuck.Stop()
	out, err := runUntil(ctx, stop, stderr, path, func(from io.Reader) error {
		return read(readerFunc(func(p []byte) (int, error) {
			stuck.Stop()
			idle.Reset(stalledAfter)
			n, err := from.Read(p)
			idle.Stop()
			stuck.Reset(stuckAfter)
			return n, err
		}))
	}, args...)
	switch cause := context.Cause(ctx); {
	case errors.Is(cause, errStalled), errors.Is(cause, errStuck):
		return out, cause
	}
	select {
	case <-stop:
		return out, err
	default:
	}
	if err == nil {
		err = fmt.Errorf("it stopped by itself%s", out.because())
	}
	return out, err
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// sweepOn sweeps until it is told to finish. The evidence is the mean over all of it.
func (a *Adapter) sweepOn(ctx context.Context, path, serial string, req receiver.Request) (evidence.Evidence, error) {
	s := *req.Profile.Sweep
	data, args := a.rows(s, warmup(s.Gains), nil), sweepArgs(serial, s)
	if a.kind == radios.RTLSDR {
		data, args = a.rows(s, 0, nil), tunerSweepArgs(serial, s)
	}
	if req.Stream != nil {
		data.frames = req.Stream.Spectrum
	}
	read, ended, err := a.gate.open(ctx, data.read)
	if err != nil {
		return evidence.Evidence{}, err
	}
	defer ended()
	out, err := endless(ctx, req.Finish, data.whole, &tail{}, path, read, args...)
	return a.measured(data, serial, data.done(), out, err)
}

// settle is how much of the start is thrown away, while the receiver settles.
const settle = 100 * time.Millisecond

// sink makes something of samples as they come. It keeps none of them.
type sink interface {
	io.Writer
	// Seconds is how much it has taken.
	Seconds() float64
	Flush()
	Spectrum() (*evidence.Summary, *evidence.Spectrum)
}

// decoder is a sink that reads messages.
type decoder interface {
	sink
	Decoded() evidence.Decoded
	// Recent leaves out who was not heard for a while.
	Recent(now time.Time) evidence.Decoded
}

// reader calls tell once a second with what a decoder read lately.
type reader struct {
	decoder
	tell func(evidence.Decoded)
	told float64
}

func (r *reader) Write(b []byte) (int, error) {
	n, err := r.decoder.Write(b)
	if at := r.Seconds(); r.tell != nil && at >= r.told+1 {
		r.told = at
		r.tell(r.Recent(time.Now()))
	}
	return n, err
}

// read turns samples into what aircraft, ships, sensors and remotes say.
func (a *Adapter) read(ctx context.Context, path, serial string, req receiver.Request) (evidence.Evidence, error) {
	use, centerHz := "adsb", adsb.CenterHz()
	switch p := req.Profile; {
	case p.AIS != nil:
		use, centerHz = "ais", ais.CenterHz()
	case p.ISM != nil:
		use, centerHz = "ism", demod.CenterHz(p.ISM.FrequencyHz)
	}
	req = a.shown(req, centerHz)
	var from decoder = adsb.New(time.Now, req.Stream.Spectrum)
	switch use {
	case "ais":
		from = ais.New(time.Now, req.Stream.Spectrum)
	case "ism":
		tool, err := a.tool(sensorTool)
		if err != nil {
			return evidence.Evidence{}, err
		}
		s, err := newSensors(ctx, tool, req)
		if err != nil {
			return evidence.Evidence{}, err
		}
		defer s.Flush()
		from = s
	}
	d := &reader{decoder: from, tell: req.Decoded}
	// The program opens these frequencies only for a caller that names the use.
	e, err := a.tuned(ctx, path, serial, req, centerHz, req.Profile.Reading().Seconds, d, "-u", use)
	if s, ok := from.(*sensors); ok && err == nil {
		err = s.end()
	}
	if err == nil {
		read := d.Decoded()
		e.Decoded = &read
	}
	return e, err
}

// tuned receives around one frequency for some seconds, or until it is told to finish.
func (a *Adapter) tuned(ctx context.Context, path, serial string, req receiver.Request, centerHz int64, seconds int, d sink, use ...string) (evidence.Evidence, error) {
	gains := req.Profile.Gains()
	hz, d := a.widened(centerHz, d)
	var began, ended time.Time
	heard, full := make(chan struct{}), make(chan struct{})
	finish := req.Finish
	if !req.Live {
		finish = full
	}
	done := sync.OnceFunc(func() { close(full) })
	read := func(from io.Reader) error {
		if _, err := io.CopyN(io.Discard, from, 2*a.rateHz()*int64(settle/time.Millisecond)/1000); err != nil {
			return nil //nolint:nilerr // It ended early, and its exit says why.
		}
		began = time.Now()
		enough := sync.OnceFunc(func() { close(heard) })
		buf := make([]byte, 256<<10)
		for {
			n, err := from.Read(buf)
			// What comes after the end of a timed observation is not part of it.
			if req.Live || d.Seconds() < float64(seconds) {
				if _, err := d.Write(buf[:n]); err != nil {
					return err
				}
				ended = time.Now()
			}
			if d.Seconds() >= 0.2 {
				enough() // There was a spectrum by then.
			}
			if !req.Live && d.Seconds() >= float64(seconds) {
				done()
			}
			if errors.Is(err, io.EOF) {
				d.Flush()
				return nil
			} else if err != nil {
				return err
			}
		}
	}
	read, closed, err := a.gate.open(ctx, read)
	if err != nil {
		return evidence.Evidence{}, err
	}
	defer closed()
	out, err := endless(ctx, finish, heard, &tail{}, path, read, append(a.samplesArgs(serial, gains, hz, demod.FilterHz), use...)...)
	if err == nil {
		gains, err = a.applied(gains, out)
	}
	if err != nil {
		if !began.IsZero() {
			err = &startedError{err}
		}
		return evidence.Evidence{}, err
	}
	summary, packed := a.seen(d, hz)
	return evidence.Evidence{
		Mode: evidence.ModeHackRF, HardwareSerial: serial, AppliedGains: gains, Dropouts: out.lost(),
		StartedAt: began, EndedAt: ended, Summary: summary, Spectrum: packed,
	}, nil
}

// samplesArgs asks the program of this kind of radio for the samples around a frequency.
func (a *Adapter) samplesArgs(serial string, g profile.Gains, hz int64, filterHz int) []string {
	if a.kind == radios.RTLSDR {
		return append(tunerArgs(serial, g), "-f", strconv.FormatInt(hz, 10))
	}
	return append(gainArgs(serial, g), "-f", strconv.FormatInt(hz, 10), "-s", strconv.Itoa(demod.RateHz), "-b", strconv.Itoa(filterHz))
}

// seen is the spectrum of everything that a sink got, without what this radio cannot receive.
func (a *Adapter) seen(d sink, centerHz int64) (*evidence.Summary, *evidence.Spectrum) {
	summary, packed := d.Spectrum()
	if a.kind != radios.RTLSDR || packed == nil {
		return summary, packed
	}
	part := spectrum.Cut(*packed, centerHz-keptHz, centerHz+keptHz)
	return spectrum.Summarize(part.StartHz, part.BinWidthHz, spectrum.Decode(part.OffsetDB, part.ScaleDB, part.Data)), &part
}
