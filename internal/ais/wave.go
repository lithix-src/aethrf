package ais

import (
	"math"

	"github.com/lithix-src/aetherrf/internal/demod"
)

// Reading a bit as a frequency makes noise worse. A ship's wave also has a phase that turns by
// a quarter for each bit, forward for high and back for low. Seen from something that always
// turns forward, the wave keeps its direction at a high bit and points the other way after a
// low one. A follower knows the direction from the bits before, so noise has to turn the wave
// by a quarter to be mistaken for a bit.
//
// It has to know the sender's frequency better than a slicer does. So there are a few for
// each step, and each corrects itself a little. The numbers were found by trying them out on
// weak made-up messages.
const (
	finer = 3
	// half is how many samples on either side of its middle a bit is added up over. It
	// reaches into its neighbors, as the wave does.
	half = 8
	// keep is how much of the direction each bit leaves to the next one.
	keep = 0.8
	// follow is how much of an error corrects the turn, and forget how fast that is undone.
	follow, forget = 0.02, 0.01
	// turns is how many samples it takes until every step has turned a whole number of times.
	turns = demod.ChannelRateHz / stepHz
)

// circle has the turn of one step, sample by sample.
var circle = func() (c [turns][2]float32) {
	for k := range c {
		sin, cos := math.Sincos(-2 * math.Pi * float64(k) / turns)
		c[k] = [2]float32{float32(cos), float32(sin)}
	}
	return c
}()

// wave holds the last samples of a channel, moved by some steps of frequency.
type wave struct {
	steps, turn  int
	i, q         [2 * len(shape)]float32 // Twice, so that the last ones are always in a row.
	at           int
	nowI, nowQ   float64 // Added up over one bit.
	lastI, lastQ float64 // The same one sample ago.
}

// follower reads bits from a wave at one phase and one fine frequency.
type follower struct {
	wave     int
	next     float64 // When the next bit is due, in samples.
	cos, sin float64 // How far the direction turns in one bit, as corrected.
	cos0     float64 // The same without a correction.
	sin0     float64
	i, q     float64 // The direction, as strong as the wave.
	ahead    bool    // Whether the wave pointed that way.
	high     bool
	framer   framer
}

// shape is how much each sample counts for a bit: an arch over a little more than one bit on
// either side, because ships round their bits off.
var shape = func() (s [2*half + 1]float32) {
	const wide = 1.2 * perBit
	sum := 0.0
	for k := range s {
		sum += math.Cos(math.Pi / 2 * float64(k-half) / wide)
	}
	for k := range s {
		s[k] = float32(math.Cos(math.Pi/2*float64(k-half)/wide) / sum)
	}
	return s
}()

func waves() (all []wave, followers []follower) {
	for k := -steps; k <= steps; k++ {
		all = append(all, wave{steps: (k + turns) % turns})
		for fine := range finer {
			off := (float64(fine) - (finer-1)/2.0) * stepHz / finer
			sin, cos := math.Sincos(math.Pi/2 + 2*math.Pi*off/BitHz)
			for p := range phases {
				followers = append(followers, follower{wave: len(all) - 1, next: 1 + perBit*float64(p)/phases, cos: cos, sin: sin, cos0: cos, sin0: sin})
			}
		}
	}
	return all, followers
}

// add takes the next sample.
func (w *wave) add(i, q float32) {
	c, s := circle[w.turn][0], circle[w.turn][1]
	w.turn = (w.turn + w.steps) % turns
	i, q = i*c-q*s, i*s+q*c
	const n = len(shape)
	w.i[w.at], w.i[w.at+n], w.q[w.at], w.q[w.at+n] = i, i, q, q
	if w.at++; w.at == n {
		w.at = 0
	}
	var sumI, sumQ float32
	is, qs := w.i[w.at:w.at+n], w.q[w.at:w.at+n]
	for k, v := range shape {
		sumI += v * is[k]
		sumQ += v * qs[k]
	}
	w.lastI, w.lastQ, w.nowI, w.nowQ = w.nowI, w.nowQ, float64(sumI), float64(sumQ)
}

// read takes the bit that lies part of the way from the wave's last sample to the one now, and
// returns a message that ends with it.
func (f *follower) read(w *wave, part float64) []byte {
	i, q := w.lastI+(w.nowI-w.lastI)*part, w.lastQ+(w.nowQ-w.lastQ)*part
	f.i, f.q = f.i*f.cos-f.q*f.sin, f.i*f.sin+f.q*f.cos
	ahead := i*f.i+q*f.q >= 0
	if !ahead {
		i, q = -i, -q
	}
	// The angle that is left between them says that the sender is a little off.
	if power := math.Sqrt((f.i*f.i + f.q*f.q) * (i*i + q*q)); power > 0 {
		off := follow * (q*f.i - i*f.q) / power
		f.cos, f.sin = f.cos-off*f.sin+forget*(f.cos0-f.cos), f.sin+off*f.cos+forget*(f.sin0-f.sin)
	}
	f.i, f.q = keep*f.i+(1-keep)*i, keep*f.q+(1-keep)*q
	high := ahead == f.ahead
	same := high == f.high
	f.ahead, f.high = ahead, high
	return f.framer.bit(same)
}
