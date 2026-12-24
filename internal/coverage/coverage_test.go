package coverage

import (
	"math/rand/v2"
	"testing"
)

var order = []State{Observed, HardwareFault, ReceiverUnavailable, StationOffline, Idle, NoRecord}

func rank(s State) int {
	for i, o := range order {
		if o == s {
			return i
		}
	}
	return -1
}

// Compares Tile with a brute-force answer for every millisecond.
func TestTileMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		var spans []Span
		for range rng.IntN(8) {
			from := rng.Int64N(60) - 10
			spans = append(spans, Span{State: order[rng.IntN(5)], From: from, To: from + rng.Int64N(25)})
		}
		got := Tile(0, 40, spans)
		at := int64(0)
		for i, s := range got {
			if s.From != at || s.To <= s.From {
				t.Fatalf("segment %d of %+v is not adjacent", i, got)
			}
			if i > 0 && got[i-1].State == s.State {
				t.Fatalf("segments %d and %d of %+v should be merged", i-1, i, got)
			}
			at = s.To
			for ms := s.From; ms < s.To; ms++ {
				want := NoRecord
				for _, in := range spans {
					if in.From <= ms && ms < in.To && rank(in.State) < rank(want) {
						want = in.State
					}
				}
				if s.State != want {
					t.Fatalf("at %d: got %s, want %s\nspans %+v", ms, s.State, want, spans)
				}
			}
		}
		if at != 40 {
			t.Fatalf("ends at %d: %+v", at, got)
		}
	}
}

func TestTileKeepsDifferentReasonsApart(t *testing.T) {
	got := Tile(0, 20, []Span{
		{State: HardwareFault, Reason: "a", From: 0, To: 10},
		{State: HardwareFault, Reason: "b", From: 10, To: 20},
	})
	if len(got) != 2 || got[0].Reason != "a" || got[1].Reason != "b" {
		t.Fatalf("%+v", got)
	}
}
