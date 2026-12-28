package demod

import (
	"math"
	"testing"

	"github.com/lithix-src/aetherrf/internal/rds"
	"github.com/lithix-src/aetherrf/internal/rds/rdstest"
)

// The whole way from the samples of a HackRF to a name, beside music and a strong neighbor.
func TestStationTextComesThrough(t *testing.T) {
	if wideHz != rds.RateHz {
		t.Fatal("the decoder expects another rate")
	}
	const hz = 98_500_000
	var groups [][4]uint16
	for range 8 {
		groups = append(groups, rdstest.Name(0x1CF5, 10, "KEXP-FM")...)
	}
	wave := rdstest.Wave(groups)
	h := &heard{}
	receive(float64(CenterHz(hz)), 0.02, 2.05, New(hz, h),
		station{hz, 0.3, 75_000, func(t float64) float64 {
			v, _ := wave(t)
			return 0.7*math.Sin(2*math.Pi*1000*t) + 0.1*math.Sin(2*math.Pi*19_000*t) + 0.04*v
		}},
		station{hz + 400_000, 0.3, 75_000, tone(3000)})
	if got := h.said[len(h.said)-1]; got.Name != "KEXP-FM" || got.CallSign != "KEXP" || got.ProgramType != "Country" {
		t.Errorf("%+v", got)
	}
}

func TestWeatherRadioHasNoText(t *testing.T) {
	h := &heard{}
	receive(float64(CenterHz(162_550_000)), 0.02, 1.1, New(162_550_000, h), station{162_550_000, 0.1, 3_000, tone(800)})
	if len(h.said) != 0 {
		t.Errorf("%+v", h.said)
	}
}
