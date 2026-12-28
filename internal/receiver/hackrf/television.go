package hackrf

import (
	"cmp"
	"context"
	"slices"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/mpegts"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// tvFilterHz lets a whole channel in, which is 6 MHz wide and lies beside the center.
const tvFilterHz = 7_000_000

// nameless is how many packets a channel may send before a program is chosen without its name.
// That is about a second, and stations send their list every 0.4 s.
const nameless = 12_900

// television is a sink that makes a video of one program. It keeps nothing.
type television struct {
	to      receiver.Stream
	wanted  int // The number of a program, or 0 for the first one.
	view    *demod.View
	decoder *atsc.Decoder
	station *mpegts.Station
	start   func() (*converter, error)

	total int64
	rest  []byte // Samples that do not fill a block yet.
	ts    []byte // What the last block had in it.
	one   []byte // Of the chosen program.
	told  float64
	now   evidence.Television
	known int // Packets since the first program was found.

	shown int // The number of the program that is converted now.
	video *converter
	tries int
}

func (a *Adapter) watch(ctx context.Context, path, serial string, req receiver.Request) (evidence.Evidence, error) {
	tool, err := a.tool(videoTool)
	if err != nil {
		return evidence.Evidence{}, err
	}
	tv := *req.Profile.TV
	c, _ := bands.TelevisionAt(tv.FrequencyHz)
	d := &television{
		to: req.Stream, wanted: tv.Program, station: mpegts.New(),
		view: demod.NewView(c.MiddleHz), decoder: atsc.New(demod.RateHz, float64(c.MiddleHz-demod.CenterHz(c.MiddleHz))),
		start: func() (*converter, error) { return convert(ctx, tool, req.Stream.Video) },
		now:   evidence.Television{Channel: c.Number, FrequencyHz: c.MiddleHz, Programs: []evidence.TVProgram{}},
	}
	defer d.Flush()
	return a.tuned(ctx, path, serial, req, demod.CenterHz(c.MiddleHz), tv.Seconds, d, "-u", "tv")
}

// Write takes any number of bytes.
func (d *television) Write(p []byte) (int, error) {
	const block = 2 * demod.RateHz / 100
	d.rest = append(d.rest, p...)
	at := 0
	for ; len(d.rest)-at >= block; at += block {
		if err := d.samples(d.rest[at : at+block]); err != nil {
			return 0, err
		}
	}
	d.rest = d.rest[:copy(d.rest, d.rest[at:])]
	return len(p), nil
}

func (d *television) samples(iq []byte) error {
	if s, ok := d.view.Add(iq); ok {
		d.to.Spectrum(s)
	}
	d.total += int64(len(iq) / 2)
	d.ts = d.decoder.Push(iq, d.ts[:0])
	d.station.Push(d.ts)
	err := d.play()
	if at := d.Seconds(); at >= d.told+1 {
		d.told = at
		d.tell()
	}
	return err
}

// play converts what came of the chosen program.
func (d *television) play() error {
	if err := d.choose(); err != nil || d.video == nil {
		return err
	}
	d.one = d.station.Take(d.shown, d.ts, d.one[:0])
	if len(d.one) == 0 || d.video.write(d.one) {
		return nil
	}
	if d.video.end(); d.video.worked() {
		d.tries = 0
	}
	d.video = nil // Another one starts with what comes next.
	if d.tries++; d.tries > 3 {
		return unavailable(evidence.ReasonAdapterError, videoTool+", which makes the video, stopped by itself several times. The HackRF is not the cause.")
	}
	return nil
}

// choose starts the video of the wanted program, or of the first one that can be shown, as
// soon as it is known which that is.
func (d *television) choose() error {
	if d.video != nil && len(d.ts) == 0 {
		return nil
	}
	programs := d.station.Programs()
	if len(programs) > 0 {
		d.known += len(d.ts) / 188
	}
	named := slices.ContainsFunc(programs, func(p mpegts.Program) bool { return p.Major > 0 }) || d.known > nameless
	i := slices.IndexFunc(programs, func(p mpegts.Program) bool {
		return p.Video && p.Number == cmp.Or(d.wanted, d.shown, p.Number)
	})
	switch {
	case i < 0:
		d.stop() // It may have become encrypted.
		d.shown = 0
		return nil
	case d.video != nil || d.wanted == 0 && !named:
		return nil
	}
	d.shown = programs[i].Number
	var err error
	d.video, err = d.start()
	return err
}

func (d *television) stop() {
	if d.video != nil {
		d.video.end()
		d.video = nil
	}
}

// tell reports what is received now.
func (d *television) tell() {
	s := d.decoder.State()
	d.now.Packets, d.now.Damaged = s.Right+s.Wrong, s.Wrong
	d.now.SNRDB = 0
	if s.Locked {
		d.now.SNRDB = float64(int(s.SNR*10)) / 10
	}
	d.now.Received = d.now.Received || s.Right > 0
	d.now.Programs = []evidence.TVProgram{}
	for _, p := range d.station.Programs() {
		one := evidence.TVProgram{Number: p.Number, Name: p.Name, Encrypted: p.Encrypted, Shown: p.Number == d.shown}
		if p.Major > 0 {
			one.Channel = strconv.Itoa(p.Major) + "." + strconv.Itoa(p.Minor)
		}
		d.now.Programs = append(d.now.Programs, one)
	}
	d.now.Explain(s.There, d.wanted)
	d.to.Television(d.now)
}

// Flush waits for the end of the video.
func (d *television) Flush() {
	if d.total > 0 {
		d.tell()
		d.total = 0
	}
	d.stop()
}

// Seconds is how much was received.
func (d *television) Seconds() float64 { return float64(d.total) / demod.RateHz }

// Spectrum returns the mean over the whole session.
func (d *television) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }
