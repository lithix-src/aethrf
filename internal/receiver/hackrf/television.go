package hackrf

import (
	"cmp"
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

// channel reads one television channel, once for everybody who watches it.
type channel struct {
	number   int
	middleHz int64
	decoder  *atsc.Decoder
	station  *mpegts.Station

	// These are about the last samples. They stay as they are until the next ones come.
	ts            []byte // What they had in them.
	before, after atsc.State
	programs      []mpegts.Program
}

func newChannel(c bands.Television) *channel {
	return &channel{
		number: c.Number, middleHz: c.MiddleHz, station: mpegts.New(),
		decoder: atsc.New(demod.RateHz, float64(c.MiddleHz-demod.CenterHz(c.MiddleHz))),
	}
}

// push takes whole chunks.
func (c *channel) push(iq []byte) {
	c.before, c.ts = c.after, c.ts[:0]
	for ; len(iq) >= chunk; iq = iq[chunk:] {
		c.ts = c.decoder.Push(iq[:chunk], c.ts)
	}
	c.station.Push(c.ts)
	c.after, c.programs = c.decoder.State(), c.station.Programs()
}

// television is a sink that makes a video of one program of a channel. It keeps nothing.
type television struct {
	*channel
	to     receiver.Stream
	wanted int // The number of a program, or 0 for the first one.
	view   *demod.View
	start  func() (*converter, error)

	total int64
	from  atsc.State // What the channel had counted before this one began.
	count byte
	one   []byte // Of the chosen program.
	told  float64
	now   evidence.Television
	known int // Packets since the first program was found.
	shown int // The number of the program that is converted now.
	video *converter
	tries int
}

func newTelevision(c *channel, program int, to receiver.Stream, start func() (*converter, error)) *television {
	return &television{
		channel: c, wanted: program, to: to, start: start, view: demod.NewView(c.middleHz),
		now: evidence.Television{Channel: c.number, FrequencyHz: c.middleHz, Programs: []evidence.TVProgram{}},
	}
}

// Write takes the whole chunks that the channel has just read.
func (d *television) Write(iq []byte) (int, error) {
	if d.total == 0 {
		d.from = d.before
	}
	for rest := iq; len(rest) >= chunk; rest = rest[chunk:] {
		if s, ok := d.view.Add(rest[:chunk]); ok {
			d.to.Spectrum(s)
		}
	}
	d.total += int64(len(iq) / 2)
	d.now.Packets, d.now.Damaged = d.after.Right+d.after.Wrong-d.from.Right-d.from.Wrong, d.after.Wrong-d.from.Wrong
	d.now.Received = d.now.Received || d.after.Right > d.from.Right
	err := d.play()
	d.list()
	if at := d.Seconds(); at >= d.told+1 {
		d.told = at
		d.to.Television(d.now)
	}
	return len(iq), err
}

// play converts what came of the chosen program.
func (d *television) play() error {
	if err := d.choose(); err != nil || d.video == nil {
		return err
	}
	d.one = d.station.TakeFor(&d.count, d.shown, d.ts, d.one[:0])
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
	programs := d.programs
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

// list says what is received now, and which program is shown.
func (d *television) list() {
	d.now.SNRDB = 0
	if d.after.Locked {
		d.now.SNRDB = float64(int(d.after.SNR*10)) / 10
	}
	d.now.Programs = []evidence.TVProgram{}
	for _, p := range d.programs {
		one := evidence.TVProgram{Number: p.Number, Name: p.Name, Encrypted: p.Encrypted, Shown: p.Number == d.shown}
		if p.Major > 0 {
			one.Channel = strconv.Itoa(p.Major) + "." + strconv.Itoa(p.Minor)
		}
		d.now.Programs = append(d.now.Programs, one)
	}
	d.now.Explain(d.after.There, d.wanted)
}

// Flush waits for the end of the video.
func (d *television) Flush() {
	if d.total > 0 && d.told < d.Seconds() {
		d.told = d.Seconds()
		d.to.Television(d.now)
	}
	d.stop()
}

// Seconds is how much was received.
func (d *television) Seconds() float64 { return float64(d.total) / demod.RateHz }

// Spectrum returns the mean over the whole session.
func (d *television) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }
