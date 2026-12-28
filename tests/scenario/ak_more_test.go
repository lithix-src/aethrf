package scenario

import (
	"slices"
	"strings"
	"testing"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AK. After the look of the station, the model can still start what it misses.
func TestAK_TheModelCanScanAfterTheLook(t *testing.T) {
	s := says(uses("start_scan", lookAgain), testkit.ModelSay{Text: "Done."})
	discussing(t, s, func(w *testkit.World) {
		d := askNow(w, w.Owner(), discussPath, looking("Look again", true))
		if got := d.recipes(); !slices.Equal(got, []string{"reception-check", "fm_baseline"}) {
			t.Errorf("%v, tools %v, last %s", got, s.asks()[0].Tools, s.asks()[len(s.asks())-1].Last()[:300])
		}
	})
}

// AK. A question about a record starts with what stands out in it, and where to look closer.
func TestAK_ARecordStartsWithItsSnapshot(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Done [2]."}), func(w *testkit.World) {
		id := w.Observations()[0].ID
		d := askNow(w, w.Owner(), discussPath, map[string]any{"question": "What is in it?", "look": true, "about": map[string]any{"observation_id": id}})
		if len(d.Sources) < 2 || d.Sources[0].Tool != "aetherrf_read_observations" || d.Sources[1].Tool != "aetherrf_read_snapshot" {
			t.Errorf("sources %+v", d.Sources)
		}
		if len(d.recipes()) != 0 {
			t.Error("reading a record started a scan")
		}
	})
}

// AK. The person sees the new look at once, also if the model never asks for a visual.
func TestAK_TheLookIsShown(t *testing.T) {
	discussing(t, says(testkit.ModelSay{Text: "Done [1]."}), func(w *testkit.World) {
		everything(w)
		d := askNow(w, w.Owner(), discussPath, looking("What is on the air right now?", true))
		turn := d.Turns[0]
		if turn.Show == nil || turn.Show.Visual != "spectrum" || turn.Show.ObservationID != turn.Scans[0].ObservationID {
			t.Errorf("shown %+v, scans %+v", turn.Show, turn.Scans)
		}
	})
}

// AK. A question about what is around also listens for messages, which no scan of everything shows.
func TestAK_WhatIsAroundIncludesMessages(t *testing.T) {
	around := []string{"reception-check", "find-aircraft-short", "find-ship-short", "find-devices-433-short"}
	for _, text := range []string{
		"which local signals can you find?", "broader bands, including radio from various sources", "What is around me?",
		"What is on the air right now?", "Are there planes, ships or sensors near me?",
	} {
		t.Run(text, func(t *testing.T) {
			s := says(testkit.ModelSay{Text: "Done [1]."})
			discussing(t, s, func(w *testkit.World) {
				w.Stop()
				w.Rx.Reads = true // What a receiver can do is asked at the start.
				w.Start()
				d := askNow(w, w.Owner(), discussPath, looking(text, true))
				if got := d.recipes(); !slices.Equal(got, around) {
					t.Fatalf("%v, looked %+v", got, d.Turns[0].Looked)
				}
				if len(d.Sources) != 4 || d.Turns[0].Looked.Detail != "" {
					t.Errorf("sources %+v, looked %+v", d.Sources, d.Turns[0].Looked)
				}
				if got := told(s.asks()[0]); !strings.Contains(got, "one line for each of the kinds") {
					t.Errorf("the model was told %s", got)
				}
			})
		})
	}
}

// AK. What it could not listen for is said, and never becomes “none heard”.
func TestAK_WhatItCouldNotListenFor(t *testing.T) {
	s := says(testkit.ModelSay{Text: "Done [1]."})
	discussing(t, s, func(w *testkit.World) {
		d := askNow(w, w.Owner(), discussPath, looking("What is around me?", true))
		if l := d.Turns[0].Looked; l == nil || l.From != "scan" || !strings.Contains(l.Detail, "Ship messages") || !strings.Contains(told(s.asks()[0]), l.Detail) {
			t.Errorf("%+v", l)
		}
	})
}
