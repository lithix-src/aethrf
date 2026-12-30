package demod

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

type heard struct {
	pcm       []int16
	spectra   []evidence.Spectrum
	reception []evidence.Reception
	said      []evidence.Said
	alerts    []evidence.HeardAlert
	listened  int
}

func (h *heard) Spectrum(s evidence.Spectrum)   { h.spectra = append(h.spectra, s) }
func (h *heard) Audio(pcm []int16)              { h.pcm = append(h.pcm, pcm...) }
func (h *heard) Reception(r evidence.Reception) { h.reception = append(h.reception, r) }
func (h *heard) Said(s evidence.Said)           { h.said = append(h.said, s) }
func (h *heard) Alerts(a []evidence.HeardAlert) {
	h.alerts, h.listened = append(h.alerts, a...), h.listened+1
}
func (h *heard) last() (r evidence.Reception) { return h.reception[len(h.reception)-1] }
func tone(hz float64) func(t float64) float64 {
	return func(t float64) float64 { return math.Sin(2 * math.Pi * hz * t) }
}
func silence(float64) float64 { return 0 }
func stereo(s func(float64) float64) func(float64) float64 {
	return func(t float64) float64 { return 0.8*s(t) + 0.1*math.Sin(2*math.Pi*19_000*t) }
}

// station is a transmitter: where, how strong, and what modulates it.
type station struct {
	hz, level, deviation float64
	audio                func(t float64) float64
}

// receive makes the samples that a HackRF tuned to center would send, with its false signal
// in the middle, and passes them on in odd pieces.
func receive(centerHz, noise, seconds float64, d *Demod, on ...station) {
	rng := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // Test data.
	phase := make([]float64, len(on))
	iq := make([]byte, 0, 1<<16)
	for n := range int(seconds * RateHz) {
		i, q := 0.1+noise*rng.NormFloat64(), 0.05+noise*rng.NormFloat64()
		for k, s := range on {
			phase[k] += 2 * math.Pi * (s.hz - centerHz + s.deviation*s.audio(float64(n)/RateHz)) / RateHz
			sin, cos := math.Sincos(phase[k])
			i, q = i+s.level*cos, q+s.level*sin
		}
		iq = append(iq, byte(int8(max(-128, min(127, math.Round(128*i))))), byte(int8(max(-128, min(127, math.Round(128*q))))))
		if len(iq) == 65_534 {
			_, _ = d.Write(iq[:32_001])
			_, _ = d.Write(iq[32_001:])
			iq = iq[:0]
		}
	}
	_, _ = d.Write(iq)
	d.Flush()
}

// strength is the level of one tone in the second half of the sound, 1 being full scale.
func strength(pcm []int16, hz float64) float64 {
	pcm = pcm[len(pcm)/2:]
	var c, s float64
	for n, v := range pcm {
		sin, cos := math.Sincos(2 * math.Pi * hz * float64(n) / audioHz)
		c, s = c+float64(v)*cos, s+float64(v)*sin
	}
	return 2 * math.Hypot(c, s) / float64(len(pcm)) / 32768
}

func TestFMBroadcast(t *testing.T) {
	const hz = 98_500_000
	h := &heard{}
	d := New(hz, h)
	receive(float64(CenterHz(hz)), 0.02, 1.2, d,
		station{hz, 0.3, 75_000, stereo(tone(1000))},
		station{hz + 400_000, 0.3, 75_000, tone(3000)}, // The next station, just as strong.
		station{hz - 600_000, 0.3, 75_000, tone(5000)}) // And one below the center.
	if want := 1.2 * audioHz; math.Abs(float64(len(h.pcm))-want) > 700 || math.Abs(d.Seconds()-1.2) > 0.03 {
		t.Errorf("%d samples of sound, want about %.0f", len(h.pcm), want)
	}
	if got := strength(h.pcm, 1000); got < 0.4 || got > 0.75 {
		t.Errorf("the tone has strength %.3f", got)
	}
	for _, other := range []float64{2000, 3000, 5000, 13_000} { // 13 kHz is where the pilot would fold to.
		if got := strength(h.pcm, other); got > 0.01 {
			t.Errorf("%v Hz has strength %.3f, but nobody sends it", other, got)
		}
	}
	if r := h.last(); !r.Heard || !r.StereoPilot || r.SNRDB < 20 {
		t.Errorf("reception %+v", r)
	}
}

func TestMonoStationHasNoPilot(t *testing.T) {
	h := &heard{}
	receive(float64(CenterHz(98_500_000)), 0.02, 1.1, New(98_500_000, h), station{98_500_000, 0.3, 60_000, tone(1000)})
	if r := h.last(); !r.Heard || r.StereoPilot {
		t.Errorf("reception %+v", r)
	}
}

func TestStaticIsNotAStation(t *testing.T) {
	for _, hz := range []int64{98_500_000, 162_550_000} {
		h := &heard{}
		receive(float64(CenterHz(hz)), 0.1, 1.1, New(hz, h))
		if r := h.last(); r.Heard || r.StereoPilot || r.SNRDB > 3 {
			t.Errorf("%d: static is reported as %+v", hz, r)
		}
	}
}

func TestSNRIsAboutRight(t *testing.T) {
	// Noise of 0.05 in I and Q over 8 MHz leaves the station's share of the filter: 290 kHz.
	const level, noise = 0.05, 0.05
	want := 10 * math.Log10(level*level/(2*noise*noise*290_000/RateHz))
	h := &heard{}
	receive(float64(CenterHz(98_500_000)), noise, 1.1, New(98_500_000, h), station{98_500_000, level, 30_000, tone(1000)})
	if r := h.last(); math.Abs(r.SNRDB-want) > 2 {
		t.Errorf("%.1f dB, want about %.1f", r.SNRDB, want)
	}
}

func TestWeatherRadio(t *testing.T) {
	const hz = 162_550_000
	h := &heard{}
	receive(float64(CenterHz(hz)), 0.02, 1.2, New(hz, h),
		station{hz, 0.1, 3_000, tone(800)}, station{hz - 25_000, 0.1, 3_000, tone(1500)})
	if got, other := strength(h.pcm, 800), strength(h.pcm, 1500); got < 0.2 || other > got/50 {
		t.Errorf("the tone has strength %.3f, and that of the next channel %.3f", got, other)
	}
	if r := h.last(); !r.Heard || r.StereoPilot {
		t.Errorf("reception %+v", r)
	}
}

func TestSpectrumLeavesOutTheFalseSignal(t *testing.T) {
	const hz = 98_500_000
	h := &heard{}
	d := New(hz, h)
	receive(float64(CenterHz(hz)), 0.005, 0.35, d, station{hz + 1_000_000, 0.3, 0, silence})
	if len(h.spectra) != 3 {
		t.Fatalf("%d frames in 0.35 s", len(h.spectra))
	}
	summary, all := d.Spectrum()
	for _, s := range append(h.spectra, *all) {
		if len(s.Data) != 640 || s.StartHz > 96_005_000 || s.StartHz < 95_990_000 {
			t.Fatalf("%d bins from %d Hz", len(s.Data), s.StartHz)
		}
		db := spectrum.Decode(s.OffsetDB, s.ScaleDB, s.Data)
		missing, center := 0, int((float64(CenterHz(hz))-float64(s.StartHz))/s.BinWidthHz)
		for i, v := range db {
			if math.IsNaN(v) {
				missing++
				if i < center-3 || i > center+3 {
					t.Errorf("bin %d has no data, but the center is at %d", i, center)
				}
			}
		}
		if missing != 5 {
			t.Errorf("%d bins without data", missing)
		}
	}
	if off := summary.PeakHz - (hz + 1_000_000); off < -8000 || off > 8000 || math.Abs(summary.PeakDB-20*math.Log10(0.3)) > 2 {
		t.Errorf("peak %+v", summary)
	}
}

// A Raspberry Pi 4 is about four times slower than a PC, and must keep up as well.
func BenchmarkOneSecond(b *testing.B) {
	for name, hz := range map[string]int64{"FM": 98_500_000, "weather": 162_550_000} {
		b.Run(name, func(b *testing.B) {
			iq := make([]byte, 2*RateHz)
			rng := rand.New(rand.NewPCG(1, 1)) //nolint:gosec // Test data.
			for i := range iq {
				iq[i] = byte(rng.IntN(256))
			}
			d := New(hz, &heard{})
			for b.Loop() {
				_, _ = d.Write(iq)
			}
		})
	}
}
