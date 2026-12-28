package scenario

import (
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/evidence"
	kinds "github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type outlinePoint struct {
	From   int64    `json:"from_hz"`
	To     int64    `json:"to_hz"`
	Low    *float64 `json:"low_db"`
	Middle *float64 `json:"middle_db"`
	High   *float64 `json:"high_db"`
}

type outline struct {
	From    int64   `json:"from_hz"`
	To      int64   `json:"to_hz"`
	Width   float64 `json:"bin_width_hz"`
	Bins    int
	Missing int      `json:"bins_without_data"`
	Per     int      `json:"bins_per_point"`
	Middle  *float64 `json:"middle_db"`
	Points  []outlinePoint
}

type blind struct {
	State, Reason string
	From, To      time.Time
}

type levels struct {
	ProfileID string `json:"profile_id"`
	Scans     int
	LeftOut   int      `json:"scans_left_out"`
	Latest    *float64 `json:"latest_db"`
	Low       *float64 `json:"usual_low_db"`
	Points    []struct {
		From, To          time.Time
		Scans             int
		Low, Middle, High float64
		ObservationID     string `json:"observation_id"`
	}
	Jumps []struct {
		At     time.Time
		FromDB float64 `json:"from_db"`
		ToDB   float64 `json:"to_db"`
	}
	Gaps    []blind
	Summary string
}

type explained struct {
	Case, Summary string
	Band          *struct{ Type string }
	Guide         *struct{ Look string }
	Abilities     []struct {
		What, Detail string
		Possible     bool
		Hz           int64  `json:"frequency_hz"`
		ProfileID    string `json:"profile_id"`
	}
	Processing []string
	Entries    []struct{ ID string }
	Records    []struct {
		ObservationID string `json:"observation_id"`
		Here          *bool  `json:"signal_here"`
	}
}

func (e explained) can(what string) bool {
	for _, a := range e.Abilities {
		if a.What == what {
			return a.Possible
		}
	}
	return false
}

func explain(w *testkit.World, hz int64) explained {
	w.T.Helper()
	return testkit.Get[explained](w, fmt.Sprintf("/v1/frequencies/%d", hz), nil)
}

// W. A long spectrum becomes a short outline that loses no peak and hides no hole.
func TestW_AnOutlineKeepsPeaksAndHoles(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(30 * time.Second)
		path := "/v1/observations/" + w.Records()[0].ID + "/spectrum/outline"
		calls := len(w.Rx.Calls())
		o := testkit.Get[outline](w, path, url.Values{"points": {"10"}})
		if o.From != 88_000_000 || o.To != 108_000_000 || o.Bins != 200 || o.Per != 20 || len(o.Points) != 10 || o.Missing != 0 || o.Middle == nil {
			t.Fatalf("%+v", o)
		}
		top := slices.IndexFunc(o.Points, func(p outlinePoint) bool {
			return *p.High > *o.Middle+20
		})
		if top != 5 || *o.Points[5].Middle > *o.Middle+5 {
			t.Errorf("the peak at 98.05 MHz: %+v", o.Points)
		}
		// A smaller range shows single bins.
		o = testkit.Get[outline](w, path, url.Values{"from_hz": {"98000000"}, "to_hz": {"98500000"}})
		if o.Per != 1 || o.Bins != 5 || o.From != 98_000_000 || o.To != 98_500_000 {
			t.Errorf("%+v", o)
		}
		for _, q := range []url.Values{
			{"from_hz": {"99000000"}, "to_hz": {"98000000"}}, {"from_hz": {"200000000"}}, {"points": {"201"}}, {"points": {"0"}},
		} {
			testkit.GetStatus[testkit.Problem](w, 400, path, q)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("an outline used the receiver")
		}
	})
}

func TestW_LevelsNameTheirJumpsAndGaps(t *testing.T) {
	world(t, func(w *testkit.World) {
		jumping(w, []int64{90_150_000}, []int64{94_950_000})
		w.Start()
		w.Sleep(80 * time.Minute)
		w.Stop()
		w.Sleep(20 * time.Minute)
		w.Start()
		defer w.Stop()
		w.Sleep(5 * time.Minute)
		calls := len(w.Rx.Calls())
		l := testkit.Get[levels](w, "/v1/frequencies/94950000/levels", url.Values{"points": {"200"}})
		if l.ProfileID != "fm_baseline" || l.Scans < 80 || l.LeftOut != 0 || l.Latest == nil || l.Low == nil || l.Summary == "" {
			t.Fatalf("%+v", l)
		}
		if len(l.Jumps) < 2 || l.Jumps[0].FromDB-l.Jumps[0].ToDB != 30 || l.Jumps[1].ToDB-l.Jumps[1].FromDB != 30 {
			t.Errorf("jumps %+v", l.Jumps)
		}
		i := slices.IndexFunc(l.Gaps, func(g blind) bool {
			return g.State == "station_offline"
		})
		if i < 0 || l.Gaps[i].Reason != "planned_shutdown" || l.Gaps[i].To.Sub(l.Gaps[i].From).Round(time.Minute) != 20*time.Minute {
			t.Fatalf("gaps %+v", l.Gaps)
		}
		n := 0
		for k, p := range l.Points {
			n += p.Scans
			if p.From.Before(l.Gaps[i].To) && p.To.After(l.Gaps[i].From) {
				t.Errorf("a point reaches into the gap: %+v", p)
			}
			if k > 0 && p.From.Before(l.Points[k-1].To) {
				t.Errorf("points overlap at %d", k)
			}
		}
		if n != l.Scans {
			t.Errorf("the points hold %d of %d scans", n, l.Scans)
		}
		if few := testkit.Get[levels](w, "/v1/frequencies/94950000/levels", url.Values{"points": {"5"}}); len(few.Points) > 5 || few.Scans != l.Scans {
			t.Errorf("%+v", few)
		}
		if len(w.Rx.Calls()) != calls {
			t.Error("reading levels used the receiver")
		}
	})
}

// Levels that were measured with other settings cannot be compared, and nobody having looked
// is an answer of its own.
func TestW_LevelsAreComparableOrLeftOut(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		none := testkit.Get[levels](w, "/v1/frequencies/94950000/levels", nil)
		if none.Scans != 0 || none.ProfileID != "" || none.Latest != nil || len(none.Points) != 0 || !strings.Contains(none.Summary, "Nobody scanned") {
			t.Errorf("%+v", none)
		}
		for i := range 3 {
			w.Owner().Submit(fmt.Sprintf("scan-%04d", i), testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
			w.Sleep(time.Minute)
		}
		w.Owner().Submit("scan-wide", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60, BinWidthHz: 200_000})
		w.Sleep(time.Minute)
		l := testkit.Get[levels](w, "/v1/frequencies/94950000/levels", nil)
		if l.Scans != 1 || l.LeftOut != 3 || l.Low != nil {
			t.Errorf("%+v", l)
		}
		week := testkit.Stamp(w.Now().Add(-8 * 24 * time.Hour))
		if p := testkit.GetStatus[testkit.Problem](w, 400, "/v1/frequencies/94950000/levels", url.Values{"from": {week}}); p.Code != "window_too_large" {
			t.Errorf("%+v", p)
		}
	})
}

// Whatever the frequency, the answer says how much is known and claims no more.
func TestW_EveryFrequencyHasAnAnswer(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		for hz, want := range map[int64]string{
			1_090_000_000: "messages", 161_975_000: "messages", 433_920_000: "messages", 98_500_000: "sound", 162_550_000: "sound",
			850_000_000: "levels", 978_000_000: "levels", 1_450_000_000: "unknown", 999_999: "out_of_range", 6_000_000_000: "out_of_range", 0: "out_of_range",
		} {
			if e := explain(w, hz); e.Case != want {
				t.Errorf("%d is %s, want %s: %s", hz, e.Case, want, e.Summary)
			}
		}
		at := []int64{}
		for _, b := range bands.Plan {
			at = append(at, b.FromHz-1, b.FromHz, (b.FromHz+b.ToHz)/2, b.ToHz-1, b.ToHz)
		}
		for _, e := range kinds.Entries {
			at = append(at, (e.FromHz+e.ToHz)/2)
		}
		for _, hz := range at {
			e := explain(w, hz)
			reach := hz >= 1_000_000 && hz < 6_000_000_000
			known := reach && bands.At(hz).Type != bands.Unknown
			abilities := 3 // Television and the space station's pictures have a fourth. Nothing in this station can receive it.
			if _, pictures := bands.PicturesAt(hz); pictures || known && bands.At(hz).Type == bands.TVBroadcast {
				abilities++
			}
			if (e.Case == "out_of_range") == reach || (e.Band != nil) != known || (e.Guide != nil) != reach || e.can("measure") != reach || len(e.Abilities) != abilities {
				t.Errorf("%d: %+v", hz, e)
			}
			if e.can("watch") || e.can("receive_pictures") || e.can("listen") != (e.Case == "sound") || e.can("read_messages") != (e.Case == "messages") || reach == (len(e.Processing) == 0) {
				t.Errorf("%d: %+v", hz, e)
			}
			for _, a := range e.Abilities {
				if a.What == "listen" && a.Possible && !bands.Playable(a.Hz) {
					t.Errorf("%d: %d cannot be played", hz, a.Hz)
				}
			}
		}
		if len(w.Rx.Calls()) != 0 {
			t.Error("explaining used the receiver")
		}
	})
}

func TestW_AFrequencyLeadsToItsRecords(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		w.Sleep(10 * time.Minute)
		e := explain(w, 98_050_000)
		if len(e.Records) != 5 || e.Records[0].ObservationID != w.Records()[0].ID || e.Records[0].Here == nil || !*e.Records[0].Here {
			t.Errorf("%+v", e.Records)
		}
		if e = explain(w, 90_000_000); len(e.Records) != 5 || *e.Records[0].Here {
			t.Errorf("no signal there: %+v", e.Records)
		}
		if e = explain(w, 850_000_000); len(e.Records) != 0 {
			t.Errorf("never scanned: %+v", e.Records)
		}
	})
}

type processing struct {
	ID, Title, About string
	Steps            []struct {
		ID, Title, Plain, Technical, Loses string
		Wrong                              string `json:"can_go_wrong"`
		Numbers                            []struct {
			Name, Unit string
			Value      float64
		}
	}
}

func TestW_TheProcessingIsDescribed(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		type list struct{ Processes []processing }
		all := testkit.Get[list](w, "/v1/processing", nil).Processes
		if len(all) != 8 {
			t.Fatalf("%d processes", len(all))
		}
		for _, p := range all {
			one := testkit.Get[list](w, "/v1/processing", url.Values{"id": {p.ID}}).Processes
			if len(one) != 1 || one[0].ID != p.ID || len(p.Steps) < 3 {
				t.Errorf("%+v", one)
			}
			for _, s := range p.Steps {
				for _, n := range s.Numbers {
					if n.Name == "" || math.IsNaN(n.Value) {
						t.Errorf("%s/%s: %+v", p.ID, s.ID, n)
					}
				}
			}
		}
		testkit.GetStatus[testkit.Problem](w, 400, "/v1/processing", url.Values{"id": {"magic"}})
	})
}

// W. An agent answers a question about a frequency without the receiver.
func TestW_AnAgentLooksThingsUp(t *testing.T) {
	world(t, func(w *testkit.World) {
		jumping(w, []int64{90_150_000}, []int64{94_950_000})
		w.Start()
		defer w.Stop()
		w.Sleep(80 * time.Minute)
		reader := w.Agent(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		calls, dump := len(w.Rx.Calls()), len(w.Events())
		e := testkit.Use[struct {
			explained
			Next []testkit.NextAction `json:"next_actions"`
		}](reader, "aetherrf_explain_frequency", args{"frequency_hz": 94_900_000})
		if e.Case != "sound" || !suggests(e.Next, "aetherrf_read_history") || !suggests(e.Next, "aetherrf_read_processing") || suggests(e.Next, "aetherrf_submit_scan") {
			t.Errorf("%+v", e)
		}
		h := testkit.Use[struct {
			levels
			Total int `json:"jumps_total"`
		}](reader, "aetherrf_read_history", args{"frequency_hz": 94_950_000})
		if len(h.Points) == 0 || len(h.Points) > 48 || h.Total < 2 {
			t.Errorf("%+v", h)
		}
		if o := testkit.Use[outline](reader, "aetherrf_read_spectrum", args{"observation_id": w.Records()[0].ID}); len(o.Points) != 50 {
			t.Errorf("%+v", o)
		}
		if p := testkit.Use[processing](reader, "aetherrf_read_processing", args{"id": "changes"}); p.ID != "changes" || len(p.Steps) == 0 {
			t.Errorf("%+v", p)
		}
		reader.UseRefused("not_found", "aetherrf_read_spectrum", args{"observation_id": "obs_unknown"})
		if len(w.Rx.Calls()) > calls+1 || len(w.Events()) > dump+2 {
			t.Error("looking things up did something")
		}
	})
}

// A receiver that failed did not find silence.
func TestW_AFaultIsNoSilence(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		w.Rx.Fail(evidence.HardwareFault, "device_not_found")
		w.Owner().Submit("scan-0001", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		w.Sleep(time.Minute)
		l := testkit.Get[levels](w, "/v1/frequencies/98500000/levels", nil)
		if l.Scans != 0 || !slices.ContainsFunc(l.Gaps, func(g blind) bool {
			return g.State == "hardware_fault"
		}) {
			t.Errorf("a fault is no silence: %+v", l)
		}
	})
}
