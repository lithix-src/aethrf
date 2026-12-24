package scenario

import (
	"net/url"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func TestSimulation_IsNeverTakenForARadio(t *testing.T) {
	world(t, func(w *testkit.World) {
		boot := w.Now()
		w.Cfg.Mode = evidence.ModeSimulation
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		w.Sleep(2*time.Minute + 30*time.Second)
		obs := w.Observations()
		if len(obs) != 3 {
			t.Fatalf("%d observations, want 3", len(obs))
		}
		for _, o := range obs {
			if o.Mode != "simulation" || o.HardwareSerial != "simulated" {
				t.Errorf("observation says mode %s, serial %s", o.Mode, o.HardwareSerial)
			}
		}
		for _, s := range w.Window(boot, w.Now()).Segments {
			if s.State != "simulation" && s.State != "idle" {
				t.Errorf("segment %+v", s)
			}
		}
		type spectrum struct {
			Count int     `json:"bin_count"`
			Width float64 `json:"bin_width_hz"`
		}
		s := testkit.Get[spectrum](w, "/v1/observations/"+obs[0].ID+"/spectrum", url.Values{})
		if s.Count != 204 || int(s.Width) != 98039 {
			t.Errorf("spectrum %+v, want the bins that a HackRF would make", s)
		}
	})
}

func TestSimulation_StopsWhenToldTo(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Cfg.Duties = evidence.ModeSimulation, nil
		w.Cfg.Profiles[0].Sweep.Sweeps = 1000
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		job := w.Owner().Submit("scan-0001", fm)
		w.Sleep(100 * time.Millisecond)
		testkit.Want[testkit.Job](w.Owner(), 200, "POST", "/v1/jobs/"+job.ID+"/cancel", "", nil)
		w.Sleep(time.Second)
		if j := w.Owner().Job(job.ID); j.State != "cancelled" || len(w.Observations()) != 0 {
			t.Errorf("job %+v", j)
		}
	})
}
