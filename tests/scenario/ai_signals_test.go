package scenario

import (
	"context"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

// AI. What one radio hears stays among the strongest signals when another one, with a worse
// antenna, looks later. What both hear is there once, from the one where it stands out most.
func TestAI_TheStrongestSignalsOfAllRadios(t *testing.T) {
	twoRadios(t, func(w *testkit.World, attic *testkit.Receiver) {
		hears := func(rx *testkit.Receiver, stations ...int64) {
			rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
				e, err := rx.Healthy(ctx, req)
				if s := req.Profile.Sweep; err == nil && s != nil {
					e.Spectrum = testkit.Band(s.StartHz, float64(s.BinWidthHz), int((s.StopHz-s.StartHz)/s.BinWidthHz), stations...)
				}
				return e, err
			})
		}
		scan := func(key, radio string) {
			s := on(radio)
			s.StartWithin = 60
			w.Owner().Submit(key, s)
			w.Sleep(time.Minute)
		}
		type signals struct {
			Signals []struct {
				Hz         int64  `json:"frequency_hz"`
				ReceiverID string `json:"receiver_id"`
			}
			Total  int `json:"signals_total"`
			Looked []struct {
				ReceiverID string `json:"receiver_id"`
			}
		}
		hears(attic, 90_150_000, 94_950_000)
		hears(w.Rx, 94_950_000)
		scan("signals-1", "attic")
		scan("signals-2", "main")

		got := testkit.Get[signals](w, "/v1/signals", nil)
		if got.Total != 2 || len(got.Signals) != 2 || len(got.Looked) != 2 || got.Looked[0].ReceiverID != "main" || got.Looked[1].ReceiverID != "attic" {
			t.Fatalf("%+v", got)
		}
		for _, s := range got.Signals {
			if s.Hz < 91_000_000 && s.ReceiverID != "attic" {
				t.Errorf("only the attic hears this: %+v", s)
			}
		}
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		if a := testkit.Use[signals](agent, "aetherrf_read_signals", args{}); a.Total != 2 || a.Looked[0].ReceiverID != "" || a.Looked[1].ReceiverID != "attic" {
			t.Errorf("an agent gets %+v", a)
		}

		hears(attic, 94_950_000)
		scan("signals-3", "attic")
		if got := testkit.Get[signals](w, "/v1/signals", nil); got.Total != 1 {
			t.Errorf("a newer look of the same radio has the last word: %+v", got)
		}
	})
}
