package hackrf

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/sstv"
)

// picturesPassHz lets the signal in with everything that shifts it.
const picturesPassHz = 17_500

// pictures is a sink that reads the pictures of the space station. The sound of the signal
// never leaves its decoder.
type pictures struct {
	to      receiver.Stream
	view    *demod.View
	cut     *demod.Channels
	decoder *sstv.Decoder
	total   int64
	rest    []byte // Samples that do not fill a block yet.
	told    float64
}

func (a *Adapter) lookForPictures(ctx context.Context, what program, serial string, req receiver.Request) (evidence.Evidence, error) {
	s := *req.Profile.SSTV
	d := &pictures{
		to: req.Stream, view: demod.NewView(s.FrequencyHz), cut: demod.NewChannels(picturesPassHz, 0),
		decoder: sstv.New(time.Now, req.Stream.Picture),
	}
	return a.tuned(ctx, what, serial, req, demod.CenterHz(s.FrequencyHz), s.Seconds, d, "-u", "iss")
}

// Write takes any number of bytes.
func (d *pictures) Write(p []byte) (int, error) {
	const block = 2 * demod.RateHz / 100
	d.rest = append(d.rest, p...)
	at := 0
	for ; len(d.rest)-at >= block; at += block {
		d.samples(d.rest[at : at+block])
	}
	d.rest = d.rest[:copy(d.rest, d.rest[at:])]
	return len(p), nil
}

func (d *pictures) samples(iq []byte) {
	if s, ok := d.view.Add(iq); ok {
		d.to.Spectrum(s)
	}
	d.total += int64(len(iq) / 2)
	d.cut.Add(iq, func(_ int, i, q []float32) { d.decoder.Add(i, q) })
	if at := d.Seconds(); at >= d.told+1 {
		d.told = at
		d.to.Reception(evidence.Reception{Heard: d.decoder.Heard()})
	}
}

// Flush ends a picture that is still on its way.
func (d *pictures) Flush() { d.decoder.Flush() }

// Seconds is how much was received.
func (d *pictures) Seconds() float64 { return float64(d.total) / demod.RateHz }

// Spectrum returns the mean over the whole session.
func (d *pictures) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }
