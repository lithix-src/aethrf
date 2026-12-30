package atsc

import (
	"math"
	"sync"
)

// What the receiver has to be set to for one channel. At this rate the channels right above and below do not fold into
// the wanted one, however strong they are: what folds into it lies more than 9 MHz away, where the
// radio's own filter stops it.
const (
	RateHz   = 12_000_000
	FilterHz = 7_000_000 // Lets a whole channel in, which is 6 MHz wide and lies beside the center.
)

// The same for two channels side by side, with the border between them in the center. What folds
// into them lies more than 14 MHz away. Reading one of them costs hardly more than at RateHz.
const (
	PairRateHz   = 20_000_000
	PairFilterHz = 14_000_000
)

const batch = 64 // Blocks that each step takes at a time.

// Decoder turns samples into packets.
type Decoder struct {
	rate   float64
	middle oscillator // Brings the middle of the channel to 0 Hz.
	level  complex64  // The receiver's own constant part.

	samples []complex64
	front   *resampler
	carrier carrier
	equal   *equalizer
	reader  *reader

	fresh []complex64 // Of take.
	paths *[parts]path

	// What each step made in the last turn, and what it makes meanwhile.
	symbols, nextSymbols []complex64
	seen, nextSeen       [][]complex64
	values, nextValues   []float32

	locked bool
	tries  int // Searches for a station,
	pilots int // and those that saw its pilot.
	at     int // Of the next symbol that the equalizer gives, in its field.
	start  []float32
	wrong  []float32
	turns  int
	late   float64 // How late the symbols were, added up since the front last heard of it.
	noise  float64 // The mean square error of the symbols that are known.
	fits   float32 // Of the field sync that is passing: how much it is like the known one,
	off    float32 // and its square error.
	missed int     // Field syncs in a row that were not there.

	state State
}

// State says how reception goes.
type State struct {
	Locked bool
	There  bool    // Something sends a pilot like that of a station, whether it can be read or not.
	SNR    float64 // Of the known symbols after the equalizer, in dB. Below about 15 nothing is right.
	PPM    float64 // How wrong the clock is, in millionths.
	Pilot  float64 // How far the pilot is off, in Hz.
	Right  int     // Packets.
	Wrong  int
	Locks  int
}

// New makes a decoder for complex samples of rate Hz with the middle of the channel at hz.
func New(rate, hz float64) *Decoder {
	spectra := func() [][]complex64 {
		all := make([][]complex64, batch)
		for i := range all {
			all[i] = make([]complex64, points)
		}
		return all[:0]
	}
	return &Decoder{
		seen: spectra(), nextSeen: spectra(),
		rate: rate, middle: oscillator{step: -hz / rate}, start: lead(), wrong: make([]float32, block),
		symbols: make([]complex64, 0, batch*block), nextSymbols: make([]complex64, 0, batch*block),
		values: make([]float32, 0, batch*block), nextValues: make([]float32, 0, batch*block),
	}
}

// Again returns a decoder for the same channel after the receiver was set anew. It has to find the
// station once more, and goes on counting.
func (d *Decoder) Again(rate, hz float64) *Decoder {
	next, s := New(rate, hz), d.State()
	next.state.Right, next.state.Wrong, next.state.Locks = s.Right, s.Wrong, s.Locks
	return next
}

// State returns how it goes.
func (d *Decoder) State() State {
	s := d.state
	s.There = d.pilots > 0 && 2*d.pilots >= d.tries // One look can be wrong.
	if s.Locked = d.locked; d.locked {
		s.SNR = 10 * math.Log10(21/d.noise)
	}
	if d.reader != nil {
		s.Right += d.reader.packets.Right
		s.Wrong += d.reader.packets.Wrong
	}
	return s
}

// Push takes samples of 8 bits, real and imaginary in turn, and appends the packets that are
// whole now to out. They are some hundredths of a second behind the samples.
func (d *Decoder) Push(iq []byte, out []byte) []byte {
	if !d.locked {
		d.samples = append(d.samples, d.take(iq)...)
		if !d.lock() {
			return out
		}
		iq = nil
	}
	var fresh []complex64
	var other sync.WaitGroup
	other.Go(func() { fresh = d.take(iq) }) // Meanwhile the rest works on what came before.
	// Only whole batches, so that all steps always have work. What is left waits for the next call.
	for d.locked && int(d.front.at+d.front.step*batch*block)+reach < len(d.samples) {
		out = d.turn(out)
	}
	other.Wait()
	if used := int(d.front.at) - reach; used > 0 {
		used = min(used, len(d.samples))
		d.samples = d.samples[:copy(d.samples, d.samples[used:])]
		d.front.at -= float64(used)
	}
	d.samples = append(d.samples, fresh...)
	return out
}

// Flush appends what is left in between the steps. Nothing can be pushed after it.
func (d *Decoder) Flush(out []byte) []byte {
	for d.locked {
		if out = d.turn(out); len(d.symbols)+len(d.seen)+len(d.values) == 0 {
			break
		}
	}
	return out
}

// take makes numbers of the bytes and brings the middle of the channel to 0 Hz.
func (d *Decoder) take(iq []byte) []complex64 {
	n := len(iq) / 2
	if cap(d.fresh) < n {
		d.fresh = make([]complex64, n)
	}
	x := d.fresh[:n]
	for from := 0; from < n; from += block {
		part, bytes := x[from:min(n, from+block)], iq[2*from:]
		var sum complex64
		for i := range part {
			two := bytes[2*i:][:2]
			v := complex(float32(int8(two[0]))/32, float32(int8(two[1]))/32) //nolint:gosec // They are signed bytes.
			sum += v
			part[i] = v - d.level
		}
		// What is constant comes from the receiver.
		d.level += (sum/complex(float32(len(part)), 0) - d.level) * complex(float32(len(part))/65536, 0)
	}
	d.middle.run(x)
	return x
}

// turn makes four steps at the same time, each with what the one before made in the last
// turn, so that a computer can use as many processors.
func (d *Decoder) turn(out []byte) []byte {
	var others sync.WaitGroup
	others.Go(func() { out = d.reader.read(d.values, out) })
	others.Go(func() {
		d.nextValues = d.nextValues[:len(d.seen)*block]
		for i, seen := range d.seen {
			d.block(seen, d.nextValues[i*block:][:block])
		}
	})
	others.Go(func() {
		d.nextSeen = d.nextSeen[:len(d.symbols)/block]
		for i, seen := range d.nextSeen {
			d.equal.look(d.symbols[i*block:][:block], seen)
		}
	})
	d.nextSymbols = d.nextSymbols[:0]
	for len(d.nextSymbols) < batch*block {
		x := d.nextSymbols[len(d.nextSymbols):][:block]
		if !d.front.next(d.samples, x) {
			break
		}
		d.carrier.run(x)
		d.nextSymbols = d.nextSymbols[:len(d.nextSymbols)+block]
	}
	others.Wait()
	d.follow()
	d.symbols, d.nextSymbols = d.nextSymbols, d.symbols
	d.seen, d.nextSeen = d.nextSeen, d.seen
	d.values, d.nextValues = d.nextValues, d.values
	return out
}

// follow moves the clock of the front to where the equalizer saw the symbols.
func (d *Decoder) follow() {
	d.front.at -= d.late * 0.004 * d.front.step
	d.front.step *= 1 - d.late*0.004*0.002/block
	d.state.PPM = (d.front.step*SymbolRate/d.rate - 1) * 1e6
	d.late = 0
}

// block equalizes symbols, without the pilot, and learns from how wrong they are. seen is what
// the equalizer saw of them.
func (d *Decoder) block(seen []complex64, values []float32) {
	d.equal.run(seen, values)
	var late float64
	var older, old, oldWrong float32 // Of the last two symbols: what they had to be, and by how much they were not.
	for i, v := range values {
		v -= pilotLevel
		values[i] = v
		want := decide(v)
		if pos := d.at % segment; pos < 4 {
			want = d.start[pos]
		}
		if d.at < known {
			want = d.expect(v)
		}
		wrong := want - v
		d.wrong[i] = wrong
		if i > 1 {
			late -= float64(oldWrong * (want - older))
		}
		older, old, oldWrong = old, want, wrong
		if d.at++; d.at == field*segment {
			d.at = 0
		}
	}
	d.late += late / (block * 42) // About half of how late they are, in symbols.
	// A channel that is known changes slowly, so not every block has to teach.
	if d.turns++; d.noise > settled {
		d.equal.improve(seen, d.wrong, 0.04)
	} else if d.turns%4 == 0 {
		d.equal.improve(seen, d.wrong, 0.02)
	}
}

// expect returns what a symbol of a field sync has to be, and compares: a few that do not fit
// mean that the station is gone.
func (d *Decoder) expect(v float32) float32 {
	want := d.start[d.at]
	if d.at == 0 {
		d.fits, d.off = 0, 0
	}
	const first, last = 4 + 511, 4 + 511 + 63
	switch {
	case d.at < first:
		d.fits += want * v
		d.off += (want - v) * (want - v)
	case d.at == first:
		d.noise += (float64(d.off)/first - d.noise) / 4
		if d.fits > 0.5*25*first {
			d.missed = 0
		} else if d.missed++; d.missed > 4 {
			d.locked = false
		}
	case d.at >= last && d.at < last+63: // Its sign changes from field to field.
		want = float32(math.Copysign(5, float64(v)))
	}
	return want
}

// settled is the noise below which the equalizer has found the channel.
const settled = 0.6

// decide returns the level that is nearest to a value.
func decide(v float32) float32 {
	return float32(2*int32((min(max(v, -7), 7)+8)/2) - 7)
}
