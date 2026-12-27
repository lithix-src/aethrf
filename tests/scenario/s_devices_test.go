package scenario

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const readSensors = "find-devices-433"

func deviceScan() testkit.Scan { return testkit.Scan{ProfileID: readSensors, StartWithin: 60} }

func devices(w *testkit.World, id string) []testkit.Device {
	type list struct{ Devices []testkit.Device }
	return testkit.Get[list](w, "/v1/observations/"+id+"/devices", nil).Devices
}

// noCodes requires that no code is in a text.
func noCodes(t *testing.T, where, text string) {
	t.Helper()
	for _, c := range testkit.Codes {
		if strings.Contains(text, c) {
			t.Errorf("%s contains %q, which is part of a code", where, c)
		}
	}
}

// S. Someone wants to know which sensors and remotes are near, and reads it again later.
func TestS_SensorsAndRemotesAreReadAndToldApart(t *testing.T) {
	reading(t, func(w *testkit.World) {
		j := w.Owner().Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if d := o.Decoded; d == nil || d.Kind != "devices" || d.Messages != 8 || d.Count != 4 || d.Groups["sensor"] != 1 || d.Groups["remote"] != 2 || d.Groups["other"] != 1 {
			t.Fatalf("decoded %+v", o.Decoded)
		}
		if o.AppliedGains.Amp || o.AppliedGains.BiasTee {
			t.Errorf("gains %+v", o.AppliedGains)
		}
		for _, want := range []string{"433.92 MHz", "1 sensor, 2 remotes, 1 that could not be placed", "Codes of remotes are not kept."} {
			if !strings.Contains(o.Description, want) {
				t.Errorf("%q does not say %q", o.Description, want)
			}
		}
		if strings.Join(o.Holds, " ") != "spectrum devices" || o.Playback.Reason != "data_only" {
			t.Errorf("it holds %v, playback %+v", o.Holds, o.Playback)
		}
		got := devices(w, o.ID)
		if len(got) != 4 {
			t.Fatalf("%+v", got)
		}
		if s := got[0]; s.Group != "sensor" || s.Kind != "thermometer" || s.ID != "11524" || !s.Checked || s.Withheld != "" || s.Messages != 4 ||
			len(s.Values) != 2 || s.Values[0].Value != 25.4 || s.Values[0].Unit != "°C" || !slices.Contains(s.States, "battery_low") {
			t.Errorf("sensor %+v", s)
		}
		if k := got[1]; k.Group != "remote" || k.Model != "Microchip-HCS200" || k.CodeType != "rolling" || k.Button != "2" || k.Withheld != "remote" || k.ID != "" {
			t.Errorf("car key %+v", k)
		}
		if g := got[2]; g.Group != "remote" || g.CodeType != "fixed" || g.Withheld != "remote" || g.ID != "" || g.Name != "" {
			t.Errorf("gate remote %+v", g)
		}
		if x := got[3]; x.Group != "other" || x.Kind != "unknown" || x.Withheld != "may_be_remote" || x.ID != "" || x.Messages != 2 {
			t.Errorf("the one nobody knows %+v", x)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("%d receiver calls: reading a record must not use it", n)
		}
	})
}

// The code of someone else's remote is nowhere: not on disk, not in the log, and not in any answer.
func TestS_CodesOfRemotesAreNowhere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		own := w.Owner()
		scan := deviceScan()
		scan.Live = true
		j := own.Submit("sensors-1", scan)
		w.Sleep(100 * time.Millisecond)
		watch := own.Watch(j.ID)
		w.Sleep(30 * time.Second)
		shown := watch.Messages("devices")
		if len(shown) < 25 || len(shown[len(shown)-1].Devices) != 4 {
			t.Fatalf("%d messages, %+v", len(shown), shown)
		}
		finish(t, own, j.ID)
		w.Sleep(time.Second)
		id := own.Job(j.ID).ObservationID
		for _, path := range []string{
			"/v1/observations", "/v1/observations/" + id, "/v1/observations/" + id + "/devices", "/v1/observations/" + id + "/spectrum",
			"/v1/jobs/" + j.ID, "/v1/events", "/v1/station", "/v1/finder", "/v1/admin/devices", "/v1/admin/devices/discovery",
		} {
			code, body := w.Do("GET", path, nil)
			if code != 200 {
				t.Errorf("%s: %d %s", path, code, body)
			}
			noCodes(t, path, string(body))
		}
		noCodes(t, "the log", w.Logged())
		disk, err := w.Dump()
		if err != nil {
			t.Fatal(err)
		}
		noCodes(t, "the journal", disk)
	})
}

func TestS_NothingHeardIsNotNothingThere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Hears(func(int) []string { return nil })
		w.Owner().Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		o := w.Records()[0]
		if got := devices(w, o.ID); len(got) != 0 || slices.Contains(o.Holds, "devices") || !strings.Contains(o.Description, "No sensor or remote was heard. That does not mean") {
			t.Errorf("%+v, holds %v, says %q", got, o.Holds, o.Description)
		}
	})
}

// Only the frequencies on which such things send, and one at a time.
func TestS_TheDecoderCannotBePointedElsewhere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		own := w.Owner()
		scan := tune(462_562_500, 0)
		scan.ProfileID = readSensors
		own.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "sensors-1", scan)
		gains := map[string]any{"lna_gain_db": 24, "vga_gain_db": 24, "amp_enabled": false, "bias_tee_enabled": false}
		put := func(seconds int, hz any) map[string]any {
			settings := map[string]any{"seconds": seconds, "gains": gains}
			if hz != nil {
				settings["frequency_hz"] = hz
			}
			return map[string]any{"title": "Mine", "class": "ism_sensors", "max_duration_seconds": 700, "ism_sensors": settings}
		}
		const path = "/v1/admin/profiles/garden"
		for _, bad := range []map[string]any{put(60, nil), put(60, 462_562_500), put(60, 433_000_000), put(601, 433_920_000)} {
			own.Refused(400, "invalid_parameter", "PUT", path, "", bad)
		}
		type saved struct {
			ISM struct {
				Hz      int64 `json:"frequency_hz"`
				Seconds int
			} `json:"ism_sensors"`
		}
		if p := testkit.Want[saved](own, 200, "PUT", path, "", put(600, 915_000_000)); p.ISM.Seconds != 600 || p.ISM.Hz != 915_000_000 {
			t.Errorf("saved %+v", p)
		}
		own.Submit("sensors-2", testkit.Scan{ProfileID: "garden", StartWithin: 60})
		w.Sleep(11 * time.Minute)
		if o := w.Records()[0]; !strings.Contains(o.Description, "915 MHz") || strings.Contains(o.Description, "433.92") {
			t.Errorf("%q", o.Description)
		}
	})
}

// What was heard at one frequency says nothing about another.
func TestS_TheFinderKeepsFrequenciesApart(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Owner().Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		all := testkit.Get[decodable](w, "/v1/finder", nil).Entries
		want := map[string]string{
			"sensors-433": readSensors, "remotes-315": "find-devices-315", "meters": "find-devices-915",
			"garage-390": "find-devices-390", "alarms-319": "find-devices-319", "alarms-345": "find-devices-345",
		}
		for _, e := range all {
			recipe, ok := want[e.ID]
			if !ok {
				continue
			}
			delete(want, e.ID)
			if e.Decoder == nil || e.Decoder.ID != recipe || e.Decoder.Class != "ism_sensors" || !strings.Contains(e.Output, "code of a remote is never shown") {
				t.Errorf("%+v", e)
			}
			state := "not_checked"
			if e.ID == "sensors-433" {
				state = "active"
			}
			if e.Reception.State != state {
				t.Errorf("%s is %+v, want %s", e.ID, e.Reception, state)
			}
		}
		if len(want) > 0 {
			t.Errorf("missing %v", want)
		}
	})
}

// An agent reads what the sensors measured, and learns no more about remotes than anyone.
func TestS_AnAgentReadsSensors(t *testing.T) {
	reading(t, func(w *testkit.World) {
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", args{"profile_id": readSensors, "idempotency_key": "sensors-1"})
		w.Sleep(3 * time.Minute)
		type records struct {
			Observations []struct {
				ID      string `json:"observation_id"`
				Devices []testkit.Device
			}
		}
		list := testkit.Use[records](agent, "aetherrf_read_observations", args{"holds": "devices"})
		if len(list.Observations) != 1 || list.Observations[0].Devices != nil {
			t.Fatalf("%+v", list)
		}
		one := testkit.Use[records](agent, "aetherrf_read_observations", args{"observation_id": list.Observations[0].ID})
		if got := one.Observations[0].Devices; len(got) != 4 || got[0].Values[0].Value != 25.4 || got[1].Withheld != "remote" {
			t.Errorf("%+v", got)
		}
		type page struct{ Observations []testkit.Record }
		if got := testkit.Get[page](w, "/v1/observations", url.Values{"holds": {"devices"}}).Observations; len(got) != 1 {
			t.Errorf("%+v", got)
		}
	})
}

func TestS_SimulatedDevicesAreMarked(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Cfg.Duties = evidence.ModeSimulation, nil
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("sensors-1", deviceScan())
		w.Sleep(3 * time.Minute)
		o := w.Records()[0]
		got := devices(w, o.ID)
		if o.Mode != "simulation" || !strings.HasPrefix(o.Description, "Made up") || len(got) != 7 {
			t.Fatalf("%+v, %+v", o, got)
		}
		for _, d := range got {
			if !strings.HasPrefix(d.Model, "SIM ") {
				t.Errorf("%+v", d)
			}
		}
	})
}
