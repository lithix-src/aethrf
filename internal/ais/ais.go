// Package ais reads what ships broadcast about themselves on 161.975 and 162.025 MHz: who
// they are, where, how fast and where to. It is pure: samples go in, and results come out.
//
// It takes only broadcasts whose checksum is right, and none that is meant for one ship. It
// repairs nothing, answers nothing and estimates nothing, and keeps no samples.
package ais

import (
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

// middleHz is between the two channels, and apartHz from each of them.
const (
	middleHz = (bands.ShipMessagesLowHz + bands.ShipMessagesHighHz) / 2
	apartHz  = (bands.ShipMessagesHighHz - bands.ShipMessagesLowHz) / 2
)

// What the receiver has to be set to: the same as for listening.
const (
	RateHz   = demod.RateHz
	FilterHz = demod.FilterHz
)

const (
	// BitHz is how many bits a ship sends in a second.
	BitHz  = 9600
	perBit = demod.ChannelRateHz / float64(BitHz) // Samples.
	block  = RateHz / 100
	// passHz lets a message through whose sender is off by as much as the slicers allow.
	passHz = 9_500
	// recently is how long a ship stays in the live list. At anchor one sends every 3 minutes.
	recently = 10 * time.Minute
)

// A bit is a frequency above or below the sender's own, by 2.4 kHz. Neither that frequency
// nor when a bit begins is known, because a HackRF can be off by some kHz. So every channel
// is read in several ways at once, and the checksum says which of them was right. The
// slicers here take a bit for a frequency, and the followers in wave.go for a turn of the
// wave. Followers read weaker messages, and slicers do not care how exactly the wave turns.
const (
	phases = 5
	stepHz = 800
	steps  = 5 // On either side of the middle: 4 kHz, or 25 parts in a million.
)

// Decoder is one session. It is an io.Writer for samples as a HackRF sends them: signed
// bytes, I and Q in turn.
type Decoder struct {
	now      func() time.Time
	frame    func(evidence.Spectrum)
	view     *demod.View
	cut      *demod.Channels
	channels [2]channel
	all      tracker
	rest     []byte // Bytes that do not fill a block yet.
	total    int64
}

// New returns a decoder that gives a spectrum to frame ten times a second.
func New(now func() time.Time, frame func(evidence.Spectrum)) *Decoder {
	d := &Decoder{now: now, frame: frame, view: demod.NewView(middleHz), cut: demod.NewChannels(passHz, -apartHz, apartHz)}
	for n := range d.channels {
		d.channels[n].start()
	}
	return d
}

// CenterHz is where to tune.
func CenterHz() int64 { return demod.CenterHz(middleHz) }

// Write takes any number of bytes.
func (d *Decoder) Write(p []byte) (int, error) {
	d.rest = append(d.rest, p...)
	at := 0
	for ; len(d.rest)-at >= 2*block; at += 2 * block {
		d.samples(d.rest[at : at+2*block])
	}
	d.rest = d.rest[:copy(d.rest, d.rest[at:])]
	return len(p), nil
}

// Flush reads what is left when nothing more comes.
func (d *Decoder) Flush() {
	if n := len(d.rest) &^ 1; n > 0 {
		d.samples(d.rest[:n])
	}
	d.rest = nil
}

// Seconds is how much was received.
func (d *Decoder) Seconds() float64 { return float64(d.total) / RateHz }

// Decoded returns everything that was read.
func (d *Decoder) Decoded() evidence.Decoded { return d.all.decoded(time.Time{}) }

// Recent returns what was read, with only the ships that are still heard.
func (d *Decoder) Recent(now time.Time) evidence.Decoded { return d.all.decoded(now.Add(-recently)) }

// Spectrum returns the mean over the whole session.
func (d *Decoder) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }

func (d *Decoder) samples(iq []byte) {
	if s, ok := d.view.Add(iq); ok {
		d.frame(s)
	}
	d.total += int64(len(iq) / 2)
	d.cut.Add(iq, func(n int, i, q []float32) {
		d.channels[n].read(i, q, func(message []byte, levelDB float64) { d.all.hear(message, d.now(), levelDB) })
	})
}

// smoothing is how many samples a bit's frequency is the mean of. More would run into the
// next bit.
const smoothing = 6

// channel turns the samples of one channel into messages.
type channel struct {
	lastI, lastQ float32
	freq         [smoothing]float64 // The last ones, in Hz.
	at           int64
	before       float64 // The smoothed frequency one sample ago.
	level        float64 // Mean power of late.
	slicers      []slicer
	waves        []wave
	followers    []follower
	last         []byte // The message read last, and when.
	lastAt       int64
}

// slicer reads bits at one phase, taking what is above one frequency for high.
type slicer struct {
	next    float64 // When the next bit is due, in samples.
	aboveHz float64
	high    bool
	framer  framer
}

func (c *channel) start() {
	c.waves, c.followers = waves()
	for p := range phases {
		for k := -steps; k <= steps; k++ {
			c.slicers = append(c.slicers, slicer{next: 1 + perBit*float64(p)/phases, aboveHz: float64(k * stepHz)})
		}
	}
}

// levelTime is how many samples the level is a mean over: 5 ms.
const levelTime = demod.ChannelRateHz / 200

func (c *channel) read(is, qs []float32, found func(message []byte, levelDB float64)) {
	for n, i := range is {
		q := qs[n]
		// The angle between two samples is the frequency.
		re, im := float64(i*c.lastI+q*c.lastQ), float64(q*c.lastI-i*c.lastQ)
		c.lastI, c.lastQ = i, q
		c.level += (float64(i*i+q*q) - c.level) / levelTime
		c.freq[c.at%smoothing] = math.Atan2(im, re) / (2 * math.Pi) * demod.ChannelRateHz
		c.at++
		now := 0.0
		for _, f := range c.freq {
			now += f / smoothing
		}
		for k := range c.slicers {
			s := &c.slicers[k]
			if s.next > float64(c.at) {
				continue
			}
			// The bit's middle lies between the last two samples.
			part := s.next - float64(c.at-1)
			s.next += perBit
			high := c.before+(now-c.before)*part > s.aboveHz
			same := high == s.high
			s.high = high
			if message := s.framer.bit(same); message != nil && c.isNew(message) {
				found(message, 10*math.Log10(c.level+1e-12))
			}
		}
		c.before = now
		for k := range c.waves {
			c.waves[k].add(i, q)
		}
		for k := range c.followers {
			f := &c.followers[k]
			if f.next > float64(c.at) {
				continue
			}
			part := f.next - float64(c.at-1)
			f.next += perBit
			if message := f.read(&c.waves[f.wave], part); message != nil && c.isNew(message) {
				found(message, 10*math.Log10(c.level+1e-12))
			}
		}
	}
}

// isNew leaves out a message that another slicer just read.
func (c *channel) isNew(message []byte) bool {
	const same = 2 * (demod.ChannelRateHz/BitHz + 1) // Two bits.
	if c.at-c.lastAt <= same && string(message) == string(c.last) {
		return false
	}
	c.last, c.lastAt = append(c.last[:0], message...), c.at
	return true
}
