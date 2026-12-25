package scenario

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

func band(id string, startMHz, stopMHz int64) profile.Profile {
	p := testkit.FM(id)
	p.Sweep.StartHz, p.Sweep.StopHz = startMHz*1e6, stopMHz*1e6
	return p
}

// carriers makes every sweep find the same transmitters.
func carriers(w *testkit.World, hz ...int64) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := w.Rx.Healthy(ctx, req)
		if s := req.Profile.Sweep; err == nil && s != nil {
			e.Spectrum = testkit.Band(s.StartHz, float64(s.BinWidthHz), int((s.StopHz-s.StartHz)/s.BinWidthHz), hz...)
		}
		return e, err
	})
}

func labels(w *testkit.World) {
	w.Cfg.Duties = nil
	w.Cfg.Profiles = append(w.Cfg.Profiles, band("sensors", 430, 440), band("gap", 380, 390), testkit.Radio("listen"))
	carriers(w, 94_940_000, 101_100_000, 433_920_000, 385_000_000)
}

func scanAll(w *testkit.World) {
	for _, id := range []string{"fm_baseline", "sensors", "gap", "listen"} {
		w.Owner().Submit("scan-"+id, testkit.Scan{ProfileID: id, StartWithin: 60})
		w.Sleep(35 * time.Second)
	}
}

func matching(w *testkit.World, q url.Values) string {
	var out []string
	for _, o := range testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations", q).Observations {
		out = append(out, o.Profile.ID)
	}
	return strings.Join(out, " ")
}

// M. Someone looks for what was received, by what it probably is.
func TestM_EverySignalSaysWhatItProbablyIs(t *testing.T) {
	world(t, func(w *testkit.World) {
		labels(w)
		w.Start()
		defer w.Stop()
		scanAll(w)
		byProfile := map[string]testkit.Record{}
		for _, o := range w.Records() {
			byProfile[o.Profile.ID] = o
			if o.Description == "" || o.Playback.Detail == "" {
				t.Errorf("%s does not say what it is", o.Profile.ID)
			}
		}
		o := byProfile["fm_baseline"]
		if len(o.Signals) != 2 || o.Signals[0].Type != "fm_broadcast" || o.Signals[0].Basis != "band_plan" || !o.Signals[0].Playable || o.Signals[0].AboveDB != 40 {
			t.Errorf("FM signals %+v", o.Signals)
		}
		if p := o.Playback; p.Available || p.Reason != "power_only" || len(p.ListenTo) != 2 || p.ListenTo[0] != 94_900_000 && p.ListenTo[1] != 94_900_000 {
			t.Errorf("FM playback %+v", p)
		}
		o = byProfile["sensors"]
		if len(o.Signals) != 1 || o.Signals[0].Type != "wireless_sensor" || o.Signals[0].Playable || len(o.Playback.ListenTo) != 0 {
			t.Errorf("sensors %+v", o)
		}
		if o = byProfile["gap"]; len(o.Signals) != 1 || o.Signals[0].Type != "unknown" {
			t.Errorf("nobody knows what is at 385 MHz, but: %+v", o.Signals)
		}
		for q, want := range map[string]string{
			"signal_type=fm_broadcast":            "listen fm_baseline",
			"signal_type=wireless_sensor":         "sensors",
			"signal_type=unknown":                 "gap",
			"signal_type=ship_position":           "",
			"holds=audio":                         "listen",
			"holds=spectrum&profile_id=sensors":   "sensors",
			"holds=audio&signal_type=unknown":     "",
			"signal_type=fm_broadcast&limit=1000": "listen fm_baseline",
		} {
			v, err := url.ParseQuery(q)
			if err != nil {
				t.Fatal(err)
			}
			if got := matching(w, v); got != want {
				t.Errorf("%s: %q, want %q", q, got, want)
			}
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations?signal_type=music", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations?holds=smells", "", nil)
	})
}

// What was recorded before signals were looked for is looked at once, at startup.
func TestM_OldRecordsAreLabelledToo(t *testing.T) {
	world(t, func(w *testkit.World) {
		labels(w)
		w.Start()
		scanAll(w)
		w.Stop()
		if err := w.SQL(`DELETE FROM signals; UPDATE observations SET examined = 0;
			DELETE FROM observation_spectra WHERE observation_id IN (SELECT id FROM observations WHERE profile_id = 'gap');
			UPDATE observations SET spectrum_state = 'expired' WHERE profile_id = 'gap'`); err != nil {
			t.Fatal(err)
		}
		w.Start()
		defer w.Stop()
		w.Sleep(time.Second)
		if got := matching(w, url.Values{"signal_type": {"wireless_sensor"}}); got != "sensors" {
			t.Errorf("found %q", got)
		}
		// Too late for this one, and that is not the same as "no signals".
		for _, o := range w.Records() {
			if o.Profile.ID == "gap" && (o.Signals != nil || !strings.Contains(o.Description, "not examined")) {
				t.Errorf("signals %+v, %q", o.Signals, o.Description)
			}
		}
	})
}

func TestM_QuietBandHasNoSignals(t *testing.T) {
	world(t, func(w *testkit.World) {
		labels(w)
		carriers(w)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "sensors", StartWithin: 60})
		w.Sleep(10 * time.Second)
		o := w.Records()[0]
		if o.Signals == nil || len(o.Signals) != 0 || !strings.Contains(o.Description, "Nothing stands out") {
			t.Errorf("signals %+v, %q", o.Signals, o.Description)
		}
	})
}

func TestM_TheBandTableIsPublic(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		type plan struct {
			Region string
			Bands  []struct {
				From     int64 `json:"from_hz"`
				To       int64 `json:"to_hz"`
				Type     string
				Playable bool
			}
			Types []struct{ Type, Title, Output string }
		}
		p := testkit.Get[plan](w, "/v1/bands", nil)
		playable, end := 0, int64(0)
		for _, b := range p.Bands {
			if b.From < end {
				t.Errorf("%+v overlaps the band before it", b)
			}
			if end = b.To; b.Playable {
				playable++
			}
		}
		if playable != 2 || p.Region == "" || len(p.Types) != 15 {
			t.Errorf("%d playable bands, region %q, %d types", playable, p.Region, len(p.Types))
		}
	})
}
