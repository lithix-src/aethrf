package changes

import (
	"slices"
	"testing"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/signals"
)

type tx struct {
	mhz float64
	db  int
}

// scan makes 100 kHz bins at -80 dB with carriers in them.
func scan(startMHz, stopMHz int64, on ...tx) Reading {
	s := evidence.Spectrum{StartHz: startMHz * 1e6, BinWidthHz: 1e5, OffsetDB: -120, ScaleDB: 1, Data: make([]byte, (stopMHz-startMHz)*10)}
	for i := range s.Data {
		s.Data[i] = 40
	}
	for _, c := range on {
		s.Data[int((c.mhz*1e6-float64(s.StartHz))/1e5)] = byte(120 + c.db)
	}
	return Reading{Spectrum: s, Signals: signals.Find(s, 1), Gains: profile.Gains{LNAGainDB: 16, VGAGainDB: 20}, Sweeps: 1}
}

func fm(on ...tx) Reading { return scan(88, 108, on...) }

func repeat(n int, r Reading) []Reading {
	return slices.Repeat([]Reading{r}, n)
}

func only(t *testing.T, r Report) Change {
	t.Helper()
	if len(r.Changes) != 1 {
		t.Fatalf("%d changes: %+v", len(r.Changes), r.Changes)
	}
	return r.Changes[0]
}

var a, b, c, d, e = tx{90.15, -40}, tx{94.95, -50}, tx{98.55, -45}, tx{101.15, -45}, tx{105.95, -50}

func TestNothingChanged(t *testing.T) {
	r := WithUsual(fm(a, b), repeat(20, fm(a, tx{94.95, -47})))
	if len(r.Changes) != 0 || r.Unchanged != 2 {
		t.Errorf("%+v", r)
	}
}

func TestANewSteadySignalIsUnexplained(t *testing.T) {
	// It has been there for the last three scans already.
	history := append(repeat(20, fm(a, b)), repeat(3, fm(a, b, c))...)
	got := only(t, WithUsual(fm(a, b, c), history))
	if got.Subject != Signal || got.Kind != Appeared || got.Explained || got.Reason != NeverSeenBefore || got.ChangeDB != 35 || got.Since != 20 || got.SeenIn != 3 {
		t.Errorf("%+v", got)
	}
}

func TestASteadySignalThatIsGoneIsUnexplained(t *testing.T) {
	got := only(t, WithUsual(fm(a, b), repeat(20, fm(a, b, c))))
	if got.Kind != Disappeared || got.Explained || got.Reason != UsuallyThere || got.Since != 20 || got.Hz != 98_550_000 {
		t.Errorf("%+v", got)
	}
}

func TestASignalThatComesAndGoesIsExplained(t *testing.T) {
	var history []Reading
	for range 4 {
		history = append(append(history, repeat(4, fm(a, b))...), fm(a, b, c))
	}
	history = append(history, fm(a, b))
	if got := only(t, WithUsual(fm(a, b, c), history)); !got.Explained || got.Reason != ComesAndGoes || got.SeenIn != 4 {
		t.Errorf("%+v", got)
	}
}

func TestABandOfBursts(t *testing.T) {
	quiet, burst := scan(430, 440), scan(430, 440, tx{433.95, -50})
	if got := only(t, WithUsual(burst, repeat(20, quiet))); !got.Explained || got.Reason != NormalForBand {
		t.Errorf("a burst: %+v", got)
	}
	// Bursts that never end are not what the band is for.
	if got := only(t, WithUsual(burst, append(repeat(20, quiet), repeat(4, burst)...))); got.Explained || got.Reason != StaysOn {
		t.Errorf("a burst that stays: %+v", got)
	}
}

func TestAnUnusualLevel(t *testing.T) {
	louder := tx{94.95, -38}
	if got := only(t, WithUsual(fm(a, louder), repeat(20, fm(a, b)))); got.Kind != Stronger || got.Explained || got.Reason != UnusualLevel || got.BeforeDB != -50 {
		t.Errorf("%+v", got)
	}
	// It has varied that much before.
	history := append(repeat(8, fm(a, b)), repeat(8, fm(a, louder))...)
	if r := WithUsual(fm(a, louder), history); len(r.Changes) != 0 {
		t.Errorf("%+v", r.Changes)
	}
}

func TestEverythingAtOnce(t *testing.T) {
	weak := func(in ...tx) (out []tx) {
		for _, x := range in {
			out = append(out, tx{x.mhz, x.db - 15})
		}
		return out
	}
	r := WithUsual(fm(weak(a, b, c, d, e)...), repeat(20, fm(a, b, c, d, e)))
	if len(r.Changes) != 6 || r.Changes[0].Subject != AllSignals || r.Changes[0].Explained || r.Changes[0].Reason != MostSignalsChanged || r.Changes[0].ChangeDB != -15 {
		t.Fatalf("%+v", r.Changes)
	}
	for _, got := range r.Changes[1:] {
		if !got.Explained || got.Reason != AllSignalsChanged {
			t.Errorf("%+v", got)
		}
	}
}

func TestBackground(t *testing.T) {
	noisy := fm(a)
	for i, v := range noisy.Spectrum.Data {
		noisy.Spectrum.Data[i] = max(v, 50)
	}
	got := only(t, WithUsual(noisy, repeat(20, fm(a))))
	if got.Subject != Background || got.Kind != Stronger || got.Explained || got.Reason != BackgroundChanged || got.ChangeDB != 10 {
		t.Errorf("%+v", got)
	}
}

func TestOneBaselineWithOtherSettings(t *testing.T) {
	loud := fm(tx{90.15, -24}, tx{94.95, -34})
	loud.Gains.LNAGainDB = 32
	r := With(loud, fm(a, b), nil)
	if len(r.Changes) != 2 {
		t.Fatalf("%+v", r.Changes)
	}
	for _, got := range r.Changes {
		if !got.Explained || got.Reason != GainMismatch {
			t.Errorf("%+v", got)
		}
	}
	// 16 dB more gain does not explain 35 dB.
	odd := fm(tx{90.15, -5}, tx{94.95, -34})
	odd.Gains.LNAGainDB = 32
	if got := With(odd, fm(a, b), nil).Changes[0]; got.Explained || got.Reason != UnusualLevel || got.Hz != 90_150_000 {
		t.Errorf("%+v", got)
	}

	wide := fm(a, b)
	wide.Spectrum.BinWidthHz, wide.Spectrum.Data = 2e5, make([]byte, 100)
	for i := range wide.Spectrum.Data {
		wide.Spectrum.Data[i] = 40
	}
	wide.Spectrum.Data[10], wide.Spectrum.Data[34] = 72, 80
	wide.Signals = signals.Find(wide.Spectrum, 1)
	if got := only(t, With(wide, fm(a, b), nil)); !got.Explained || got.Reason != BinWidthMismatch {
		t.Errorf("%+v", got)
	}
}
