package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const stick = "00000001"

// withStick starts a station whose HackRF has worked and that has an RTL-SDR, stick.
func withStick(t *testing.T, f func(w *testkit.World, rtl *testkit.Receiver)) {
	t.Helper()
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Rx.Shows = nil, true
		w.Cfg.Profiles = append(w.Cfg.Profiles, profile.Profile{
			ID: "wifi", Title: "Wi-Fi", Class: profile.SpectrumSweep, MaxDuration: time.Minute,
			Sweep: &profile.Sweep{StartHz: 2_400_000_000, StopHz: 2_500_000_000, BinWidthHz: 100_000, Sweeps: 1, Gains: profile.Gains{LNAGainDB: 16, VGAGainDB: 20}},
		}, testkit.Watch("watch"))
		rtl := w.Host.PlugRTLSDR(stick)
		w.Start()
		defer func() { w.Stop() }()
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		testkit.Want[testkit.RadioState](w.Owner(), 200, "PUT", "/v1/admin/receivers/stick", "", map[string]any{"kind": "rtlsdr", "serial": stick, "name": "On the shelf"})
		f(w, rtl)
	})
}

// AJ. An RTL-SDR gets what it can receive, and nothing else.
func TestAJ_AScanGoesToARadioThatReachesIt(t *testing.T) {
	withStick(t, func(w *testkit.World, rtl *testkit.Receiver) {
		all := w.Radios()
		if r := all[1]; r.Kind != "rtlsdr" || r.Model != "RTL-SDR" || r.FromHz != 24_000_000 || r.ToHz != 1_766_000_000 {
			t.Fatalf("%+v", r)
		}
		if r := all[0]; r.FromHz != 1_000_000 || r.ToHz != 6_000_000_000 {
			t.Errorf("main %+v", r)
		}
		w.Rx.Took = 20 * time.Second
		owner := w.Owner()
		wifi := testkit.Scan{ProfileID: "wifi", StartWithin: 60}
		busy, waits, quick := owner.Submit("scan-0001", on("main")), owner.Submit("scan-0002", wifi), owner.Submit("scan-0003", fm)
		w.Sleep(10 * time.Second)
		if j := owner.Job(quick.ID); j.State != "succeeded" || j.ReceiverID != "stick" {
			t.Errorf("FM can go to the RTL-SDR: %+v", j)
		}
		if j := owner.Job(waits.ID); j.State != "queued" {
			t.Errorf("Wi-Fi has to wait for the HackRF: %+v", j)
		}
		w.Sleep(40 * time.Second)
		if a, b := owner.Job(busy.ID), owner.Job(waits.ID); a.ReceiverID != "main" || b.State != "succeeded" || b.ReceiverID != "main" {
			t.Errorf("%+v, %+v", a, b)
		}

		wifi.ReceiverID = "stick"
		if p := owner.Refused(422, "declined", "POST", "/v1/jobs", "scan-0004", wifi); p.Reason != "adapter_unavailable" {
			t.Errorf("%+v", p)
		}
		closer := testkit.Scan{ProfileID: "look-closer", ReceiverID: "stick", StartWithin: 60, Range: &profile.Range{FromHz: 1_700_000_000, ToHz: 1_800_000_000}}
		if p := owner.Refused(422, "declined", "POST", "/v1/jobs", "scan-0005", closer); p.Reason != "adapter_unavailable" {
			t.Errorf("a range that it only partly receives: %+v", p)
		}
		owner.Refused(400, "invalid_parameter", "PUT", "/v1/admin/duties/wifi", "", map[string]any{"profile_id": "wifi", "cadence_seconds": 3600, "receiver_id": "stick"})
		if n := len(rtl.Calls()); n != 1 {
			t.Errorf("the RTL-SDR was used %d times", n)
		}
	})
}

// AJ. A record has the settings that its radio has, and is compared only with its own.
func TestAJ_ItsRecordsAreItsOwn(t *testing.T) {
	withStick(t, func(w *testkit.World, _ *testkit.Receiver) {
		owner := w.Owner()
		j := owner.Submit("scan-0001", on("stick"))
		w.Sleep(10 * time.Second)
		id := owner.Job(j.ID).ObservationID
		o := testkit.Get[struct {
			Kind   string         `json:"receiver_kind"`
			Serial string         `json:"hardware_serial"`
			Gains  map[string]any `json:"applied_gains"`
		}](w, "/v1/observations/"+id, nil)
		if o.Kind != "rtlsdr" || o.Serial != stick || len(o.Gains) != 2 || o.Gains["tuner_gain_db"] != 36.4 || o.Gains["bias_tee_enabled"] != false {
			t.Errorf("%+v", o)
		}
		main := testkit.Get[struct {
			Observations []struct {
				ID    string
				Gains map[string]any `json:"applied_gains"`
			}
		}](w, "/v1/observations?receiver_id=main", nil).Observations
		if len(main) != 1 || main[0].Gains["lna_gain_db"] != 16.0 {
			t.Fatalf("%+v", main)
		}
		diff := testkit.Get[struct{ Warnings []string }](w, "/v1/observations/"+id+"/diff?baseline_id="+main[0].ID, nil)
		for _, want := range []string{"gain_mismatch", "receiver_mismatch"} {
			if !slices.Contains(diff.Warnings, want) {
				t.Errorf("no %s in %v", want, diff.Warnings)
			}
		}
		// Many scans of the HackRF say nothing about what is usual for the RTL-SDR.
		for _, key := range strings.Fields("usual-001 usual-002 usual-003 usual-004 usual-005 usual-006 usual-007 usual-008 usual-009 usual-010 usual-011 usual-012") {
			owner.Submit(key, on("main"))
			w.Sleep(10 * time.Second)
		}
		j = owner.Submit("scan-0002", on("stick"))
		w.Sleep(10 * time.Second)
		if c := testkit.Get[struct{ State string }](w, "/v1/observations/"+owner.Job(j.ID).ObservationID+"/changes", nil); c.State != "too_few_scans" {
			t.Errorf("%+v", c)
		}
	})
}

// AJ. Which radio it is never depends on a guess.
func TestAJ_TwoWithTheSameSerial(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Rx.Shows = nil, true
		w.Host.PlugRTLSDR(stick)
		w.Host.PlugOther(radios.Found{Kind: radios.RTLSDR, Model: "RTL-SDR", Serial: stick, USBID: "0bda:2838"})
		w.Start()
		defer w.Stop()
		w.Owner().Submit("first-0001", fm)
		w.Sleep(10 * time.Second)
		found := testkit.Get[struct {
			Connected []struct {
				Kind, Serial, Detail string
				Usable               bool
			}
		}](w, "/v1/admin/receivers/connected", nil).Connected
		if len(found) != 2 || found[0].Usable || found[1].Usable || !strings.Contains(found[0].Detail, "rtl_eeprom") {
			t.Errorf("%+v", found)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/admin/receivers/stick", "", map[string]any{"kind": "rtlsdr", "serial": stick, "name": "One of them"})
		w.Owner().Refused(400, "invalid_parameter", "PUT", "/v1/admin/receivers/stick", "", map[string]any{"kind": "rtlsdr", "serial": "two words", "name": "x"})
	})
}

// AJ. An agent sees what each radio reaches.
func TestAJ_AnAgentSeesTheRange(t *testing.T) {
	withStick(t, func(w *testkit.World, _ *testkit.Receiver) {
		agent := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		got := testkit.Use[struct {
			Receivers []struct {
				Model string
				From  int64 `json:"from_hz"`
				To    int64 `json:"to_hz"`
			}
		}](agent, "aetherrf_get_status", args{}).Receivers
		if len(got) != 2 || got[1].Model != "RTL-SDR" || got[1].From != 24_000_000 || got[1].To != 1_766_000_000 {
			t.Errorf("%+v", got)
		}
	})
}

// The lines that a HackRF makes at multiples of its clock are not those of another radio.
func TestAJ_TheLinesOfAHackRFAreNotItsOwn(t *testing.T) {
	withStick(t, func(w *testkit.World, rtl *testkit.Receiver) {
		w.Rx.Reads, rtl.Reads = true, true
		w.Rx.Line, rtl.Line = 1_088_000_000, 1_088_000_000
		for id, want := range map[string]string{"main": "receiver", "stick": "band_plan"} {
			w.Owner().Submit("planes-"+id, testkit.Scan{ProfileID: readAircraft, ReceiverID: id, StartWithin: 60})
			w.Sleep(2 * time.Minute)
			r := w.Records()[0]
			if r.ReceiverID != id || len(r.Signals) == 0 || r.Signals[0].Basis != want {
				t.Errorf("%s: %+v", id, r.Signals)
			}
		}
	})
}

// A television channel is wider than what an RTL-SDR receives at once.
func TestAJ_TelevisionNeedsTheHackRF(t *testing.T) {
	withStick(t, func(w *testkit.World, _ *testkit.Receiver) {
		if slices.Contains(w.Radios()[1].Classes, "broadcast_tv") || !slices.Contains(w.Radios()[0].Classes, "broadcast_tv") {
			t.Errorf("%+v", w.Radios())
		}
		tv := watch(485_000_000, 5, 0)
		tv.ReceiverID = "stick"
		if p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "scan-tv-01", tv); p.Reason != "adapter_unavailable" {
			t.Errorf("%+v", p)
		}
	})
}
