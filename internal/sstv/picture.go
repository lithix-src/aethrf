package sstv

import (
	"math"
	"slices"
)

// clearEnough is how clear the tone of a line has to be. Weaker ones are only noise.
const clearEnough = 2

// drawing is a picture that arrives.
type drawing struct {
	mode   *mode
	at     float64 // Where its first block began.
	joined bool    // Its beginning was missed.
	first  int     // 1 if a joined picture begins with a line that has blue.
	length float64 // Positions from one block to the next.
	pulses []point
	blocks int // That were drawn.
	got    []bool
	pix    []byte // Red, green, blue and whether it arrived.
	silent int    // Blocks since the last one that arrived.
}

type point struct{ n, at float64 }

func newDrawing(m *mode, at float64, joined bool) *drawing {
	return &drawing{mode: m, at: at, joined: joined, length: ms(m.block), got: make([]bool, m.blocks()), pix: make([]byte, 4*m.width*m.height)}
}

func (d *drawing) where(block int) float64 { return d.at + d.length*float64(block) }

// done says that nothing more comes.
func (d *drawing) done() bool {
	return d.blocks == d.mode.blocks() || d.joined && float64(d.silent)*d.mode.block > 3000
}

// next draws the next block, if all of it is on the tape.
func (d *drawing) next(t *tape) bool {
	if d.done() || d.where(d.blocks+1)+ms(20) > float64(t.end()) {
		return false
	}
	near := d.where(d.blocks)
	within := ms(2)
	if len(d.pulses) == 0 {
		within = ms(5)
	}
	if at, deep := t.pulse(d.mode, near, within); deep > 100 {
		d.pulses = append(d.pulses, point{float64(d.blocks), at})
		d.fit()
	}
	d.draw(t, d.blocks)
	if d.blocks++; d.got[d.blocks-1] {
		d.silent = 0
	} else {
		d.silent++
	}
	return true
}

// steady is how far the two clocks can differ. A receiver is off by a few hundred-thousandths.
const steady = 100e-6

// fit puts a line through the pulses, so that one that is wrong moves nothing. The slope is what
// keeps a picture from leaning.
func (d *drawing) fit() {
	use := d.pulses
	for range 4 {
		var n, x, y, xx, xy float64
		for _, p := range use {
			n, x, y, xx, xy = n+1, x+p.n, y+p.at, xx+p.n*p.n, xy+p.n*p.at
		}
		usual := ms(d.mode.block)
		length := usual
		// A line of few points says little about the slope. This holds it where clocks usually are.
		const hold = 2000
		if v := xx - x*x/n; v > 0 {
			length = (xy - x*y/n + hold*usual) / (v + hold)
		}
		d.length = max(usual*(1-steady), min(usual*(1+steady), length))
		d.at = (y - d.length*x) / n
		off := func(p point) float64 { return math.Abs(p.at - d.at - d.length*p.n) }
		var all []float64
		for _, p := range use {
			all = append(all, off(p))
		}
		slices.Sort(all)
		limit := max(1.5, 3*all[len(all)/2])
		use = slices.DeleteFunc(slices.Clone(use), func(p point) bool { return off(p) > limit })
		if len(use) == len(all) || len(use) == 0 {
			return
		}
	}
}

// draw reads one block. Robot 36 needs two for the colors, and draws both with the second.
func (d *drawing) draw(t *tape, block int) {
	m, at := d.mode, d.where(block)
	d.got[block] = t.clear(at, m.block) > clearEnough
	if !m.turns {
		d.rows(t, block, at, at)
		return
	}
	if d.joined && block == 0 {
		votes := 0
		for n := range 6 {
			if t.mean(d.where(n)+ms(m.between+0.7), 3) > callHz != (n%2 == 1) {
				votes++
			}
		}
		if votes > 3 {
			d.first = 1
		}
	}
	switch {
	case (block+d.first)%2 == 0:
		return
	case block == 0:
		d.got[0] = false // Its other color was missed.
		return
	}
	d.got[block] = d.got[block] && d.got[block-1]
	d.got[block-1] = d.got[block]
	d.rows(t, block-1, d.where(block-1), at)
	d.rows(t, block, d.where(block-1), at)
}

func value(tone float64) float64 {
	return max(0, min(255, (tone-blackHz)*255/(whiteHz-blackHz)))
}

// rows draws the lines of one block. Red and blue may come from two different ones.
func (d *drawing) rows(t *tape, block int, redAt, blueAt float64) {
	m := d.mode
	stretch := d.length / m.block // Positions in a millisecond, as the clocks have it.
	read := func(base float64, s scan, x int, smooth float64) float64 {
		each := s.ms / float64(m.width)
		wide := max(3/stretch, smooth*each)
		at := max(wide/2, min(s.ms-wide/2, each*(float64(x)+0.5))) // What is beside the line is no color.
		return value(t.tone(base+(s.from+at)*stretch, wide*stretch))
	}
	for l, s := range m.y {
		out := d.pix[4*m.width*(block*m.lines+l):][:4*m.width]
		if !d.got[block] {
			clear(out)
			continue
		}
		for x := range m.width {
			y, red, blue := read(d.where(block), s, x, 1), read(redAt, m.red, x, 3), read(blueAt, m.blue, x, 3)
			c := out[4*x : 4*x+4]
			c[0] = whole(298.082*(y-16) + 408.583*(red-128))
			c[1] = whole(298.082*(y-16) - 100.291*(blue-128) - 208.12*(red-128))
			c[2] = whole(298.082*(y-16) + 516.411*(blue-128))
			c[3] = 255
		}
	}
}

func whole(v float64) byte { return byte(max(0, min(255, math.Round(v/256)))) }

// again draws everything once more, now that it is known how the clocks differ.
func (d *drawing) again(t *tape) {
	for n := range d.blocks {
		d.draw(t, n)
	}
}

// lines is how many arrived.
func (d *drawing) lines() (n int) {
	for _, g := range d.got {
		if g {
			n += d.mode.lines
		}
	}
	return n
}
