package hackrf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// listenTool passes samples of a public broadcast on. Its source is in tools/aetherrf-rx.
const listenTool = "aetherrf-rx"

// stalledAfter is how long a program without an end may print nothing. A scan needs no such
// limit, because it has a deadline.
const stalledAfter = 5 * time.Second

var errStalled = errors.New("it measured nothing for 5 seconds")

// endless runs a program that goes on until it is told to stop. That happens when finish is
// closed, but not before there is something to keep. If the program ends without being told,
// something is wrong, whatever its exit code says.
func endless(ctx context.Context, finish, enough <-chan struct{}, path string, read func(io.Reader) error, args ...string) (output, error) {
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
	out, err := runUntil(ctx, stop, path, func(from io.Reader) error {
		return read(readerFunc(func(p []byte) (int, error) {
			n, err := from.Read(p)
			idle.Reset(stalledAfter)
			return n, err
		}))
	}, args...)
	if errors.Is(context.Cause(ctx), errStalled) {
		return out, errStalled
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
	data := newRows(s, warmup(s.Gains), nil)
	if req.Stream != nil {
		data.frames = req.Stream.Spectrum
	}
	_, err := endless(ctx, req.Finish, data.whole, path, data.read, sweepArgs(serial, s)...)
	return data.evidence(serial, data.done(), err)
}

// settle is how much of the start is thrown away, while the receiver settles.
const settle = 100 * time.Millisecond

// listen turns the samples around one station into sound. Nothing but the sound and the
// spectrum leaves this function.
func (a *Adapter) listen(ctx context.Context, path, serial string, req receiver.Request) (evidence.Evidence, error) {
	s := *req.Profile.Audio
	d := demod.New(s.FrequencyHz, req.Stream)
	var began, ended time.Time
	heard, full := make(chan struct{}), make(chan struct{})
	finish := req.Finish
	if !req.Live {
		finish = full
	}
	done := sync.OnceFunc(func() { close(full) })
	read := func(from io.Reader) error {
		if _, err := io.CopyN(io.Discard, from, 2*demod.RateHz*int64(settle/time.Millisecond)/1000); err != nil {
			return nil //nolint:nilerr // It ended early, and its exit says why.
		}
		began = time.Now()
		enough := sync.OnceFunc(func() { close(heard) })
		buf := make([]byte, 256<<10)
		for {
			n, err := from.Read(buf)
			// What comes after the end of a timed recording is not part of it.
			if req.Live || d.Seconds() < float64(s.Seconds) {
				_, _ = d.Write(buf[:n])
				ended = time.Now()
			}
			if d.Seconds() >= 0.2 {
				enough() // There was a spectrum by then.
			}
			if !req.Live && d.Seconds() >= float64(s.Seconds) {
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
	out, err := endless(ctx, finish, heard, path, read, append(gainArgs(serial, s.Gains),
		"-f", strconv.FormatInt(demod.CenterHz(s.FrequencyHz), 10),
		"-s", strconv.Itoa(demod.RateHz), "-b", strconv.Itoa(demod.FilterHz))...)
	if err != nil {
		if !began.IsZero() {
			err = &startedError{err}
		}
		return evidence.Evidence{}, err
	}
	summary, packed := d.Spectrum()
	return evidence.Evidence{
		Mode: evidence.ModeHackRF, HardwareSerial: serial, AppliedGains: s.Gains, Dropouts: out.lost(),
		StartedAt: began, EndedAt: ended, Summary: summary, Spectrum: packed,
	}, nil
}
