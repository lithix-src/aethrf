package sstv

import (
	"bytes"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// fewest is how many lines have to arrive before anybody hears of a picture.
const fewest = 16

// Decoder looks for pictures and reads them. tell gets each picture when something new came, with
// the first line that is new. It may keep the picture, but not Pix.
type Decoder struct {
	now   func() time.Time
	tell  func(p evidence.Picture, from int)
	front *front
	tape  tape
	total int64

	looked int // How far headers were looked for.
	joined int // And pictures that began before.
	free   int // Where the last picture ended.
	best   header
	draw   *drawing
	begun  time.Time
	number int
	told   int // Lines of it.
	named  bool
}

// New prepares to read pictures.
func New(now func() time.Time, tell func(p evidence.Picture, from int)) *Decoder {
	return &Decoder{now: now, tell: tell, front: newFront()}
}

// Add takes samples at RateHz, with the signal within 11 kHz of the middle.
func (d *Decoder) Add(i, q []float32) {
	d.total += int64(len(i))
	d.front.add(i, q, d.tape.add)
	d.look()
	if d.draw == nil {
		d.tape.forget(d.tape.end() - int(ms(10_000)))
		return
	}
	for d.draw.next(&d.tape) {
		d.progress()
	}
	if d.draw.done() {
		d.finish()
	}
}

// Heard says whether there was a signal in the last second, of a picture or not.
func (d *Decoder) Heard() bool {
	return d.tape.clear(float64(d.tape.end())-ms(1000), 1000) > clearEnough
}

// Flush ends the picture that is being received.
func (d *Decoder) Flush() {
	if d.draw != nil {
		d.finish()
	}
}

// look searches what is new for the beginning of a picture, each millisecond.
func (d *Decoder) look() {
	const step = toneHz / 1000
	d.looked = max(d.looked, d.tape.from+int(ms(headerMs)))
	for ; d.looked < d.tape.end(); d.looked += step {
		h, ok := d.tape.header(float64(d.looked))
		if ok && (d.best.mode == nil || h.miss < d.best.miss) {
			d.best = h
		}
		if d.best.mode != nil && float64(d.looked) > d.best.at+ms(20) {
			d.start(d.best.mode, d.best.at, false)
			d.best = header{}
		}
	}
	if d.draw != nil || d.best.mode != nil || d.tape.end()-d.joined < int(ms(500)) {
		return
	}
	d.joined = d.tape.end()
	if !d.Heard() {
		return
	}
	if m, at := d.tape.join(d.free); m != nil {
		d.start(m, at, true)
	}
}

func (d *Decoder) start(m *mode, at float64, joined bool) {
	if d.draw != nil {
		d.finish()
	}
	d.draw = newDrawing(m, at, joined)
	d.begun = d.now().Add(-time.Duration((float64(d.tape.end()) - at) / toneHz * float64(time.Second)))
	d.told, d.named = 0, false
}

func (d *Decoder) picture() evidence.Picture {
	w := d.draw
	return evidence.Picture{
		Number: d.number, Mode: w.mode.name, Width: w.mode.width, Height: w.mode.height, StartedAt: d.begun,
		Seconds: float64(w.blocks) * w.mode.block / 1000, Lines: w.blocks * w.mode.lines, Received: w.lines(), StartMissed: w.joined, Pix: w.pix,
	}
}

// progress tells what is new, once it is sure that there is a picture.
func (d *Decoder) progress() {
	w := d.draw
	drawn := w.blocks * w.mode.lines
	if w.mode.turns && (w.blocks+w.first)%2 == 1 {
		drawn-- // Its other color is still to come.
	}
	if !d.named && w.lines() >= fewest {
		d.named = true
		d.number++
	}
	if d.named && drawn > d.told {
		p := d.picture()
		p.Lines = drawn
		d.tell(p, d.told)
		d.told = drawn
	}
}

// finish draws the whole picture again and tells that nothing more comes.
func (d *Decoder) finish() {
	w := d.draw
	w.again(&d.tape)
	if d.named {
		p := d.picture()
		p.Pix = bytes.Clone(p.Pix)
		p.Done = true
		if w.joined { // How much came before is not known, so only what was sent is shown.
			for w.blocks > 0 && !w.got[w.blocks-1] {
				w.blocks--
			}
			p.Lines, p.Height = w.blocks*w.mode.lines, w.blocks*w.mode.lines
			p.Seconds = float64(w.blocks) * w.mode.block / 1000
			p.Pix = p.Pix[:4*p.Width*p.Height]
		}
		d.tell(p, 0)
	}
	d.draw = nil
	d.joined, d.free = d.tape.end(), d.tape.end()
}
