package scenario

import (
	"context"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/receiver/simulated"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

const readAircraft = "find-aircraft-messages"

type aircraftList struct {
	ObservationID string `json:"observation_id"`
	Aircraft      []testkit.Aircraft
}

func planes(w *testkit.World, id string) []testkit.Aircraft {
	return testkit.Get[aircraftList](w, "/v1/observations/"+id+"/aircraft", nil).Aircraft
}

// reading runs f in a station that can read aircraft messages and has no schedule.
func reading(t *testing.T, f func(w *testkit.World)) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties, w.Rx.Reads = nil, true
		w.Start()
		defer w.Stop()
		f(w)
	})
}

// Q. Someone wants to know which aircraft are near, and reads it again later.
func TestQ_AircraftAreReadAndKept(t *testing.T) {
	reading(t, func(w *testkit.World) {
		began := w.Now()
		j := w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if d := o.Decoded; d == nil || d.Kind != "aircraft" || d.Messages != 13 || d.Count != 2 || d.HeardOnce != 1 {
			t.Fatalf("decoded %+v", o.Decoded)
		}
		if o.AppliedGains.Amp || o.AppliedGains.BiasTee {
			t.Errorf("gains %+v", o.AppliedGains)
		}
		if strings.Join(o.Holds, " ") != "spectrum aircraft" || o.Playback.Available || o.Playback.Reason != "data_only" || !strings.Contains(o.Description, "2 aircraft") {
			t.Errorf("it holds %v, playback %+v, and says %q", o.Holds, o.Playback, o.Description)
		}
		if !slices.ContainsFunc(o.Signals, func(s testkit.Signal) bool { return s.Type == "aircraft_position" && s.Basis == "decoded" }) {
			t.Errorf("signals %+v do not say that messages were read", o.Signals)
		}
		got := planes(w, o.ID)
		if len(got) != 2 {
			t.Fatalf("%+v", got)
		}
		a, b := got[0], got[1]
		if a.Address != "4840d6" || a.Callsign != "KLM1023" || *a.AltitudeFt != 38_000 || *a.Latitude != 52.2572 || *a.OnGround || a.PositionAt.Before(began) || a.Messages != 9 {
			t.Errorf("first %+v", a)
		}
		// What was not received is absent, and not zero.
		if b.Address != "a0b1c2" || b.AddressKind != "other" || b.Callsign != "" || b.AltitudeFt != nil || b.Latitude != nil || b.OnGround != nil {
			t.Errorf("second %+v", b)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("%d receiver calls: reading a record must not use it", n)
		}
	})
}

// A record without aircraft is not the same as a record that never looked for any.
func TestQ_NothingReadIsNotNothingThere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			e, err := w.Rx.Healthy(ctx, req)
			if e.Decoded != nil {
				e.Decoded = &evidence.Decoded{}
			}
			return e, err
		})
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(time.Minute)
		all := w.Records()
		if len(all) != 2 || all[0].Decoded != nil || all[1].Decoded == nil || all[1].Decoded.Count != 0 {
			t.Fatalf("records %+v", all)
		}
		if got := planes(w, all[1].ID); len(got) != 0 || slices.Contains(all[1].Holds, "aircraft") || !strings.Contains(all[1].Description, "No aircraft") {
			t.Errorf("%+v, holds %v, says %q", got, all[1].Holds, all[1].Description)
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/"+all[0].ID+"/aircraft", "", nil)
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/obs_unknown/aircraft", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations/"+all[1].ID+"/aircraft?near=me", "", nil)
	})
}

// A receiver that was asked to read, and does not say what it read, is not believed.
func TestQ_EvidenceWithoutAnAnswerIsRejected(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			e, err := w.Rx.Healthy(ctx, req)
			e.Decoded = nil
			return e, err
		})
		j := w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "failed" || j.Reason != "invalid_evidence" || len(w.Records()) != 0 {
			t.Errorf("job %+v", j)
		}
	})
}

func TestQ_RecordsWithAircraftCanBeFiltered(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(2 * time.Minute)
		type page struct{ Observations []testkit.Record }
		got := testkit.Get[page](w, "/v1/observations", url.Values{"holds": {"aircraft"}}).Observations
		if len(got) != 1 || got[0].Profile.ID != readAircraft {
			t.Errorf("%+v", got)
		}
		// Retention keeps what was read longer than the spectrum, and removes it with its record.
		if err := w.SQL(`DELETE FROM observation_spectra`); err != nil {
			t.Fatal(err)
		}
		if n := len(planes(w, got[0].ID)); n != 2 {
			t.Errorf("%d aircraft without the spectrum", n)
		}
		if err := w.SQL(`UPDATE decoded_items SET data = '{}'`); err == nil {
			t.Error("what was read can be changed")
		}
		if err := w.SQL(`PRAGMA foreign_keys = ON; DELETE FROM observations`); err != nil {
			t.Fatal(err)
		}
		if err := w.SQL(`CREATE TABLE left_over (n INTEGER CHECK (n = 0)); INSERT INTO left_over SELECT COUNT(*) FROM decoded_items`); err != nil {
			t.Errorf("aircraft outlive their record: %v", err)
		}
	})
}

func TestQ_AircraftAreShownLive(t *testing.T) {
	reading(t, func(w *testkit.World) {
		j := w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60, Live: true})
		w.Sleep(100 * time.Millisecond)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(30 * time.Second)
		got := watch.Messages("aircraft")
		if len(got) < 25 || got[0].Read != 13 || len(got[0].Aircraft) != 2 || got[0].Aircraft[0].Callsign != "KLM1023" {
			t.Fatalf("%d messages, %+v", len(got), got)
		}
		if s := watch.Messages("status")[0]; s.SampleRateHz != 0 || s.Recording {
			t.Errorf("status %+v promises sound", s)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]any{"on": true})
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		o := w.Records()[0]
		if o.Capture != "live" || o.Decoded.Count != 2 || len(planes(w, o.ID)) != 2 {
			t.Errorf("record %+v", o)
		}
	})
}

// The frequency is the station's to decide, not the caller's.
func TestQ_ADecoderCannotBePointedElsewhere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		own := w.Owner()
		own.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "planes-01", tune(98_500_000, 0))
		scan := tune(98_500_000, 0)
		scan.ProfileID = readAircraft
		own.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "planes-01", scan)
		own.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60, BinWidthHz: 100_000})
		gains := map[string]any{"lna_gain_db": 32, "vga_gain_db": 30, "amp_enabled": false, "bias_tee_enabled": false}
		put := func(settings map[string]any) map[string]any {
			return map[string]any{"title": "Mine", "class": "aviation_adsb", "max_duration_seconds": 90, "aviation_adsb": settings}
		}
		const path = "/v1/admin/profiles/planes"
		own.Refused(400, "invalid_parameter", "PUT", path, "", put(map[string]any{"seconds": 60, "gains": gains, "frequency_hz": 460_000_000}))
		own.Refused(400, "invalid_parameter", "PUT", path, "", put(map[string]any{"seconds": 301, "gains": gains}))
		own.Refused(400, "invalid_parameter", "PUT", path, "", put(map[string]any{"seconds": 85, "gains": gains}))
		type saved struct {
			Class string
			ADSB  struct{ Seconds int } `json:"aviation_adsb"`
		}
		if p := testkit.Want[saved](own, 200, "PUT", path, "", put(map[string]any{"seconds": 60, "gains": gains})); p.Class != "aviation_adsb" || p.ADSB.Seconds != 60 {
			t.Errorf("saved %+v", p)
		}
		type estimate struct {
			Duration int64  `json:"duration_ms"`
			Basis    string `json:"duration_basis"`
		}
		if e := testkit.Get[estimate](w, "/v1/profiles/planes/estimate", nil); e.Duration < 60_000 || e.Duration > 70_000 || e.Basis != "modelled" {
			t.Errorf("estimate %+v", e)
		}
		own.Submit("planes-02", testkit.Scan{ProfileID: "planes", StartWithin: 60})
		w.Sleep(2 * time.Minute)
		if e := testkit.Get[estimate](w, "/v1/profiles/planes/estimate", nil); e.Duration != 60_000 || e.Basis != "measured" {
			t.Errorf("estimate after a run %+v", e)
		}
	})
}

type decodable struct {
	Entries []struct {
		ID, View, Output string
		Recipe           struct{ ID string }
		Decoder          *struct{ ID, Class, Source string }
		Reception        struct {
			State, Detail string
			ObservationID string `json:"observation_id"`
		}
	}
}

func TestQ_TheFinderOffersToReadThem(t *testing.T) {
	for _, reads := range []bool{true, false} {
		world(t, func(w *testkit.World) {
			w.Cfg.Duties, w.Rx.Reads = nil, reads
			w.Start()
			defer w.Stop()
			entry := func(id string) (i int, d decodable) {
				d = testkit.Get[decodable](w, "/v1/finder", nil)
				for i, e := range d.Entries {
					if e.ID == id {
						return i, d
					}
				}
				t.Fatalf("no entry %s", id)
				return 0, d
			}
			i, all := entry("aircraft-positions")
			e := all.Entries[i]
			if e.View != "messages" || e.Recipe.ID != "find-aircraft-positions" || (e.Decoder != nil) != reads || strings.Contains(e.Output, "no decoder") == reads {
				t.Errorf("reads %v: %+v", reads, e)
			}
			i, all = entry("aircraft-positions-978")
			if e := all.Entries[i]; e.Decoder != nil || !strings.Contains(e.Output, "no decoder") {
				t.Errorf("978 MHz %+v", e)
			}
			if !reads {
				p := w.Owner().Refused(422, "declined", "POST", "/v1/jobs", "planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
				if p.Reason != "adapter_unavailable" {
					t.Errorf("refused with %+v", p)
				}
				return
			}
			if e.Decoder.ID != readAircraft || e.Decoder.Class != "aviation_adsb" || e.Decoder.Source != "built_in" {
				t.Errorf("decoder %+v", e.Decoder)
			}
			j := w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
			w.Sleep(time.Minute)
			i, all = entry("aircraft-positions")
			r := all.Entries[i].Reception
			if r.State != "active" || r.ObservationID != w.Owner().Job(j.ID).ObservationID || !strings.Contains(r.Detail, "2 aircraft") {
				t.Errorf("reception %+v", r)
			}
			w.Sleep(2 * time.Hour)
			i, all = entry("aircraft-positions")
			if r := all.Entries[i].Reception; r.State != "earlier" {
				t.Errorf("two hours later %+v", r)
			}
		})
	}
}

// An agent finds the decoder, asks for it, and reads which aircraft were there.
func TestQ_AnAgentReadsAircraft(t *testing.T) {
	reading(t, func(w *testkit.World) {
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		type found struct {
			Entries []struct {
				Decoder string `json:"decoder_profile_id"`
				Usable  bool   `json:"decoder_usable"`
			}
			Next []testkit.NextAction `json:"next_actions"`
		}
		f := testkit.Use[found](agent, "aetherrf_find_signals", args{"entry_id": "aircraft-positions"})
		i := slices.IndexFunc(f.Next, func(n testkit.NextAction) bool {
			return n.Tool == "aetherrf_submit_scan" && n.Arguments["profile_id"] == readAircraft
		})
		if i < 0 || f.Entries[0].Decoder != readAircraft || !f.Entries[0].Usable {
			t.Fatalf("%+v", f)
		}
		j := testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", f.Next[i].Arguments).Job
		w.Sleep(time.Minute)
		type records struct {
			Observations []struct {
				ID       string `json:"observation_id"`
				Decoded  *testkit.Decoded
				Aircraft []testkit.Aircraft
			}
			Next []testkit.NextAction `json:"next_actions"`
		}
		list := testkit.Use[records](agent, "aetherrf_read_observations", args{"holds": "aircraft"})
		if len(list.Observations) != 1 || list.Observations[0].Decoded.Count != 2 || list.Observations[0].Aircraft != nil {
			t.Fatalf("%+v", list)
		}
		one := testkit.Use[records](agent, "aetherrf_read_observations", args{"observation_id": list.Observations[0].ID})
		if got := one.Observations[0].Aircraft; len(got) != 2 || got[0].Callsign != "KLM1023" {
			t.Errorf("%+v", got)
		}
		// A decode is no scan of a band, so there is nothing usual to compare it with.
		if suggests(one.Next, "aetherrf_read_changes") {
			t.Errorf("next %+v", one.Next)
		}
		if got := w.Owner().Job(j.ID); got.ClientID == "" {
			t.Errorf("job %+v", got)
		}
	})
}

// Made-up aircraft say so, and cannot be mistaken for real ones.
func TestQ_SimulatedAircraftAreMarked(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Cfg.Duties = evidence.ModeSimulation, nil
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		all := w.Records()
		if len(all) != 1 || all[0].Mode != "simulation" || !strings.HasPrefix(all[0].Description, "Made up") {
			t.Fatalf("%+v", all)
		}
		got := planes(w, all[0].ID)
		if len(got) == 0 {
			t.Fatal("no aircraft")
		}
		for _, a := range got {
			if !strings.HasPrefix(a.Callsign, "SIM") || a.AddressKind != "other" {
				t.Errorf("%+v", a)
			}
		}
	})
}

// A line that the receiver makes itself is not an aircraft, in the record or anywhere else.
func TestQ_TheReceiversOwnLineIsNoAircraft(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Line = 1_088_000_000
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		all := w.Records()
		if len(all) != 1 || len(all[0].Signals) != 2 {
			t.Fatalf("%+v", all)
		}
		if own, plane := all[0].Signals[0], all[0].Signals[1]; own.Type != "unknown" || own.Basis != "receiver" || plane.Type != "aircraft_position" || plane.Basis != "decoded" {
			t.Errorf("signals %+v", all[0].Signals)
		}
		for filter, want := range map[string]int{"signal_type=unknown": 0, "signal_type=aircraft_navigation": 0, "signal_type=aircraft_position": 1} {
			name, value, _ := strings.Cut(filter, "=")
			got := testkit.Get[struct{ Observations []testkit.Record }](w, "/v1/observations", url.Values{name: {value}})
			if len(got.Observations) != want {
				t.Errorf("%s finds %d records", filter, len(got.Observations))
			}
		}
	})
}
