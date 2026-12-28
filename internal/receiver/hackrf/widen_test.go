package hackrf

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/lithix-src/aetherrf/internal/demod"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/rds/rdstest"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/spectrum"
)

type kept struct{ iq []byte }

func (k *kept) Write(p []byte) (int, error)                       { k.iq = append(k.iq, p...); return len(p), nil }
func (k *kept) Seconds() float64                                  { return float64(len(k.iq)) / 2 / 8e6 }
func (k *kept) Flush()                                            {}
func (k *kept) Spectrum() (*evidence.Summary, *evidence.Spectrum) { return nil, nil }

// stickTone is what an RTL-SDR sends for a carrier at this distance from its center.
func stickTone(hz, amplitude float64, samples int) []byte {
	out := make([]byte, 0, 2*samples)
	for n := range samples {
		sin, cos := math.Sincos(2 * math.Pi * hz * float64(n) / spectrum.TunerRateHz)
		out = append(out, byte(math.Round(127.5+amplitude*cos)), byte(math.Round(127.5+amplitude*sin)))
	}
	return out
}

// level is how strong a carrier is in samples of 8 MHz, in dB over amplitude 1.
func level(iq []byte, hz float64) float64 {
	var sum complex128
	for n := 0; n < len(iq)/2; n++ {
		v := complex(float64(int8(iq[2*n])), float64(int8(iq[2*n+1])))
		sum += v * cmplx.Exp(complex(0, -2*math.Pi*hz*float64(n)/8e6))
	}
	return 20 * math.Log10(cmplx.Abs(sum)/float64(len(iq)/2)+1e-9)
}

func TestWiden_KeepsEachSignalAtItsPlaceAndMakesNoOther(t *testing.T) {
	const amplitude, samples = 80.0, 48_000 // 20 ms.
	want := 20 * math.Log10(amplitude)
	for _, up := range []float64{0, 300_000} {
		for _, hz := range []float64{-900_000, -250_000, 50_000, 600_000, 900_000} {
			k := &kept{}
			w := newWiden(k, int(up))
			iq := stickTone(hz, amplitude, samples)
			for from, size := 0, 1; from < len(iq); from, size = from+size, size*3%7919 { // Pieces of any length.
				if _, err := w.Write(iq[from:min(len(iq), from+size)]); err != nil {
					t.Fatal(err)
				}
			}
			if n := len(k.iq) / 2; n < samples*10/3-60 || n > samples*10/3 {
				t.Fatalf("%d samples became %d", samples, n)
			}
			body := k.iq[2000:]
			body = body[:len(body)/160000*160000]
			if db := level(body, hz+up); math.Abs(db-want) > 0.5 {
				t.Errorf("a carrier at %.0f Hz, moved by %.0f, has %.1f dB instead of %.1f", hz, up, db, want)
			}
			for _, image := range []float64{-2.4e6, 2.4e6} {
				if db := level(body, hz+up+image); db > want-45 {
					t.Errorf("a carrier at %.0f Hz also appears at %.0f, only %.1f dB weaker", hz, hz+image, want-db)
				}
			}
		}
	}
}

func BenchmarkWidenOneSecond(b *testing.B) {
	iq := stickTone(1e5, 50, spectrum.TunerRateHz)
	for range b.N {
		k := &kept{iq: make([]byte, 0, 17e6)}
		_, _ = newWiden(k, 300_000).Write(iq)
	}
}

type told struct {
	receiver.Stream
	said evidence.Said
}

func (s *told) Said(t evidence.Said)         { s.said = t }
func (s *told) Spectrum(evidence.Spectrum)   {}
func (s *told) Audio([]int16)                {}
func (s *told) Reception(evidence.Reception) {}

// What a station says about itself is a faint part of its signal, and has to survive.
func TestWiden_KeepsStationText(t *testing.T) {
	var groups [][4]uint16
	for range 8 {
		groups = append(groups, rdstest.Name(0x1CF5, 10, "KEXP-FM")...)
	}
	const rate = 2_400_000
	wave, phase, iq := rdstest.Wave(groups), 0.0, []byte(nil)
	for n := range int(2.05 * rate) {
		at := float64(n) / rate
		v, _ := wave(at)
		phase += 2 * math.Pi * (300_000 + 75_000*(0.7*math.Sin(2*math.Pi*1000*at)+0.1*math.Sin(2*math.Pi*19_000*at)+0.04*v)) / rate
		iq = append(iq, byte(127.5+60*math.Cos(phase)), byte(127.5+60*math.Sin(phase)))
	}
	got := &told{}
	if _, err := newWiden(demod.New(98_500_000, got), 0).Write(iq); err != nil {
		t.Fatal(err)
	}
	if got.said.Name != "KEXP-FM" || got.said.CallSign != "KEXP" {
		t.Errorf("%+v", got.said)
	}
}
