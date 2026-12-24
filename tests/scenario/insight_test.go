package scenario

import (
	"context"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type estimate struct {
	DurationMS    int64   `json:"duration_ms"`
	Basis         string  `json:"duration_basis"`
	MaxDurationMS int64   `json:"max_duration_ms"`
	BinWidthHz    float64 `json:"bin_width_hz"`
	BinCount      int     `json:"bin_count"`
	Bytes         int     `json:"spectrum_bytes"`
	Busy          bool    `json:"receiver_busy"`
	NextDuty      *struct {
		ID        string    `json:"duty_id"`
		DueAt     time.Time `json:"due_at"`
		DelayedMS int64     `json:"delayed_by_ms"`
	} `json:"next_duty"`
}

func TestEstimate_SaysWhatAScanCosts(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties[0].Cadence = time.Hour
		w.Cfg.Profiles = append(w.Cfg.Profiles, testkit.FM("other"))
		w.Start()
		defer w.Stop()
		ask := func(profile string, q url.Values) estimate {
			return testkit.Get[estimate](w, "/v1/profiles/"+profile+"/estimate", q)
		}
		if !ask("other", nil).Busy {
			t.Error("the first duty is running, but the receiver is not busy")
		}
		w.Sleep(10 * time.Second)
		calls := len(w.Rx.Calls())

		// 20 MHz in bins of 20 MHz / 204, which is what hackrf_sweep makes of 100 kHz.
		e := ask("other", nil)
		if e.Basis != "modelled" || e.BinCount != 204 || e.Bytes != 204 || int(e.BinWidthHz) != 98039 || e.MaxDurationMS != 30_000 || e.Busy {
			t.Errorf("%+v", e)
		}
		if e.NextDuty == nil || e.NextDuty.ID != "fm" || e.NextDuty.DelayedMS != 0 {
			t.Errorf("next duty %+v", e.NextDuty)
		}
		if e := ask("other", url.Values{"bin_width_hz": {"1000000"}}); e.BinCount != 20 || e.BinWidthHz != 1e6 {
			t.Errorf("wider bins: %+v", e)
		}
		if e := ask("fm_baseline", nil); e.Basis != "measured" || e.DurationMS != 5000 {
			t.Errorf("the last run took 5 s, but the estimate is %+v", e)
		}
		if e := ask("fm_baseline", url.Values{"bin_width_hz": {"200000"}}); e.Basis != "modelled" {
			t.Errorf("no run had these settings, but the estimate is %+v", e)
		}
		w.Sleep(time.Hour - 12*time.Second) // The duty is due in 2 s.
		if e := ask("fm_baseline", nil); e.NextDuty.DelayedMS != 3000 {
			t.Errorf("a 5 s scan 2 s before a duty: %+v", e.NextDuty)
		}
		if n := len(w.Rx.Calls()); n != calls {
			t.Error("an estimate used the receiver")
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/profiles/unknown/estimate", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/profiles/other/estimate?bin_width_hz=9999", "", nil)
	})
}

func TestSpectra_AWaterfallInOneCall(t *testing.T) {
	type page struct {
		Spectra []struct {
			ID        string    `json:"observation_id"`
			StartedAt time.Time `json:"started_at"`
			Count     int       `json:"bin_count"`
			Data      []byte
		}
		Next string `json:"next_page_token"`
	}
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(4*time.Minute + 10*time.Second) // Five observations.
		obs := w.Observations()
		q := url.Values{"profile_id": {"fm_baseline"}, "limit": {"3"}}
		first := testkit.Get[page](w, "/v1/spectra", q)
		q.Set("page_token", first.Next)
		second := testkit.Get[page](w, "/v1/spectra", q)
		all := slices.Concat(first.Spectra, second.Spectra)
		if len(first.Spectra) != 3 || len(all) != 5 || second.Next != "" {
			t.Fatalf("%d and %d spectra", len(first.Spectra), len(second.Spectra))
		}
		for i, s := range all {
			if s.ID != obs[i].ID || !s.StartedAt.Equal(obs[i].StartedAt) || s.Count != 200 || len(s.Data) != 200 {
				t.Errorf("spectrum %d is %s from %v with %d bins", i, s.ID, s.StartedAt, s.Count)
			}
		}
		window := url.Values{"profile_id": {"fm_baseline"}, "from": {testkit.Stamp(obs[1].StartedAt)}, "to": {testkit.Stamp(obs[0].StartedAt)}}
		if p := testkit.Get[page](w, "/v1/spectra", window); len(p.Spectra) != 1 || p.Spectra[0].ID != obs[1].ID {
			t.Errorf("window: %+v", p)
		}
		if p := testkit.Get[page](w, "/v1/spectra", url.Values{"profile_id": {"other"}}); len(p.Spectra) != 0 {
			t.Errorf("another profile: %+v", p)
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/spectra", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/spectra?profile_id=fm_baseline&limit=201", "", nil)
	})
}

func TestStation_ShowsProgressAndAStopThatIsNotDoneYet(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Cfg.Profiles[0].Sweep.Sweeps = 4
		w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			req.Progress(3)
			<-ctx.Done()
			time.Sleep(2 * time.Second) // Takes a moment to end.
			return evidence.Evidence{}, ctx.Err()
		})
		w.Start()
		defer w.Stop()
		job := w.Owner().Submit("scan-0001", fm)
		w.Sleep(time.Second)
		if r := w.Status().Receiver; r.Progress == nil || r.Progress.Done != 3 || r.Progress.Total != 4 || r.StopRequested {
			t.Errorf("while it runs: %+v", r)
		}
		if j := testkit.Want[testkit.Job](w.Owner(), 200, "POST", "/v1/jobs/"+job.ID+"/cancel", "", nil); j.State != "stopping" {
			t.Errorf("job is %s, want stopping", j.State)
		}
		if r := w.Status().Receiver; !r.StopRequested || r.ActiveJobID != job.ID {
			t.Errorf("after the stop was requested: %+v", r)
		}
		w.Sleep(3 * time.Second)
		if r := w.Status().Receiver; r.StopRequested || r.ActiveJobID != "" || r.Progress != nil {
			t.Errorf("after it stopped: %+v", r)
		}
		if j := w.Owner().Job(job.ID); j.State != "cancelled" {
			t.Errorf("job is %s, want cancelled", j.State)
		}
	})
}

func TestHardwareDefaults_AreKeptAndNeverPowerAnything(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		const path = "/v1/admin/hardware-defaults"
		read := func() profile.Gains { return testkit.Want[profile.Gains](w.Owner(), 200, "GET", path, "", nil) }
		if g := read(); g != (profile.Gains{LNAGainDB: 16, VGAGainDB: 20}) {
			t.Errorf("defaults %+v", g)
		}
		want := profile.Gains{LNAGainDB: 24, VGAGainDB: 30}
		testkit.Want[any](w.Owner(), 200, "PUT", path, "", want)
		for _, bad := range []any{
			profile.Gains{LNAGainDB: 24, VGAGainDB: 30, AmpEnabled: true},
			profile.Gains{LNAGainDB: 24, VGAGainDB: 30, BiasTeeEnabled: true},
			profile.Gains{LNAGainDB: 12, VGAGainDB: 30},
			map[string]int{"lna_gain_db": 24},
		} {
			w.Owner().Refused(400, "invalid_parameter", "PUT", path, "", bad)
		}
		w.Stop()
		w.Start()
		defer w.Stop()
		if g := read(); g != want {
			t.Errorf("after a restart %+v", g)
		}
		if n := len(w.Events("hardware_defaults.changed")); n != 1 {
			t.Errorf("%d events, want 1", n)
		}
		w.Sleep(5 * time.Second)
		if g := w.Rx.Calls()[0].Sweep.Gains; g.LNAGainDB != 16 {
			t.Errorf("an existing profile changed to %+v", g)
		}
	})
}
