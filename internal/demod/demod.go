// Package demod turns radio samples into sound, a live spectrum, and a judgment of whether
// there is a station at all. It is pure: samples go in, and results come out.
//
// Samples are tuned a little below the station, because a HackRF has a false signal of its
// own at the center. The station is moved to the center here, and everything else is
// filtered away. No samples are kept.
package demod

import (
	"math"

	"github.com/lithix-src/aetherrf/internal/atsc"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/rds"
	"github.com/lithix-src/aetherrf/internal/same"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

// What the receiver has to be set to.
const (
	RateHz   = 8_000_000
	FilterHz = 6_000_000 // The widest that keeps what lies outside from folding back in.
	offsetHz = 300_000

	firstHz = RateHz / 5  // 1.6 MHz.
	wideHz  = firstHz / 5 // 320 kHz: one FM station. It is also rds.RateHz.
	audioHz = wideHz / 10 // 32 kHz.
)

// CenterHz is where to tune to receive a station.
func CenterHz(stationHz int64) int64 { return stationHz - offsetHz }

// Sink takes the results. Nothing it is given may be kept.
type Sink interface {
	Spectrum(s evidence.Spectrum)
	Audio(pcm []int16)
	Reception(r evidence.Reception)
	Said(s evidence.Said)
	Alerts(news []evidence.HeardAlert)
}

// Demod is one listening session. It is an io.Writer for samples as a HackRF sends them:
// signed bytes, I and Q in turn.
type Demod struct {
	out    Sink
	wide   bool // An FM broadcast, rather than a narrow voice channel.
	odd    []byte
	front  front
	narrow *fir // Only for a voice channel.
	sound  *fir
	text   *rds.Decoder  // Only for an FM broadcast.
	alerts *same.Decoder // Only for a voice channel.

	lastI, lastQ float32
	soft         float32 // The de-emphasis filter's memory.
	quality      quality
	view         *View
	total        int64 // Samples of sound.

	i2, q2, freq, pcm []float32
	flat              []float32 // The sound of a voice channel before it is limited.
	ints              []int16
}

// New prepares to listen to a station, for samples that are tuned to CenterHz of it.
func New(stationHz int64, out Sink) *Demod { return NewAt(stationHz, CenterHz(stationHz), out) }

// NewAt is New for samples that are tuned to centerHz. It may be anywhere within half of FilterHz.
func NewAt(stationHz, centerHz int64, out Sink) *Demod {
	d := &Demod{
		out: out, wide: bands.At(stationHz).Type == bands.FMBroadcast,
		front: newFront(stationHz - centerHz), view: NewViewAt(stationHz, centerHz, RateHz),
	}
	if d.wide {
		// Everything above 17 kHz goes: the pilot tone is at 19, and stereo above it.
		d.sound = lowPass(601, 16_000, wideHz, wideHz/audioHz)
		d.text = rds.New()
	} else {
		d.alerts = same.New()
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
	chI, chQ := d.front.add(iq)
	deviation := float32(75_000.0 / wideHz)
	if !d.wide {
		d.i2, d.q2 = d.narrow.complex(chI, chQ, d.i2[:0], d.q2[:0])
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
	if d.wide {
		d.text.Add(d.freq)
	}
	if r, ok := d.quality.add(chI, chQ, d.freq, d.wide); ok {
		d.out.Reception(r)
		if d.wide {
			d.out.Said(d.text.Said())
		} else {
			d.out.Alerts(nil) // Someone listens for them.
		}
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
	d.flat = d.flat[:0]
	for _, v := range d.pcm {
		d.soft += a * (v - d.soft)
		d.flat = append(d.flat, d.soft)
		d.ints = append(d.ints, int16(32767*max(-1, min(1, gain*d.soft))))
	}
	if !d.wide {
		d.alerts.Add(d.flat)
		if news := d.alerts.Heard(); len(news) > 0 {
			d.out.Alerts(news)
		}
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

// View makes the live spectrum: 5 MHz around the station, or beside it if the filter ends there.
type View struct {
	fft      fft
	window   [points]float64
	buf      []complex128
	all, now *spectrum.Bins
	rate     int
	bins     int
	first    int // The transform's bin that is first in the view. Negative is below the center.
	passed   int // Samples since the last frame.
}

const (
	points    = 1024
	viewHz    = 5_000_000
	perFrame  = 40 // Transforms that a frame averages.
	falseBins = 2  // On either side of the center, where the receiver hears itself.
)

// NewView prepares the spectrum around a station, for RateHz samples that are tuned to CenterHz of it.
func NewView(stationHz int64) *View { return NewViewAt(stationHz, CenterHz(stationHz), RateHz) }

// NewViewAt is NewView for samples that are tuned to centerHz, and for another rate.
func NewViewAt(stationHz, centerHz int64, rate int) *View {
	pointHz := float64(rate) / points
	v := &View{rate: rate, bins: viewHz * points / rate, fft: newFFT(points), buf: make([]complex128, points)}
	for k := range v.window {
		// Divided so that a full-scale carrier is 0 dB.
		v.window[k] = (0.5 - 0.5*math.Cos(2*math.Pi*float64(k)/points)) / (points / 2)
	}
	beside := int64(FilterHz-viewHz) / 2 // How far its middle can lie from the center.
	if rate > atsc.RateHz {
		beside = (atsc.PairFilterHz - viewHz) / 2
	}
	middle := max(-beside, min(beside, stationHz-centerHz))
	v.first = int(math.Round((float64(middle) - viewHz/2) / pointHz))
	start := centerHz + int64(math.Round((float64(v.first)-0.5)*pointHz))
	v.all = spectrum.NewBins(start, pointHz, v.bins)
	v.now = spectrum.NewBins(start, pointHz, v.bins)
	return v
}

// Mean returns the mean over everything so far.
func (v *View) Mean() (*evidence.Summary, *evidence.Spectrum) { return v.all.Pack() }

// Add takes 10 ms of samples. ok is true when that completes a spectrum, ten times a second.
func (v *View) Add(iq []byte) (s evidence.Spectrum, ok bool) {
	n, frameLen := len(iq)/2, v.rate/10
	// A few blocks out of every frame are enough, and cost little.
	for at := 0; at+points <= n; at += frameLen / perFrame {
		for k := range points {
			w := v.window[k] / 128
			v.buf[k] = complex(float64(int8(iq[2*(at+k)]))*w, float64(int8(iq[2*(at+k)+1]))*w) //nolint:gosec // They are signed bytes.
		}
		v.fft.run(v.buf)
		for b := range v.bins {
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
	v.now = spectrum.NewBins(v.now.StartHz, v.now.Width, v.bins)
	if packed == nil {
		return s, false
	}
	return *packed, true
}
