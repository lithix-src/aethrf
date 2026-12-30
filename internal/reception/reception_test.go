package reception

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

func at(t *testing.T, hz int64) Broadcast {
	t.Helper()
	b, ok := At(hz)
	if !ok {
		t.Fatalf("%d is no broadcast", hz)
	}
	return b
}

func TestWhatFitsBesideTheFirst(t *testing.T) {
	for _, c := range []struct {
		kind       radios.Kind
		first, one int64
		want       Reason
	}{
		{radios.HackRF, 94_900_000, 94_900_000, ""}, // Two people can hear the same one.
		{radios.HackRF, 94_900_000, 97_300_000, ""},
		{radios.HackRF, 94_900_000, 97_500_000, TooFarApart},
		{radios.HackRF, 94_900_000, 91_900_000, ""},
		{radios.HackRF, 94_900_000, 91_700_000, TooFarApart},
		{radios.HackRF, 94_900_000, 94_500_000, ReceiverLine},
		{radios.HackRF, 94_900_000, 94_700_000, ReceiverLine},
		{radios.HackRF, 94_900_000, 162_550_000, TooFarApart},
		{radios.HackRF, 162_550_000, 162_400_000, ""},
		{radios.HackRF, 162_400_000, 162_550_000, ""},
		{radios.RTLSDR, 94_900_000, 95_300_000, ""},
		{radios.RTLSDR, 94_900_000, 95_500_000, TooFarApart},
		{radios.RTLTCP, 94_900_000, 95_300_000, ""},
		{radios.RTLTCP, 94_900_000, 95_500_000, TooFarApart},
		{radios.HackRF, 539_000_000, 541_000_000, ""},
		{radios.HackRF, 539_000_000, 545_000_000, TooFarApart},
		{radios.HackRF, 539_000_000, 533_000_000, TooFarApart},
	} {
		if got := Around(c.kind, at(t, c.first)).Fits(at(t, c.one)); got != c.want {
			t.Errorf("%s with %d, and %d: %q, want %q", c.kind, c.first, c.one, got, c.want)
		}
	}
	for _, hz := range []int64{121_500_000, 162_000_000, 94_950_000, 460_000_000, 0} {
		if _, ok := At(hz); ok {
			t.Errorf("%d is no public broadcast", hz)
		}
	}
}

func TestPlan(t *testing.T) {
	sound, tv := profile.BroadcastAudio, profile.BroadcastTV
	hack := Radio{ID: "main", Kind: radios.HackRF, Classes: []profile.Class{sound, tv}}
	stick := Radio{ID: "stick", Kind: radios.RTLSDR, Classes: []profile.Class{sound}}
	// Television needs the HackRF, although two stations would fit there and only one more in the other.
	got := Plan([]Radio{hack, stick}, []int64{94_900_000, 95_300_000, 539_000_000}, nil, 8)
	if got[0].RadioID != "stick" || got[1].RadioID != "stick" || got[2].RadioID != "main" || got[2].Reason != "" {
		t.Errorf("with two radios: %+v", got)
	}
	got = Plan([]Radio{hack}, []int64{94_900_000, 95_300_000, 95_700_000}, nil, 2)
	if got[0].Order != 1 || got[0].Joins || got[1].Order != 2 || !got[1].Joins || got[2].Reason != NoDecoder {
		t.Errorf("with room for two: %+v", got)
	}
	busy := hack
	busy.Busy = true
	if got = Plan([]Radio{busy}, []int64{94_900_000}, nil, 8); got[0].Reason != Busy {
		t.Errorf("while it scans: %+v", got)
	}
	piece := Around(radios.HackRF, at(t, 94_900_000))
	busy.On, busy.Left, busy.Gains = &piece, time.Hour, profile.Gains{LNAGainDB: 16}
	if got = Plan([]Radio{busy, stick}, []int64{95_300_000, 101_100_000, 105_100_000}, &profile.Gains{LNAGainDB: 16}, 8); got[0].RadioID != "main" || !got[0].Joins ||
		got[1].RadioID != "stick" || got[1].Joins || got[2].Reason != TooFarApart {
		t.Errorf("while it plays: %+v", got)
	}
}
