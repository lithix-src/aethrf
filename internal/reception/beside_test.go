package reception

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

func TestChannelsSideBySide(t *testing.T) {
	for _, c := range []struct {
		have   []int64
		one    int64
		center int64 // 0 if they do not fit.
	}{
		{[]int64{539_000_000}, 545_000_000, 542_000_000},
		{[]int64{539_000_000, 539_000_000}, 533_000_000, 536_000_000}, // Two programs of the first.
		{[]int64{539_000_000}, 539_000_000, 0},                        // It fits as it is.
		{[]int64{539_000_000}, 551_000_000, 0},
		{[]int64{539_000_000, 545_000_000}, 551_000_000, 0},
		{[]int64{69_000_000}, 79_000_000, 0},   // Channels 4 and 5 have something else between them,
		{[]int64{85_000_000}, 177_000_000, 0},  // and so have 6 and 7,
		{[]int64{213_000_000}, 473_000_000, 0}, // and 13 and 14.
		{[]int64{94_900_000}, 100_900_000, 0},
		{nil, 539_000_000, 0},
	} {
		var have []Broadcast
		for _, hz := range c.have {
			have = append(have, at(t, hz))
		}
		p, ok := Beside(radios.HackRF, have, at(t, c.one))
		if ok != (c.center != 0) || p.CenterHz != c.center {
			t.Errorf("%v and %d: %+v, %v", c.have, c.one, p, ok)
			continue
		}
		if !ok {
			continue
		}
		if p.FromHz != c.center-6_000_000 || p.ToHz != c.center+6_000_000 || p.Fits(have[0]) != "" || p.Fits(at(t, c.one)) != "" ||
			p.Fits(at(t, c.center+9_000_000)) != TooFarApart || p.Fits(at(t, 94_900_000)) != TooFarApart {
			t.Errorf("%v and %d: the piece %+v", c.have, c.one, p)
		}
	}
	if _, ok := Beside(radios.RTLSDR, []Broadcast{at(t, 539_000_000)}, at(t, 545_000_000)); ok {
		t.Error("an RTL-SDR takes in two channels")
	}
}

func TestPlanMovesARadioOnlyAsTheLastResort(t *testing.T) {
	tv := []profile.Class{profile.BroadcastTV}
	piece := Around(radios.HackRF, at(t, 539_000_000))
	busy := Radio{ID: "main", Kind: radios.HackRF, Classes: tv, Busy: true, On: &piece, Left: time.Hour, Receives: []Broadcast{at(t, 539_000_000)}, Moves: true}
	free := Radio{ID: "attic", Kind: radios.HackRF, Classes: tv, Moves: true}
	wanted := []int64{545_000_000, 547_000_000}
	if got := Plan([]Radio{busy, free}, wanted, nil, 8); got[0].RadioID != "attic" || got[0].MakeRoom || got[1].RadioID != "attic" || got[1].MakeRoom {
		t.Errorf("with a free radio: %+v", got)
	}
	// The second program needs no second move.
	if got := Plan([]Radio{busy}, wanted, nil, 8); got[0].RadioID != "main" || !got[0].Joins || !got[0].MakeRoom || got[1].Reason != "" || got[1].MakeRoom {
		t.Errorf("with one that receives: %+v", got)
	}
	for name, change := range map[string]func(*Radio){
		"not theirs":    func(r *Radio) { r.Moves = false },
		"it ends soon":  func(r *Radio) { r.Left = time.Second },
		"another gain":  func(r *Radio) { r.Gains.LNAGainDB = 40 },
		"already wider": func(r *Radio) { r.Receives = append(r.Receives, at(t, 533_000_000)) },
	} {
		r := busy
		r.Receives = append([]Broadcast(nil), busy.Receives...)
		change(&r)
		if got := Plan([]Radio{r}, wanted[:1], &profile.Gains{}, 8); got[0].Reason != TooFarApart {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
