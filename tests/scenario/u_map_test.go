package scenario

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/receiver"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type looked struct {
	Records, Senders int
	WithPosition     int        `json:"with_position"`
	LastEnded        *time.Time `json:"last_ended_at"`
}

type positions struct {
	Mode      string
	From, To  time.Time
	Omitted   int
	Looked    map[string]looked
	Positions []struct {
		Kind          string
		ObservationID string `json:"observation_id"`
		Aircraft      *testkit.Aircraft
		Ship          *testkit.Ship
	}
}

func where(w *testkit.World, q url.Values) positions {
	return testkit.Get[positions](w, "/v1/positions", q)
}

// hear makes the receiver read exactly these aircraft from now on.
func hear(w *testkit.World, list func(at evidence.Moment) []evidence.Aircraft) {
	w.Rx.Script(func(ctx context.Context, req receiver.Request) (evidence.Evidence, error) {
		e, err := w.Rx.Healthy(ctx, req)
		found := list(evidence.At(e.EndedAt))
		e.Decoded = &evidence.Decoded{Messages: 2 * len(found), Aircraft: found}
		return e, err
	})
}

func plane(address string, at evidence.Moment) evidence.Aircraft {
	return evidence.Aircraft{Address: address, AddressKind: evidence.AddressICAO, Messages: 2, FirstHeard: at, LastHeard: at, LevelDB: -20}
}

func placed(address string, at evidence.Moment, lat, lon float64) evidence.Aircraft {
	a := plane(address, at)
	a.Latitude, a.Longitude, a.PositionAt = &lat, &lon, &at
	return a
}

func readPlanes(w *testkit.World, key string) string {
	j := w.Owner().Submit(key, testkit.Scan{ProfileID: readAircraft, StartWithin: 60})
	w.Sleep(time.Minute)
	return w.Owner().Job(j.ID).ObservationID
}

// U. Someone wants to see on a map where the aircraft and ships were.
func TestU_BothKindsWithTheirRecord(t *testing.T) {
	reading(t, func(w *testkit.World) {
		air := readPlanes(w, "planes-01")
		sea := w.Owner().Submit("ships-001", shipScan())
		w.Sleep(3 * time.Minute)
		record := w.Owner().Job(sea.ID).ObservationID
		got := where(w, nil)
		if len(got.Positions) != 2 || got.Omitted != 0 || got.Mode != "hackrf" || got.To.Sub(got.From) != time.Hour {
			t.Fatalf("%+v", got)
		}
		// Newest first.
		s, a := got.Positions[0], got.Positions[1]
		if s.Kind != "ships" || s.ObservationID != record || s.Aircraft != nil || s.Ship.Name != "EVER DIADEM" || *s.Ship.Latitude != 48.38163 {
			t.Errorf("ship %+v", s)
		}
		if a.Kind != "aircraft" || a.ObservationID != air || a.Ship != nil || a.Aircraft.Callsign != "KLM1023" || a.Aircraft.PositionAt.IsZero() {
			t.Errorf("aircraft %+v", a)
		}
		// Each kind also had one that did not say where it was.
		for kind, l := range got.Looked {
			if l.Records != 1 || l.Senders != 2 || l.WithPosition != 1 || l.LastEnded == nil {
				t.Errorf("%s: %+v", kind, l)
			}
		}
		one := where(w, url.Values{"kind": {"ships"}})
		if _, both := one.Looked["aircraft"]; both || len(one.Positions) != 1 || one.Positions[0].Kind != "ships" {
			t.Errorf("only ships: %+v", one)
		}
		if n := len(w.Rx.Calls()); n != 2 {
			t.Errorf("%d receiver calls: reading positions must not use it", n)
		}
	})
}

func TestU_EachSenderIsThereOnceAtItsLastPosition(t *testing.T) {
	reading(t, func(w *testkit.World) {
		hear(w, func(at evidence.Moment) []evidence.Aircraft {
			return []evidence.Aircraft{placed("aaaaaa", at, 33.1, -118.1), placed("bbbbbb", at, 34, -119)}
		})
		first := readPlanes(w, "planes-01")
		hear(w, func(at evidence.Moment) []evidence.Aircraft {
			return []evidence.Aircraft{plane("aaaaaa", at), placed("bbbbbb", at, 34.5, -119.5)}
		})
		second := readPlanes(w, "planes-02")
		got := where(w, nil)
		if len(got.Positions) != 2 || got.Looked["aircraft"].Senders != 2 || got.Looked["aircraft"].WithPosition != 2 || got.Looked["aircraft"].Records != 2 {
			t.Fatalf("%+v", got)
		}
		b, a := got.Positions[0], got.Positions[1]
		if b.Aircraft.Address != "bbbbbb" || *b.Aircraft.Latitude != 34.5 || b.ObservationID != second {
			t.Errorf("it moved, and the map says %+v", b)
		}
		// The newer record has no position for this one, so the older one is its last, with its time.
		if a.Aircraft.Address != "aaaaaa" || *a.Aircraft.Latitude != 33.1 || a.ObservationID != first || !a.Aircraft.PositionAt.Before(b.Aircraft.PositionAt) {
			t.Errorf("without a newer position the map says %+v", a)
		}
	})
}

func TestU_NothingOnTheMapSaysWhy(t *testing.T) {
	reading(t, func(w *testkit.World) {
		got := where(w, nil)
		if l := got.Looked["aircraft"]; len(got.Positions) != 0 || len(got.Looked) != 2 || l.Records != 0 || l.LastEnded != nil {
			t.Errorf("nobody looked: %+v", got)
		}
		hear(w, func(evidence.Moment) []evidence.Aircraft { return nil })
		readPlanes(w, "planes-01")
		if l := where(w, nil).Looked["aircraft"]; l.Records != 1 || l.Senders != 0 || l.LastEnded == nil {
			t.Errorf("none was heard: %+v", l)
		}
		hear(w, func(at evidence.Moment) []evidence.Aircraft { return []evidence.Aircraft{plane("aaaaaa", at)} })
		readPlanes(w, "planes-02")
		if l := where(w, nil).Looked["aircraft"]; l.Records != 2 || l.Senders != 1 || l.WithPosition != 0 {
			t.Errorf("none said where: %+v", l)
		}
	})
}

func TestU_ThePeriodAndTheLimitAreRespected(t *testing.T) {
	reading(t, func(w *testkit.World) {
		n := 0
		hear(w, func(at evidence.Moment) []evidence.Aircraft {
			n++
			return []evidence.Aircraft{placed(fmt.Sprintf("aaaa%02d", n), at, 33, -118)}
		})
		began := w.Now()
		readPlanes(w, "planes-01")
		w.Sleep(2 * time.Hour)
		readPlanes(w, "planes-02")
		readPlanes(w, "planes-03")
		if got := where(w, nil); len(got.Positions) != 2 || got.Looked["aircraft"].Records != 2 {
			t.Errorf("the last hour: %+v", got)
		}
		all := url.Values{"from": {began.Format(time.RFC3339)}}
		if got := where(w, all); len(got.Positions) != 3 {
			t.Errorf("since the start: %+v", got)
		}
		all.Set("limit", "1")
		if got := where(w, all); len(got.Positions) != 1 || got.Omitted != 2 || got.Positions[0].Aircraft.Address != "aaaa03" || got.Looked["aircraft"].WithPosition != 3 {
			t.Errorf("one at most: %+v", got)
		}
		before := url.Values{"from": {began.Format(time.RFC3339)}, "to": {began.Add(time.Hour).Format(time.RFC3339)}}
		if got := where(w, before); len(got.Positions) != 1 || got.Positions[0].Aircraft.Address != "aaaa01" {
			t.Errorf("the first hour: %+v", got)
		}
		at := func(d time.Duration) string { return url.QueryEscape(w.Now().Add(d).Format(time.RFC3339)) }
		own := w.Owner()
		own.Refused(400, "window_too_large", "GET", "/v1/positions?from="+at(-8*24*time.Hour), "", nil)
		own.Refused(400, "invalid_parameter", "GET", "/v1/positions?from="+at(time.Hour), "", nil)
		own.Refused(400, "invalid_parameter", "GET", "/v1/positions?kind=devices", "", nil)
		own.Refused(400, "invalid_parameter", "GET", "/v1/positions?limit=1001", "", nil)
	})
}

// A session that is still running is not a record yet, and a cancelled one never becomes one.
func TestU_OnlyRecordsCount(t *testing.T) {
	reading(t, func(w *testkit.World) {
		j := w.Owner().Submit("planes-01", testkit.Scan{ProfileID: readAircraft, StartWithin: 60, Live: true})
		w.Sleep(5 * time.Second)
		if got := where(w, nil); len(got.Positions) != 0 || got.Looked["aircraft"].Records != 0 {
			t.Errorf("while it runs: %+v", got)
		}
		testkit.Want[testkit.Job](w.Owner(), 200, "POST", "/v1/jobs/"+j.ID+"/cancel", "", nil)
		w.Sleep(5 * time.Second)
		if got := where(w, nil); len(got.Positions) != 0 || got.Looked["aircraft"].Records != 0 {
			t.Errorf("after cancelling it: %+v", got)
		}
	})
}
