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

const readShips = "find-ship-messages"

func ships(w *testkit.World, id string) []testkit.Ship {
	type list struct{ Ships []testkit.Ship }
	return testkit.Get[list](w, "/v1/observations/"+id+"/ships", nil).Ships
}

func shipScan() testkit.Scan { return testkit.Scan{ProfileID: readShips, StartWithin: 60} }

// R. Someone wants to know which ships are near, and reads it again later.
func TestR_ShipsAreReadAndKept(t *testing.T) {
	reading(t, func(w *testkit.World) {
		began := w.Now()
		j := w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		if j = w.Owner().Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		o := testkit.Get[testkit.Record](w, "/v1/observations/"+j.ObservationID, nil)
		if d := o.Decoded; d == nil || d.Kind != "ships" || d.Messages != 16 || d.Count != 2 || d.HeardOnce != 1 {
			t.Fatalf("decoded %+v", o.Decoded)
		}
		if o.AppliedGains.Amp || o.AppliedGains.BiasTee {
			t.Errorf("gains %+v", o.AppliedGains)
		}
		if strings.Join(o.Holds, " ") != "spectrum ships" || o.Playback.Reason != "data_only" || !strings.Contains(o.Description, "Ship messages on 161.975 and 162.025 MHz") {
			t.Errorf("it holds %v, playback %+v, and says %q", o.Holds, o.Playback, o.Description)
		}
		if !slices.ContainsFunc(o.Signals, func(s testkit.Signal) bool { return s.Type == "ship_position" && s.Basis == "decoded" }) {
			t.Errorf("signals %+v do not say that messages were read", o.Signals)
		}
		got := ships(w, o.ID)
		if len(got) != 2 {
			t.Fatalf("%+v", got)
		}
		a, b := got[0], got[1]
		if a.MMSI != "351759000" || a.Kind != "class_a" || a.Name != "EVER DIADEM" || a.IMO != 9134270 || a.Category != "cargo" || a.Status != "under_way_engine" || a.Destination != "NEW YORK" ||
			*a.Latitude != 48.38163 || *a.SpeedKt != 12.3 || *a.HeadingDeg != 215 || *a.LengthM != 295 || *a.DraughtM != 12.2 || a.PositionAt.Before(began) || a.Virtual != nil {
			t.Errorf("first %+v", a)
		}
		// What was not received is absent, and not zero.
		if b.MMSI != "338087471" || b.Kind != "class_b" || b.Name+b.Category+b.Status != "" || b.Latitude != nil || b.SpeedKt != nil || b.LengthM != nil || b.DraughtM != nil {
			t.Errorf("second %+v", b)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("%d receiver calls: reading a record must not use it", n)
		}
	})
}

// Ships and aircraft stay apart: in the path, in the filter, and in the answer.
func TestR_ShipsAndAircraftAreToldApart(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Owner().Submit("ships-001", shipScan())
		w.Sleep(4 * time.Minute)
		type page struct{ Observations []testkit.Record }
		id := map[string]string{}
		for _, kind := range []string{"aircraft", "ships"} {
			got := testkit.Get[page](w, "/v1/observations", url.Values{"holds": {kind}}).Observations
			if len(got) != 1 || got[0].Decoded.Kind != kind {
				t.Fatalf("%s: %+v", kind, got)
			}
			id[kind] = got[0].ID
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/"+id["aircraft"]+"/ships", "", nil)
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/"+id["ships"]+"/aircraft", "", nil)
		if len(planes(w, id["aircraft"])) != 2 || len(ships(w, id["ships"])) != 2 {
			t.Error("one of them is empty")
		}
	})
}

func TestR_NothingReadIsNotNothingThere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			e, err := w.Rx.Healthy(ctx, req)
			e.Decoded = &evidence.Decoded{}
			return e, err
		})
		w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		o := w.Records()[0]
		if got := ships(w, o.ID); len(got) != 0 || slices.Contains(o.Holds, "ships") || !strings.Contains(o.Description, "No ship was heard. That does not mean") {
			t.Errorf("%+v, holds %v, says %q", got, o.Holds, o.Description)
		}
	})
}

func TestR_ShipsAreShownLive(t *testing.T) {
	reading(t, func(w *testkit.World) {
		scan := shipScan()
		scan.Live = true
		j := w.Owner().Submit("ships-001", scan)
		w.Sleep(100 * time.Millisecond)
		watch := w.Owner().Watch(j.ID)
		w.Sleep(30 * time.Second)
		got := watch.Messages("ships")
		if len(got) < 25 || got[0].Read != 16 || len(got[0].Ships) != 2 || got[0].Ships[0].Name != "EVER DIADEM" {
			t.Fatalf("%d messages, %+v", len(got), got)
		}
		w.Owner().Refused(409, "invalid_state", "PUT", "/v1/jobs/"+j.ID+"/recording", "", map[string]any{"on": true})
		finish(t, w.Owner(), j.ID)
		w.Sleep(time.Second)
		if o := w.Records()[0]; o.Capture != "live" || o.Decoded.Count != 2 {
			t.Errorf("record %+v", o)
		}
	})
}

// The frequencies are the station's to decide, not the caller's.
func TestR_TheDecoderCannotBePointedElsewhere(t *testing.T) {
	reading(t, func(w *testkit.World) {
		own := w.Owner()
		scan := tune(162_550_000, 0)
		scan.ProfileID = readShips
		own.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "ships-001", scan)
		gains := map[string]any{"lna_gain_db": 32, "vga_gain_db": 30, "amp_enabled": false, "bias_tee_enabled": false}
		put := func(settings map[string]any) map[string]any {
			return map[string]any{"title": "Mine", "class": "maritime_ais", "max_duration_seconds": 700, "maritime_ais": settings}
		}
		const path = "/v1/admin/profiles/harbor"
		own.Refused(400, "invalid_parameter", "PUT", path, "", put(map[string]any{"seconds": 60, "gains": gains, "frequency_hz": 156_800_000}))
		own.Refused(400, "invalid_parameter", "PUT", path, "", put(map[string]any{"seconds": 601, "gains": gains}))
		both := put(map[string]any{"seconds": 600, "gains": gains})
		both["aviation_adsb"] = map[string]any{"seconds": 60, "gains": gains}
		own.Refused(400, "invalid_parameter", "PUT", path, "", both)
		type saved struct {
			AIS struct{ Seconds int } `json:"maritime_ais"`
		}
		if p := testkit.Want[saved](own, 200, "PUT", path, "", put(map[string]any{"seconds": 600, "gains": gains})); p.AIS.Seconds != 600 {
			t.Errorf("saved %+v", p)
		}
		own.Submit("ships-002", testkit.Scan{ProfileID: "harbor", StartWithin: 60})
		w.Sleep(11 * time.Minute)
		type estimate struct {
			Duration int64  `json:"duration_ms"`
			Basis    string `json:"duration_basis"`
		}
		if e := testkit.Get[estimate](w, "/v1/profiles/harbor/estimate", nil); e.Duration != 600_000 || e.Basis != "measured" {
			t.Errorf("estimate after a run %+v", e)
		}
	})
}

func TestR_TheFinderOffersToReadThem(t *testing.T) {
	reading(t, func(w *testkit.World) {
		entry := func() (d decodable) {
			d = testkit.Get[decodable](w, "/v1/finder", url.Values{"q": {"ship positions"}})
			if len(d.Entries) == 0 || d.Entries[0].ID != "ship-positions" {
				t.Fatalf("%+v", d)
			}
			return d
		}
		if e := entry().Entries[0]; e.Decoder == nil || e.Decoder.ID != readShips || e.Decoder.Class != "maritime_ais" || strings.Contains(e.Output, "no decoder") || !strings.Contains(e.Output, "ships") {
			t.Errorf("%+v", e)
		}
		j := w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		if r := entry().Entries[0].Reception; r.State != "active" || r.ObservationID != w.Owner().Job(j.ID).ObservationID || !strings.Contains(r.Detail, "2 ships") {
			t.Errorf("reception %+v", r)
		}
	})
}

// An agent finds the decoder, asks for it, and reads which ships were there.
func TestR_AnAgentReadsShips(t *testing.T) {
	reading(t, func(w *testkit.World) {
		agent := w.Agent(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		type found struct {
			Next []testkit.NextAction `json:"next_actions"`
		}
		f := testkit.Use[found](agent, "aetherrf_find_signals", args{"entry_id": "ship-positions"})
		i := slices.IndexFunc(f.Next, func(n testkit.NextAction) bool {
			return n.Tool == "aetherrf_submit_scan" && n.Arguments["profile_id"] == readShips
		})
		if i < 0 {
			t.Fatalf("%+v", f)
		}
		testkit.Use[mcpSubmitted](agent, "aetherrf_submit_scan", f.Next[i].Arguments)
		w.Sleep(3 * time.Minute)
		type records struct {
			Observations []struct {
				ID    string `json:"observation_id"`
				Ships []testkit.Ship
			}
		}
		list := testkit.Use[records](agent, "aetherrf_read_observations", args{"holds": "ships"})
		if len(list.Observations) != 1 || list.Observations[0].Ships != nil {
			t.Fatalf("%+v", list)
		}
		one := testkit.Use[records](agent, "aetherrf_read_observations", args{"observation_id": list.Observations[0].ID})
		if got := one.Observations[0].Ships; len(got) != 2 || got[0].Name != "EVER DIADEM" {
			t.Errorf("%+v", got)
		}
	})
}

// What was read before ships could be read is still there, and still cannot be changed.
func TestR_OlderRecordsSurviveTheUpgrade(t *testing.T) {
	reading(t, func(w *testkit.World) {
		w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
		w.Sleep(time.Minute)
		id := w.Records()[0].ID
		w.Stop()
		if err := w.SQL(`DROP TRIGGER observations_decoded_is_immutable; DROP INDEX observations_decoded;
			ALTER TABLE observations ADD COLUMN old TEXT CHECK (old IN ('aircraft'));
			UPDATE observations SET old = decoded_kind;
			ALTER TABLE observations DROP COLUMN decoded_kind; ALTER TABLE observations RENAME COLUMN old TO decoded_kind;
			CREATE INDEX observations_decoded ON observations (decoded_kind, started_at, seq) WHERE decoded_kind IS NOT NULL;
			CREATE TRIGGER observations_decoded_is_immutable BEFORE UPDATE OF decoded_kind ON observations BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;
			PRAGMA user_version = 5`); err != nil {
			t.Fatal(err)
		}
		w.Start()
		if got := planes(w, id); len(got) != 2 {
			t.Errorf("%+v", got)
		}
		w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		if o := w.Records()[0]; o.Decoded == nil || o.Decoded.Kind != "ships" {
			t.Errorf("%+v", o)
		}
		if err := w.SQL(`UPDATE observations SET decoded_kind = 'ships'`); err == nil {
			t.Error("what a record holds can be changed")
		}
	})
}

// Made-up ships say so, and cannot be mistaken for real ones.
func TestR_SimulatedShipsAreMarked(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Mode, w.Cfg.Duties = evidence.ModeSimulation, nil
		w.Other = simulated.New(w.Now)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		o := w.Records()[0]
		got := ships(w, o.ID)
		if o.Mode != "simulation" || !strings.HasPrefix(o.Description, "Made up") || len(got) != 5 {
			t.Fatalf("%+v, %+v", o, got)
		}
		for _, s := range got {
			if !strings.HasPrefix(s.Name, "SIM") || !strings.HasPrefix(s.MMSI, "00000000") {
				t.Errorf("%+v", s)
			}
		}
	})
}
