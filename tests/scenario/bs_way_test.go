package scenario

import (
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// While the station keeps itself current, everybody else is told that the radio is as good as free.
func TestBS_TheRadioIsAsGoodAsFree(t *testing.T) {
	anything(t, func(w *testkit.World, _ *air) {
		w.Cfg.Refresh.Every = 30 * time.Minute
		w.Start()
		defer w.Stop()
		w.Sleep(time.Second)
		if r := current(w); r.Round.State != "running" || r.Round.By != "station" {
			t.Fatalf("round %+v", r.Round)
		}
		type radio struct {
			ActiveJobID string `json:"active_job_id"`
			GivesWay    bool   `json:"gives_way"`
		}
		if all := testkit.Get[struct{ Receivers []radio }](w, "/v1/receivers", nil).Receivers; all[0].ActiveJobID == "" || !all[0].GivesWay {
			t.Errorf("radio %+v", all[0])
		}
		if fits := testkit.Want[struct{ All bool }](w.Owner(), 200, "GET", "/v1/together?frequency_hz=98500000&profile_id=listen", "", nil); !fits.All {
			t.Error("a station does not fit while the station looks around")
		}
		if e := testkit.Want[struct {
			Busy bool `json:"receiver_busy"`
		}](w.Owner(), 200, "GET", "/v1/profiles/fm_baseline/estimate", "", nil); e.Busy {
			t.Error("a scan is told to wait")
		}
		reader := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		if s := testkit.Use[struct {
			Receiver struct {
				Free   bool
				HeldBy string `json:"held_by"`
			}
		}](reader, "aetherrf_get_status", map[string]any{}); !s.Receiver.Free || s.Receiver.HeldBy != "refresh" {
			t.Errorf("an agent reads %+v", s)
		}

		// Whoever asks for one kind meanwhile gets that one, and the station does the others afterwards.
		r := startRefresh(w.Owner(), 200, map[string]any{"kinds": []string{"weather_radio"}})
		if r.Round.By != "request" || r.Round.Total != 2 {
			t.Errorf("taken over %+v", r.Round)
		}
		id := r.Round.ID
		for i := 0; current(w).Round.ID == id && i < 60; i++ {
			w.Sleep(time.Second)
		}
		if r = current(w); r.Round.By != "station" || r.Round.ID == id {
			t.Errorf("then %+v", r.Round)
		}
		w.Sleep(4 * time.Minute)
		if r = current(w); r.LookedAt == nil {
			t.Errorf("not everything was looked at: %+v", r)
		}
	})
}
