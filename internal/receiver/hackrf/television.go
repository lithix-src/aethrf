package hackrf

import (
	"cmp"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/mpegts"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// nameless is how many packets a channel may send before a program is chosen without its name.
// That is about a second, and stations send their list every 0.4 s.
const nameless = 12_900

// television is a sink that makes a video of one program of a channel. It keeps nothing. Its
// samples are counted here, and read once for everybody by the channel, which then calls packets.
type television struct {
	to     receiver.Stream
	wanted int // The number of a program, or 0 for the first one.
	is     bands.Television
	set    setting
	view   *demod.View // Of the setting that is in force.
	start  func() (*converter, error)

	total   int            // Blocks.
	fresh   int            // Blocks that the channel did not get yet.
	reading sync.WaitGroup // Counts the blocks whose packets did not come yet.
	failed  atomic.Pointer[error]
	gone    atomic.Bool // Nobody wants its video any more.

	mu     sync.Mutex // For what follows. It comes from the last step of the channel.
	closed bool
	blocks int64
	from   atsc.State // What the channel had counted before this one began.
	last   block      // Without its samples and packets.
	count  byte
	one    []byte // Of the chosen program.
	told   int64  // The block at which it last said what is received.
	slow   bool   // At some time, the computer was.
	now    evidence.Television
	known  int // Packets since the first program was found.
	shown  int // The number of the program that is converted now.
	video  *converter
	tries  int
}

func newTelevision(c bands.Television, s setting, program int, to receiver.Stream, start func() (*converter, error)) *television {
	return &television{
		to: to, wanted: program, start: start, is: c, set: s, view: demod.NewViewAt(c.MiddleHz, s.centerHz, s.rateHz),
		now: evidence.Television{Channel: c.Number, FrequencyHz: c.MiddleHz, Programs: []evidence.TVProgram{}},
	}
}

// tune starts another spectrum: what comes now has other steps. The one from before is not kept.
func (d *television) tune(s setting) {
	d.set, d.view = s, demod.NewViewAt(d.is.MiddleHz, s.centerHz, s.rateHz)
}

// interrupted notes when nothing came.
func (d *television) interrupted(from, to time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.now.Interrupted(from, to)
}

// Write takes whole blocks. The channel gets the same ones right after it.
func (d *television) Write(iq []byte) (int, error) {
	if err := d.failed.Load(); err != nil {
		return 0, *err
	}
	size := d.set.chunk()
	for rest := iq; len(rest) >= size; rest = rest[size:] {
		if s, ok := d.view.Add(rest[:size]); ok {
			d.to.Spectrum(s)
		}
		d.total++
		d.fresh++
		d.reading.Add(1)
	}
	return len(iq), nil
}

// packets gets what one block had in it.
func (d *television) packets(station *mpegts.Station, b block) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return // Only the rest that comes at the very end, for someone who left before.
	}
	if d.blocks == 0 {
		d.from = b.before
	}
	if !b.rest {
		d.blocks++
		defer d.reading.Done()
	}
	d.slow = d.slow || b.slow
	d.last = block{after: b.after, programs: b.programs, slow: b.slow}
	if d.gone.Load() || d.failed.Load() != nil {
		return
	}
	if err := d.play(station, b); err != nil {
		d.failed.Store(&err)
	}
	if d.blocks >= d.told+100 {
		d.told = d.blocks
		d.tell(b.slow)
	}
}

// play converts what came of the chosen program.
func (d *television) play(station *mpegts.Station, b block) error {
	if err := d.choose(b); err != nil || d.video == nil {
		return err
	}
	d.one = station.TakeFor(&d.count, d.shown, b.ts, d.one[:0])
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
func (d *television) choose(b block) error {
	if d.video != nil && len(b.ts) == 0 {
		return nil
	}
	if len(b.programs) > 0 {
		d.known += len(b.ts) / 188
	}
	named := slices.ContainsFunc(b.programs, func(p mpegts.Program) bool { return p.Major > 0 }) || d.known > nameless
	i := slices.IndexFunc(b.programs, func(p mpegts.Program) bool {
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
	d.shown = b.programs[i].Number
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
func (d *television) tell(slow bool) {
	s := d.last.after
	d.now.TooSlow = slow
	d.now.Packets, d.now.Damaged = s.Right+s.Wrong-d.from.Right-d.from.Wrong, s.Wrong-d.from.Wrong
	d.now.SNRDB = 0
	if s.Locked {
		d.now.SNRDB = float64(int(s.SNR*10)) / 10
	}
	d.now.Received = d.now.Received || s.Right > d.from.Right
	d.now.Programs = []evidence.TVProgram{}
	for _, p := range d.last.programs {
		one := evidence.TVProgram{Number: p.Number, Name: p.Name, Encrypted: p.Encrypted, Shown: p.Number == d.shown}
		if p.Major > 0 {
			one.Channel = strconv.Itoa(p.Major) + "." + strconv.Itoa(p.Minor)
		}
		d.now.Programs = append(d.now.Programs, one)
	}
	d.now.Explain(s.There, d.wanted)
	d.to.Television(d.now)
}

// Flush waits for the packets of what it took, and for the end of the video.
func (d *television) Flush() {
	d.reading.Wait()
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}
	d.closed = true
	if d.blocks > 0 && !d.gone.Load() {
		d.tell(d.slow)
	}
	d.stop()
}

// Seconds is how much was received.
func (d *television) Seconds() float64 { return float64(d.total) / 100 }

// Spectrum returns the mean over the whole session, or since the radio was tuned anew.
func (d *television) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }
