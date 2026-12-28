package demod

import (
	"testing"

	"github.com/lithix-src/aetherrf/internal/same"
	"github.com/lithix-src/aetherrf/internal/same/sametest"
)

// The whole way from the samples of a HackRF to a message, from a weak station beside a strong one.
func TestAWarningComesThrough(t *testing.T) {
	if audioHz != same.RateHz {
		t.Fatal("the decoder expects another rate")
	}
	const hz = 162_550_000
	s := (&sametest.Sound{RateHz: audioHz}).Silence(0.3).Burst(sametest.Test).Silence(1).Burst(sametest.Test).Silence(0.2)
	h := &heard{}
	receive(float64(CenterHz(hz)), 0.02, float64(len(s.PCM))/audioHz, New(hz, h),
		station{hz, 0.01, 4_000, func(t float64) float64 { return 2 * float64(s.PCM[min(len(s.PCM)-1, int(t*audioHz))]) }},
		station{hz + 50_000, 0.3, 3_000, tone(700)})
	if h.listened == 0 || len(h.alerts) == 0 {
		t.Fatalf("nothing was heard in %d reports", h.listened)
	}
	if a := h.alerts[len(h.alerts)-1]; a.Header != sametest.Test || a.Copies != 2 || !a.Confirmed {
		t.Errorf("%+v", a)
	}
}

func TestMusicIsNotSearchedForWarnings(t *testing.T) {
	h := &heard{}
	receive(float64(CenterHz(98_500_000)), 0.02, 1.1, New(98_500_000, h), station{98_500_000, 0.3, 75_000, stereo(tone(800))})
	if h.listened != 0 {
		t.Errorf("listened %d times", h.listened)
	}
}
