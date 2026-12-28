package hackrf

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// shape is how a program lays out what it measures.
type shape struct {
	rowHz  int64         // What one row covers.
	rateHz int64         // The sample rate, which the number of bins in a row refers to.
	stepHz int64         // How far one tuning step reaches. The last one can go beyond the range.
	took   time.Duration // How long measuring one row takes. The time in it is when that was over.
}

// hackrfRows is what hackrf_sweep prints. One USB transfer has 16 blocks of 8192 samples.
var hackrfRows = shape{rowHz: 5_000_000, rateHz: 20_000_000, stepHz: 20_000_000, took: 16 * 8192 * time.Second / 20_000_000}

const (
	maxRowBytes = 1 << 20
	stampLayout = "2006-01-02, 15:04:05.000000"
)

// rows adds up what hackrf_sweep prints:
//
//	date, time, hz_low, hz_high, hz_bin_width, num_samples, dB, dB, ...
//
// Rows are not in order of frequency. A sweep begins with the row of the lowest one.
type rows struct {
	shape
	sweep    profile.Sweep
	skip     int // Sweeps to leave out at the start.
	progress func(int)
	frames   func(evidence.Spectrum) // Gets the spectrum of the last moments, if it is set.
	whole    chan struct{}           // Closed when one full sweep was measured.

	now    *spectrum.Bins // Since the last frame.
	framed time.Time

	fft         int // Bins per rateHz, from the first row.
	begun       int // Sweeps that have begun.
	bins        *spectrum.Bins
	first, last time.Time
}

func newRows(s profile.Sweep, skip int, progress func(int)) *rows {
	return &rows{shape: hackrfRows, sweep: s, skip: skip, progress: progress, whole: make(chan struct{})}
}

func (r *rows) read(from io.Reader) error {
	lines := bufio.NewScanner(from)
	lines.Buffer(nil, maxRowBytes)
	for lines.Scan() {
		if err := r.add(lines.Text()); err != nil {
			return err
		}
	}
	return lines.Err()
}

func (r *rows) add(line string) error {
	f := strings.Split(line, ", ")
	if len(f) < 7 {
		return fmt.Errorf("a row has only %d fields", len(f))
	}
	at, err1 := time.Parse(stampLayout, f[0]+", "+f[1])
	low, err2 := strconv.ParseInt(f[2], 10, 64)
	high, err3 := strconv.ParseInt(f[3], 10, 64)
	fft, err4 := strconv.Atoi(f[5])
	if err := errors.Join(err1, err2, err3, err4); err != nil {
		return err
	}
	values := f[6:]
	offset := low - r.sweep.StartHz
	switch {
	case high-low != r.rowHz || offset < 0 || offset%r.rowHz != 0 || offset >= r.sweep.StopHz-r.sweep.StartHz+r.stepHz:
		return fmt.Errorf("a row covers %d to %d Hz, which was not asked for", low, high)
	case fft <= 0 || int64(len(values)) != int64(fft)*r.rowHz/r.rateHz:
		return fmt.Errorf("a row has %d bins, which does not fit %d for the whole bandwidth", len(values), fft)
	case r.fft != 0 && r.fft != fft:
		return fmt.Errorf("the bin width changed from 1/%d to 1/%d", r.fft, fft)
	}
	if r.fft == 0 {
		r.fft = fft
		width := float64(r.rateHz) / float64(fft)
		r.bins = spectrum.NewBins(r.sweep.StartHz, width, spectrum.BinsIn(r.sweep, width))
		r.now = spectrum.NewBins(r.sweep.StartHz, width, spectrum.BinsIn(r.sweep, width))
	}
	if offset == 0 {
		r.begun++
		done := r.done()
		if done == 1 {
			close(r.whole)
		}
		if done > 0 && r.progress != nil {
			r.progress(done)
		}
		if done > 0 && r.frames != nil {
			r.frame(at)
		}
	}
	base := int(offset/r.rowHz) * len(values)
	for i, v := range values {
		db, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return err
		}
		if r.begun > r.skip {
			r.bins.Add(base+i, db)
			if r.frames != nil {
				r.now.Add(base+i, db)
			}
		}
	}
	if r.begun > r.skip {
		if r.first.IsZero() {
			r.first = at
		}
		r.last = at
	}
	return nil
}

// done is how many sweeps are complete.
func (r *rows) done() int { return max(0, r.begun-1-r.skip) }

// frameEvery is how often a live spectrum is shown. The tool sweeps much faster.
const frameEvery = 200 * time.Millisecond

// frame hands on what was measured since the last one, if that is long enough ago.
func (r *rows) frame(at time.Time) {
	if at.Sub(r.framed) < frameEvery && !at.Before(r.framed) {
		return
	}
	r.framed = at
	_, packed := r.now.Pack()
	r.now = spectrum.NewBins(r.now.StartHz, r.now.Width, spectrum.BinsIn(r.sweep, r.now.Width))
	if packed != nil {
		r.frames(*packed)
	}
}

func (r *rows) pack() (*evidence.Summary, *evidence.Spectrum) {
	if r.bins == nil {
		return nil, nil
	}
	return r.bins.Pack()
}
