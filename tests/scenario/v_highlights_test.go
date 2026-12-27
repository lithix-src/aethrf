package scenario

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type highlight struct {
	ID, Kind, Weight, Title, Plain, Technical, Basis string

	Sources    []struct{ Path, Pointer string }
	CannotTell string `json:"cannot_tell"`
	Hz         int64  `json:"frequency_hz"`
	Actions    []string
	Sender     *struct {
		Kind  string
		Index int
	}
	Review *review
}

type review struct {
	ObservationID string    `json:"observation_id"`
	At            time.Time `json:"reviewed_at"`
	Note          string
}

type highlighted struct {
	ObservationID string `json:"observation_id"`
	Complete      bool
	Why           string `json:"incomplete_because"`
	Summary       string
	Highlights    []highlight
}

func (h highlighted) find(kind string) *highlight {
	if i := slices.IndexFunc(h.Highlights, func(x highlight) bool { return x.Kind == kind }); i >= 0 {
		return &h.Highlights[i]
	}
	return nil
}

func (h highlighted) kinds() string {
	var out []string
	for _, x := range h.Highlights {
		out = append(out, x.Kind)
	}
	return strings.Join(out, " ")
}

// at follows a JSON Pointer.
func at(doc any, pointer string) (any, bool) {
	for _, step := range strings.Split(pointer, "/")[1:] {
		switch v := doc.(type) {
		case map[string]any:
			next, ok := v[step]
			if !ok {
				return nil, false
			}
			doc = next
		case []any:
			i, err := strconv.Atoi(step)
			if err != nil || i >= len(v) {
				return nil, false
			}
			doc = v[i]
		default:
			return nil, false
		}
	}
	return doc, true
}

// highlights reads those of a record. Whatever they say, they must follow the rules: unique
// IDs, what deserves a look first, and sources that lead somewhere.
func highlights(w *testkit.World, id string) highlighted {
	w.T.Helper()
	calls := len(w.Rx.Calls())
	h := testkit.Get[highlighted](w, "/v1/observations/"+id+"/highlights", nil)
	if h.ObservationID != id || h.Complete != (h.Why == "") || h.Summary == "" {
		w.T.Errorf("%+v", h)
	}
	seen, rank := map[string]bool{}, 0
	for _, x := range h.Highlights {
		if seen[x.ID] {
			w.T.Errorf("%s twice", x.ID)
		}
		seen[x.ID] = true
		r := slices.Index([]string{"look", "notable", "context"}, x.Weight)
		if r < rank {
			w.T.Errorf("%s is out of order: %s", x.ID, h.kinds())
		}
		rank = r
		for _, s := range x.Sources {
			var doc any
			code, body := w.Owner().Call("GET", s.Path, "", nil)
			if err := json.Unmarshal(body, &doc); code != 200 || err != nil {
				w.T.Errorf("%s: %s answers %d", x.ID, s.Path, code)
				continue
			}
			if _, ok := at(doc, s.Pointer); !ok {
				w.T.Errorf("%s: %s has no %s", x.ID, s.Path, s.Pointer)
			}
		}
	}
	if len(w.Rx.Calls()) != calls {
		w.T.Error("reading highlights used the receiver")
	}
	return h
}

func toReview(w *testkit.World, query string) (kinds []string, examined int) {
	w.T.Helper()
	type page struct {
		Examined int `json:"records_examined"`
		Items    []struct{ Highlight highlight }
	}
	p := testkit.Want[page](w.Owner(), 200, "GET", "/v1/highlights"+query, "", nil)
	for _, i := range p.Items {
		if i.Highlight.Weight != "look" || i.Highlight.Review != nil {
			w.T.Errorf("nothing to review: %+v", i.Highlight)
		}
		kinds = append(kinds, i.Highlight.Kind)
	}
	return kinds, p.Examined
}

// V. Someone opens a record and wants to know what matters in it.
func TestV_AScanSaysWhatStandsOut(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		carriers(w, 90_150_000, 94_950_000)
		w.Sleep(5 * time.Minute)
		young := highlights(w, w.Records()[0].ID)
		if x := young.find("usual_unknown"); x == nil || x.Weight != "context" || !young.Complete {
			t.Errorf("a young station: %s", young.kinds())
		}
		w.Sleep(20 * time.Minute)
		same := highlights(w, w.Records()[0].ID)
		if same.find("as_usual") == nil || same.find("unexplained_change") != nil {
			t.Errorf("nothing changed: %s", same.kinds())
		}
		if x := same.find("strongest_signal"); x == nil || x.Hz == 0 || x.Basis != "measured" || !strings.Contains(x.CannotTell, "transmit") {
			t.Errorf("strongest %+v", x)
		}

		carriers(w, 90_150_000, 94_950_000, 98_550_000)
		w.Sleep(2 * time.Minute)
		h := highlights(w, w.Records()[0].ID)
		x := h.Highlights[0]
		if x.Kind != "unexplained_change" || x.Weight != "look" || x.Basis != "compared" || x.Hz != 98_550_000 || !strings.Contains(h.Summary, "1") {
			t.Fatalf("%+v", h)
		}
		// The two agree, because one is made from the other.
		if c := getChanges(w, h.ObservationID, ""); len(c.Changes) != 1 || !strings.Contains(x.Plain, c.Changes[0].Detail) || !slices.Equal(x.Actions, c.Changes[0].Actions) {
			t.Errorf("%+v does not say what the changes say: %+v", x, c.Changes)
		}
		// Two depths, and what does not follow from it.
		if !strings.Contains(x.Technical, "dB") || x.Technical == x.Plain || x.CannotTell == "" {
			t.Errorf("%+v", x)
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/obs_missing/highlights", "", nil)
	})
}

func TestV_WhatIsMissingIsNamed(t *testing.T) {
	world(t, func(w *testkit.World) {
		labels(w)
		w.Cfg.Retention.Spectra = time.Hour
		w.Start()
		defer w.Stop()
		scanAll(w)
		gap, listen := "", ""
		for _, o := range w.Records() {
			switch o.Profile.ID {
			case "gap":
				gap = o.ID
			case "listen":
				listen = o.ID
			}
		}
		if h := highlights(w, gap); !h.Complete || h.find("unknown_signal") == nil || h.find("unknown_signal").Basis != "band_plan" {
			t.Errorf("a signal that no band explains: %+v", h)
		}
		if h := highlights(w, listen); !h.Complete || h.find("station_heard") == nil && h.find("only_static") == nil {
			t.Errorf("a recording: %s", h.kinds())
		}
		w.Sleep(3 * time.Hour)
		if h := highlights(w, gap); h.Complete || !strings.Contains(h.Why, "spectrum") || h.find("as_usual") != nil || h.find("usual_unknown") != nil {
			t.Errorf("without its spectrum: %+v", h)
		}
	})
}

// How it was measured can matter more than what was measured.
func TestV_SettingsAndProblemsAreHighlighted(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		carriers(w)
		quiet := highlights(w, scan(w, "scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60}))
		x := quiet.find("nothing_stood_out")
		if x == nil || x.Weight != "context" || !strings.Contains(x.CannotTell, "nothing is there") || quiet.find("manual_settings") != nil {
			t.Errorf("a quiet band: %+v", quiet)
		}
		w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
			e, err := w.Rx.Healthy(ctx, req)
			lost := 3
			e.Dropouts = &lost
			return e, err
		})
		loud := highlights(w, scan(w, "scan-0002", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60, Gains: &profile.Gains{LNAGainDB: 16, VGAGainDB: 20, AmpEnabled: true, BiasTeeEnabled: true}}))
		for kind, weight := range map[string]string{"samples_lost": "look", "amplifier_on": "notable", "antenna_power_on": "notable", "manual_settings": "context"} {
			if x := loud.find(kind); x == nil || x.Weight != weight || x.Basis != "recorded" {
				t.Errorf("%s: %+v", kind, x)
			}
		}
	})
}

func TestV_TimeWithoutWatchingIsNamed(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		w.Sleep(5 * time.Minute)
		if h := highlights(w, w.Records()[0].ID); h.find("blind_before") != nil {
			t.Errorf("before the first start is not blind: %+v", h.find("blind_before"))
		}
		w.Stop()
		w.Sleep(20 * time.Minute)
		w.Start()
		defer w.Stop()
		w.Sleep(2 * time.Minute)
		if x := highlights(w, w.Records()[0].ID).find("blind_before"); x == nil || !strings.Contains(x.Plain, "20 minutes") {
			t.Errorf("%+v", x)
		}
	})
}

// decoded lets the next readings hear exactly this.
func decoded(w *testkit.World, d evidence.Decoded) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := w.Rx.Healthy(ctx, req)
		if req.Profile.Reading() != nil {
			e.Decoded = &d
		}
		return e, err
	})
}

func readOnce(w *testkit.World, key, recipe string) highlighted {
	w.T.Helper()
	j := w.Owner().Submit(key, testkit.Scan{ProfileID: recipe, StartWithin: 60})
	w.Sleep(5 * time.Minute)
	return highlights(w, w.Owner().Job(j.ID).ObservationID)
}

func TestV_WhatSendersSaid(t *testing.T) {
	reading(t, func(w *testkit.World) {
		now := evidence.At(w.Now())
		plane := func(address string, feet int, knots float64) evidence.Aircraft {
			flying := false
			return evidence.Aircraft{Address: address, AddressKind: evidence.AddressICAO, OnGround: &flying, AltitudeFt: &feet, SpeedKt: &knots, Messages: 5, FirstHeard: now, LastHeard: now}
		}
		decoded(w, evidence.Decoded{Messages: 10, Aircraft: []evidence.Aircraft{plane("aaaaaa", 12_000, 480), plane("bbbbbb", 39_000, 300)}})
		h := readOnce(w, "planes-01", readAircraft)
		if x := h.find("highest_aircraft"); x == nil || x.Sender == nil || x.Sender.Index != 1 || x.Basis != "sender_said" || !strings.Contains(x.Technical, "39") {
			t.Errorf("highest %+v", x)
		}
		if x := h.find("fastest_aircraft"); x == nil || x.Sender.Index != 0 {
			t.Errorf("fastest %+v", x)
		}
		if x := h.find("no_position"); x == nil {
			t.Error("nobody said where they are, and nothing says so")
		}

		ship := func(mmsi, kind, status string) evidence.Ship {
			return evidence.Ship{MMSI: mmsi, Kind: kind, Status: status, Messages: 5, FirstHeard: now, LastHeard: now}
		}
		decoded(w, evidence.Decoded{Messages: 10, Ships: []evidence.Ship{ship("970010119", evidence.EmergencyDevice, ""), ship("351759000", evidence.ShipClassA, "aground")}})
		h = readOnce(w, "ships-001", "find-ship-messages")
		if x := h.find("emergency_beacon"); x == nil || x.Weight != "look" || !strings.Contains(x.Plain, "test") || !strings.Contains(x.CannotTell, "danger") {
			t.Errorf("a beacon is not an emergency: %+v", x)
		}
		if x := h.find("ship_in_trouble"); x == nil || x.Weight != "look" || !strings.Contains(x.Plain, "by hand") {
			t.Errorf("aground: %+v", x)
		}

		decoded(w, evidence.Decoded{HeardOnce: 1, Messages: 1, Aircraft: []evidence.Aircraft{}})
		h = readOnce(w, "planes-02", readAircraft)
		if x := h.find("none_heard"); x == nil || x.Weight != "context" || !strings.Contains(x.CannotTell, "nothing") {
			t.Errorf("none heard: %+v", h)
		}
	})
}

func TestV_CodesStayOut(t *testing.T) {
	reading(t, func(w *testkit.World) {
		h := readOnce(w, "sensors-1", readSensors)
		if h.find("codes_withheld") == nil || h.find("battery_low") == nil {
			t.Errorf("%s", h.kinds())
		}
		_, body := w.Do("GET", "/v1/observations/"+h.ObservationID+"/highlights", nil)
		noCodes(t, "the highlights", string(body))
	})
}
