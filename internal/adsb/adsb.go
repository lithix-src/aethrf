// Package adsb reads what aircraft broadcast about themselves on 1090 MHz: who they are,
// where, how high and how fast. It is pure: samples go in, and results come out.
//
// It takes only broadcasts whose checksum is right. It repairs nothing, answers nothing and
// estimates nothing, and keeps no samples.
package adsb

import (
	"math"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

// FrequencyHz is where aircraft send. There is no other.
const FrequencyHz = bands.AircraftMessagesHz

// What the receiver has to be set to. They are those of listening, so that the false signal
// at the center is beside the aircraft here too.
const (
	RateHz   = demod.RateHz
	FilterHz = demod.FilterHz
)

// Lengths in samples. A bit takes 1 µs, and is a pulse in its first or in its second half.
const (
	perBit   = RateHz / 1_000_000
	pulse    = perBit / 2
	preamble = 8 * perBit
	longest  = preamble + 8*long*perBit
	block    = RateHz / 100
)

// recently is how long an aircraft stays in the live list.
const recently = time.Minute

// Decoder is one session. It is an io.Writer for samples as a HackRF sends them: signed
// bytes, I and Q in turn.
type Decoder struct {
	now   func() time.Time
	frame func(evidence.Spectrum)
	view  *demod.View
	all   tracker
	rest  []byte    // Bytes that do not fill a block yet.
	power []float32 // Of each sample, from the first that could still start a message.
	sums  []float32 // Of a pulse's length, from each of them.
	total int64
}

// New returns a decoder that gives a spectrum to frame ten times a second.
func New(now func() time.Time, frame func(evidence.Spectrum)) *Decoder {
	return &Decoder{now: now, frame: frame, view: demod.NewView(FrequencyHz)}
}

// CenterHz is where to tune.
func CenterHz() int64 { return demod.CenterHz(FrequencyHz) }

// Write takes any number of bytes.
func (d *Decoder) Write(p []byte) (int, error) {
	n := len(p)
	if len(d.rest) > 0 {
		fill := min(2*block-len(d.rest), len(p))
		d.rest = append(d.rest, p[:fill]...)
		p = p[fill:]
		if len(d.rest) < 2*block {
			return n, nil
		}
		d.samples(d.rest)
		d.rest = d.rest[:0]
	}
	for ; len(p) >= 2*block; p = p[2*block:] {
		d.samples(p[:2*block])
	}
	d.rest = append(d.rest, p...)
	return n, nil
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

// Recent returns what was read, with only the aircraft that are still heard.
func (d *Decoder) Recent(now time.Time) evidence.Decoded { return d.all.decoded(now.Add(-recently)) }

// Spectrum returns the mean over the whole session.
func (d *Decoder) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }

func (d *Decoder) samples(iq []byte) {
	if s, ok := d.view.Add(iq); ok {
		d.frame(s)
	}
	d.total += int64(len(iq) / 2)
	// The mean is the receiver's own signal, and not an aircraft's.
	var sumI, sumQ int64
	for k := 0; k < len(iq); k += 2 {
		sumI += int64(int8(iq[k]))   //nolint:gosec // They are signed bytes.
		sumQ += int64(int8(iq[k+1])) //nolint:gosec // They are signed bytes.
	}
	n := float32(len(iq) / 2)
	offI, offQ := float32(sumI)/n, float32(sumQ)/n
	for k := 0; k < len(iq); k += 2 {
		i, q := float32(int8(iq[k]))-offI, float32(int8(iq[k+1]))-offQ //nolint:gosec // They are signed bytes.
		d.power = append(d.power, i*i+q*q)
	}
	d.sums = d.sums[:0]
	for k := range len(d.power) - pulse + 1 {
		p := d.power[k:]
		d.sums = append(d.sums, p[0]+p[1]+p[2]+p[3])
	}
	at := 0
	for at+longest <= len(d.power) {
		at += d.look(d.sums[at : at+longest-pulse+1])
	}
	d.power = slices.Delete(d.power, 0, at)
}

// look reads the message that starts at the first sample, if one does, and returns how many
// samples to go on by.
func (d *Decoder) look(s []float32) int {
	// Pulses at 0, 1, 3.5 and 4.5 µs, and silence between and after them.
	a, b, c, e := s[0], s[2*pulse], s[7*pulse], s[9*pulse]
	on := a + b + c + e
	if s[pulse] >= a || s[3*pulse] >= b || s[8*pulse] >= c || s[10*pulse] >= e {
		return 1
	}
	off := s[pulse] + s[3*pulse] + s[4*pulse] + s[5*pulse] + s[6*pulse] + s[8*pulse] + s[10*pulse] + s[11*pulse] + s[12*pulse] + s[13*pulse]
	if on/4 < 2*off/10 {
		return 1
	}
	var m [long]byte
	want := long
	for i := 0; i < want; i++ {
		for bit := range 8 {
			first := s[preamble+(8*i+bit)*perBit:]
			m[i] <<= 1
			if first[0] > first[pulse] {
				m[i] |= 1
			}
		}
		if i == 0 {
			if want = length(m[0]); want == 0 {
				return 1
			}
		}
	}
	if !sound(m[:want]) {
		return 1
	}
	const fullScale = 128 * 128
	d.all.hear(m[:want], d.now(), 10*math.Log10(float64(on)/(4*pulse*fullScale)))
	return preamble + 8*want*perBit
}
