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
	rest  []byte      // Bytes that do not fill a block yet.
	moved []complex64 // Samples with the aircraft at zero, from the first that could still start a message.
	turn  int         // Where in turns the next sample is.
	// How strong each sample is with the next few, as long as a pulse. Added up as waves, noise
	// and echoes cancel, but so does an aircraft that is far off its frequency. Power does not.
	waves, power []float32
	total        int64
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
		cos, sin := real(turns[d.turn]), imag(turns[d.turn])
		if d.turn++; d.turn == len(turns) {
			d.turn = 0
		}
		d.moved = append(d.moved, complex(i*cos-q*sin, i*sin+q*cos))
	}
	sums := max(0, len(d.moved)-pulse+1)
	d.waves, d.power = slices.Grow(d.waves[:0], sums)[:sums], slices.Grow(d.power[:0], sums)[:sums]
	for k := range d.waves {
		p := d.moved[k : k+pulse : k+pulse]
		i0, i1, i2, i3 := real(p[0]), real(p[1]), real(p[2]), real(p[3])
		q0, q1, q2, q3 := imag(p[0]), imag(p[1]), imag(p[2]), imag(p[3])
		i, q := i0+i1+i2+i3, q0+q1+q2+q3
		d.waves[k] = (i*i + q*q) / pulse
		d.power[k] = i0*i0 + i1*i1 + i2*i2 + i3*i3 + q0*q0 + q1*q1 + q2*q2 + q3*q3
	}
	at := 0
	for at+longest <= len(d.moved) {
		to := at + longest - pulse + 1
		var m []byte
		ok := false
		if w := d.waves[at:to]; w[0] > w[pulse] { // Most places end here, without a call.
			m, ok = look(w)
		}
		if w := d.power[at:to]; !ok && w[0] > w[pulse] {
			m, ok = look(w)
		}
		if !ok {
			at++
			continue
		}
		on := d.power[at] + d.power[at+2*pulse] + d.power[at+7*pulse] + d.power[at+9*pulse]
		const fullScale = 128 * 128
		d.all.hear(m, d.now(), 10*math.Log10(float64(on)/(4*pulse*fullScale)))
		at += preamble + 8*len(m)*perBit
	}
	d.moved = slices.Delete(d.moved, 0, at)
}

// look reads the message that starts at the first of the pulse sums, if one does.
func look(s []float32) (message []byte, ok bool) {
	// Pulses at 0, 1, 3.5 and 4.5 µs, and silence between and after them.
	_ = s[longest-pulse]
	a, b, c, e := s[0], s[2*pulse], s[7*pulse], s[9*pulse]
	if s[pulse] >= a || s[3*pulse] >= b || s[8*pulse] >= c || s[10*pulse] >= e {
		return nil, false
	}
	off := s[pulse] + s[3*pulse] + s[4*pulse] + s[5*pulse] + s[6*pulse] + s[8*pulse] + s[10*pulse] + s[11*pulse] + s[12*pulse] + s[13*pulse]
	if (a+b+c+e)/4 < 2*off/10 {
		return nil, false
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
				return nil, false
			}
		}
	}
	return m[:want], sound(m[:want])
}

// turns moves the aircraft from beside the center to zero.
var turns = func() (out [RateHz / 100_000]complex64) {
	for k := range out {
		sin, cos := math.Sincos(-2 * math.Pi * float64(FrequencyHz-CenterHz()) * float64(k) / RateHz)
		out[k] = complex(float32(cos), float32(sin))
	}
	return out
}()
