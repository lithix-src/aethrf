// Package demod turns radio samples into sound, a live spectrum, and a judgment of whether
// there is a station at all. It is pure: samples go in, and results come out.
//
// Samples are tuned a little below the station, because a HackRF has a false signal of its
// own at the center. The station is moved to the center here, and everything else is
// filtered away. No samples are kept.
package demod

import (
	"math"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// What the receiver has to be set to.
const (
	RateHz   = 8_000_000
	FilterHz = 6_000_000 // The widest that keeps what lies outside from folding back in.
	offsetHz = 300_000

	firstHz = RateHz / 5       // 1.6 MHz.
	wideHz  = firstHz / 5      // 320 kHz: one FM station.
	audioHz = wideHz / 10      // 32 kHz.
	turn    = RateHz / 100_000 // Samples in which the station turns a whole number of times.
)

// CenterHz is where to tune to receive a station.
func CenterHz(stationHz int64) int64 { return stationHz - offsetHz }

// Sink takes the results. Nothing it is given may be kept.
type Sink interface {
	Spectrum(s evidence.Spectrum)
	Audio(pcm []int16)
	Reception(r evidence.Reception)
}

// Demod is one listening session. It is an io.Writer for samples as a HackRF sends them:
// signed bytes, I and Q in turn.
type Demod struct {
	out    Sink
	wide   bool // An FM broadcast, rather than a narrow voice channel.
	odd    []byte
	at     int // Position in the turn.
	sin    [turn]float32
	cos    [turn]float32
	first  *fir
	second *fir
	narrow *fir // Only for a voice channel.
	sound  *fir

	lastI, lastQ float32
	soft         float32 // The de-emphasis filter's memory.
	quality      quality
	view         *View
	total        int64 // Samples of sound.

	i, q, i2, q2, i3, q3, freq, pcm []float32
	ints                            []int16
}

// New prepares to listen to a station.
func New(stationHz int64, out Sink) *Demod {
	d := &Demod{
		out: out, wide: bands.At(stationHz).Type == bands.FMBroadcast,
		first:  lowPass(31, 400_000, RateHz, RateHz/firstHz),
		second: lowPass(73, 145_000, firstHz, firstHz/wideHz),
		view:   NewView(stationHz),
	}
	for k := range turn {
		s, c := math.Sincos(-2 * math.Pi * offsetHz / RateHz * float64(k))
		d.sin[k], d.cos[k] = float32(s), float32(c)
	}
	if d.wide {
		// Everything above 17 kHz goes: the pilot tone is at 19, and stereo above it.
		d.sound = lowPass(601, 16_000, wideHz, wideHz/audioHz)
	} else {
		d.narrow = lowPass(301, 8_000, wideHz, wideHz/audioHz)
		d.sound = lowPass(101, 3_800, audioHz, 1)
	}
	return d
}

// block is how many samples are worked on at once: 10 ms.
const block = RateHz / 100

// Write takes any number of bytes.
func (d *Demod) Write(p []byte) (int, error) {
	n := len(p)
	if len(d.odd) > 0 && len(p) > 0 {
		p = append(d.odd, p...)
		d.odd = nil
	}
	for len(p) >= 2 {
		m := min(len(p)/2, block)
		d.samples(p[:2*m])
		p = p[2*m:]
	}
	if len(p) == 1 {
		d.odd = []byte{p[0]}
	}
	return n, nil
}

func (d *Demod) samples(iq []byte) {
	if s, ok := d.view.Add(iq); ok {
		d.out.Spectrum(s)
	}
	d.i, d.q = d.i[:0], d.q[:0]
	for k := 0; k < len(iq); k += 2 {
		i, q := float32(int8(iq[k]))/128, float32(int8(iq[k+1]))/128 //nolint:gosec // They are signed bytes.
		s, c := d.sin[d.at], d.cos[d.at]
		d.i, d.q = append(d.i, i*c-q*s), append(d.q, i*s+q*c)
		if d.at++; d.at == turn {
			d.at = 0
		}
	}
	d.i2, d.q2 = d.first.complex(d.i, d.q, d.i2[:0], d.q2[:0])
	d.i3, d.q3 = d.second.complex(d.i2, d.q2, d.i3[:0], d.q3[:0])
	chI, chQ, deviation := d.i3, d.q3, float32(75_000.0/wideHz)
	if !d.wide {
		d.i2, d.q2 = d.narrow.complex(d.i3, d.q3, d.i2[:0], d.q2[:0])
		chI, chQ, deviation = d.i2, d.q2, float32(5_000.0/audioHz)
	}
	d.freq = d.freq[:0]
	for k := range chI {
		i, q := chI[k], chQ[k]
		// The angle between two samples is the frequency.
		re, im := float64(i*d.lastI+q*d.lastQ), float64(q*d.lastI-i*d.lastQ)
		d.freq = append(d.freq, float32(math.Atan2(im, re)/(2*math.Pi))/deviation)
		d.lastI, d.lastQ = i, q
	}
	if r, ok := d.quality.add(chI, chQ, d.freq, d.wide); ok {
		d.out.Reception(r)
	}
	d.pcm = d.sound.real(d.freq, d.pcm[:0])
	d.play()
}

// Broadcasters raise high tones before they transmit. This lowers them again, and the noise
// with them. 75 µs is the rule in the Americas, and 50 µs in Europe.
const (
	softWide   = 75e-6
	softNarrow = 530e-6
)

// packet is how many samples are handed on at once: 50 ms.
const packet = audioHz / 20

func (d *Demod) play() {
	if len(d.pcm) == 0 {
		return
	}
	tau, gain := softWide, float32(0.8)
	if !d.wide {
		tau, gain = softNarrow, 2.5 // De-emphasis takes most of a voice's strength.
	}
	a := float32(1 - math.Exp(-1/(tau*audioHz)))
	for _, v := range d.pcm {
		d.soft += a * (v - d.soft)
		d.ints = append(d.ints, int16(32767*max(-1, min(1, gain*d.soft))))
	}
	if len(d.ints) >= packet {
		d.Flush()
	}
}

// Flush hands on the last bit of sound, when nothing more comes.
func (d *Demod) Flush() {
	if len(d.ints) == 0 {
		return
	}
	d.total += int64(len(d.ints))
	d.out.Audio(d.ints)
	d.ints = d.ints[:0]
}

// Seconds is how much sound there was.
func (d *Demod) Seconds() float64 { return float64(d.total) / audioHz }

// Spectrum returns the mean over the whole session.
func (d *Demod) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return d.view.Mean() }

// View makes the live spectrum: 5 MHz around the station.
type View struct {
	fft      fft
	window   [points]float64
	buf      []complex128
	all, now *spectrum.Bins
	first    int // The transform's bin that is first in the view. Negative is below the center.
	passed   int // Samples since the last frame.
}

const (
	points    = 1024
	pointHz   = RateHz / float64(points)
	viewHz    = 5_000_000
	viewBins  = viewHz * points / RateHz
	frameLen  = RateHz / 10
	perFrame  = 40 // Transforms that a frame averages.
	falseBins = 2  // On either side of the center, where the receiver hears itself.
)

// NewView prepares the spectrum around a station, for samples that are tuned to CenterHz of it.
func NewView(stationHz int64) *View {
	v := &View{fft: newFFT(points), buf: make([]complex128, points)}
	for k := range v.window {
		// Divided so that a full-scale carrier is 0 dB.
		v.window[k] = (0.5 - 0.5*math.Cos(2*math.Pi*float64(k)/points)) / (points / 2)
	}
	v.first = int(math.Round((offsetHz - viewHz/2) / pointHz))
	start := CenterHz(stationHz) + int64(math.Round((float64(v.first)-0.5)*pointHz))
	v.all = spectrum.NewBins(start, pointHz, viewBins)
	v.now = spectrum.NewBins(start, pointHz, viewBins)
	return v
}

// Mean returns the mean over everything so far.
func (v *View) Mean() (*evidence.Summary, *evidence.Spectrum) { return v.all.Pack() }

// Add takes 10 ms of samples. ok is true when that completes a spectrum, ten times a second.
func (v *View) Add(iq []byte) (s evidence.Spectrum, ok bool) {
	n := len(iq) / 2
	// A few blocks out of every frame are enough, and cost little.
	for at := 0; at+points <= n; at += frameLen / perFrame {
		for k := range points {
			w := v.window[k] / 128
			v.buf[k] = complex(float64(int8(iq[2*(at+k)]))*w, float64(int8(iq[2*(at+k)+1]))*w) //nolint:gosec // They are signed bytes.
		}
		v.fft.run(v.buf)
		for b := range viewBins {
			k := v.first + b
			if k >= -falseBins && k <= falseBins {
				continue
			}
			x := v.buf[(k+points)%points]
			db := 10 * math.Log10(real(x)*real(x)+imag(x)*imag(x)+1e-12)
			v.now.Add(b, db)
			v.all.Add(b, db)
		}
	}
	if v.passed += n; v.passed < frameLen {
		return s, false
	}
	v.passed = 0
	_, packed := v.now.Pack()
	v.now = spectrum.NewBins(v.now.StartHz, v.now.Width, viewBins)
	if packed == nil {
		return s, false
	}
	return *packed, true
}
