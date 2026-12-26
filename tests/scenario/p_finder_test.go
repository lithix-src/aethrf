package scenario

import (
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type found struct {
	ID, Source, Title, Group, Rank, Antenna, View, Output, Ease string
	From                                                        int64 `json:"from_hz"`
	To                                                          int64 `json:"to_hz"`
	Reception                                                   struct {
		State, Detail string
		ObservationID string `json:"observation_id"`
		Signals       int
		StrongestHz   int64 `json:"strongest_hz"`
	}
	Recipe struct {
		ID, Source string
		Sweep      *profile.Sweep `json:"spectrum_sweep"`
	}
}

type finder struct {
	Antenna struct {
		Name    string
		From    int64 `json:"from_hz"`
		To      int64 `json:"to_hz"`
		Assumed bool
	}
	Check struct {
		ProfileID     string `json:"profile_id"`
		Detail        string
		ObservationID string `json:"observation_id"`
		With          int    `json:"ranges_with_signals"`
	}
	Entries []found
}

const check = "reception-check"

func find(w *testkit.World, q string) finder {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	return testkit.Get[finder](w, "/v1/finder", v)
}

func (f finder) entry(t *testing.T, id string) found {
	t.Helper()
	i := slices.IndexFunc(f.Entries, func(e found) bool { return e.ID == id })
	if i < 0 {
		t.Fatalf("no entry %s", id)
	}
	return f.Entries[i]
}

// O. Someone picks what they want to receive, and need not know frequencies.
func TestP_EveryEntrySaysHowToLookForIt(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		w.Start()
		defer w.Stop()
		f := find(w, "")
		if len(f.Entries) < 40 || f.Entries[0].Rank != "good_start" || f.Check.ProfileID != check || f.Check.ObservationID != "" {
			t.Errorf("%d entries, check %+v", len(f.Entries), f.Check)
		}
		if a := f.Antenna; a.Name != "ANT500" || a.From != 75e6 || a.To != 1e9 || !a.Assumed {
			t.Errorf("antenna %+v", a)
		}
		low, high := int64(1e10), int64(0)
		for _, e := range f.Entries {
			low, high = min(low, e.From), max(high, e.To)
			if e.Source == "own" {
				continue
			}
			s := e.Recipe.Sweep
			if e.Recipe.ID != "find-"+e.ID || e.Recipe.Source != "built_in" || s == nil || s.StartHz > e.From || s.StopHz < e.To || s.Gains.AmpEnabled || s.Gains.BiasTeeEnabled {
				t.Errorf("%s: recipe %+v", e.ID, e.Recipe)
			}
			if e.Reception.State != "not_checked" {
				t.Errorf("%s: %+v before anything was measured", e.ID, e.Reception)
			}
			if e.View == "messages" && !strings.Contains(e.Output, "not") {
				t.Errorf("%s promises a decoder: %q", e.ID, e.Output)
			}
			if e.View == "player" && e.ID != "fm-radio" && e.ID != "weather-radio" {
				t.Errorf("%s would be played", e.ID)
			}
		}
		if low > 1e6 || high < 6e9 {
			t.Errorf("covers %d to %d Hz", low, high)
		}
		if n := len(w.Rx.Calls()); n != 0 {
			t.Errorf("reading used the receiver %d times", n)
		}
	})
}

func TestP_SearchByNameAndFrequency(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		for q, want := range map[string]string{
			"ships": "ship-positions", "AIS": "ship-positions", "1090": "aircraft-positions", "1090 MHz": "aircraft-positions",
			"1.42 GHz": "hydrogen-line", "162.55": "weather-radio", "lora": "lora", "garage": "remotes-315", "98500 kHz": "fm-radio",
		} {
			if !slices.ContainsFunc(find(w, q).Entries, func(e found) bool { return e.ID == want }) {
				t.Errorf("%q does not find %s", q, want)
			}
		}
		if got := find(w, "submarine sandwich").Entries; len(got) != 0 {
			t.Errorf("found %+v", got)
		}
		for _, e := range find(w, "1090").Entries {
			if e.From > 1090e6 || e.To <= 1090e6 {
				t.Errorf("%s does not hold 1090 MHz", e.ID)
			}
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/finder?q=", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/finder?colour=red", "", nil)
	})
}

func TestP_AnEntryCanBeScannedWatchedAndRepeated(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		carriers(w, 98_500_000)
		w.Start()
		defer w.Stop()
		owner := w.Owner()
		j := owner.Submit("find-0001", testkit.Scan{ProfileID: "find-fm-radio", StartWithin: 60})
		w.Sleep(30 * time.Second)
		if j = owner.Job(j.ID); j.State != "succeeded" {
			t.Fatalf("job %+v", j)
		}
		if o := w.Observations()[0]; o.Profile.ID != "find-fm-radio" || o.ConfigSource != "profile_default" {
			t.Errorf("observation %+v", o)
		}
		e := find(w, "").entry(t, "fm-radio")
		if r := e.Reception; e.Rank != "active_now" || r.State != "active" || r.Signals != 1 || r.ObservationID != j.ObservationID || r.StrongestHz < 98_400_000 || r.StrongestHz > 98_600_000 {
			t.Errorf("FM %+v", e)
		}
		testkit.Want[any](owner, 200, "GET", "/v1/profiles/find-fm-radio/estimate", "", nil)
		testkit.Want[any](owner, 200, "PUT", "/v1/admin/duties/fm-again", "", map[string]any{"profile_id": "find-fm-radio", "cadence_seconds": 600})
		on := owner.Submit("find-live", testkit.Scan{ProfileID: "find-sensors-433", StartWithin: 60, Live: true})
		w.Sleep(5 * time.Second)
		if on = owner.Job(on.ID); on.State != "running" {
			t.Errorf("live %+v", on)
		}
		finish(t, owner, on.ID)
	})
}

// An upgrade gives nobody new ranges. The owner grants them with one word.
func TestP_OtherClientsNeedPermission(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		scan := testkit.Scan{ProfileID: "find-fm-radio", StartWithin: 60}
		old := w.As(w.Enroll("old", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		old.Refused(403, "forbidden", "POST", "/v1/jobs", "find-0001", scan)
		testkit.Want[any](old, 200, "GET", "/v1/finder", "", nil)
		scout := w.As(w.Enroll("scout", "standalone", []string{"observe", "submit"}, []string{"finder"}).Secret)
		scout.Submit("find-0001", scan)
		scout.Submit("find-0002", testkit.Scan{ProfileID: check, StartWithin: 60})
		scout.Refused(403, "forbidden", "POST", "/v1/jobs", "find-0003", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60})
		scout.Refused(400, "invalid_parameter", "POST", "/v1/jobs", "find-0004", testkit.Scan{ProfileID: "find-treasure", StartWithin: 60})

		broker := w.As(w.Enroll("agents", "broker", []string{"observe", "submit"}, []string{"finder"}).Secret)
		r := testkit.ForRun("r1", "submit")
		broker.Refused(403, "forbidden", "POST", "/v1/grants", "mint-0001", r)
		r.Profiles = []string{"find-weather-radio"}
		agent := w.As(broker.Mint("mint-0002", r).Token)
		agent.Submit("find-0001", testkit.Scan{ProfileID: "find-weather-radio", StartWithin: 60})
		agent.Refused(403, "forbidden", "POST", "/v1/jobs", "find-0002", scan)
	})
}

func TestP_TheReceptionCheckFindsWhatIsOnTheAir(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		carriers(w, 98_500_000, 162_550_000, 2_437_000_000)
		w.Start()
		defer w.Stop()
		w.Owner().Submit("check-0001", testkit.Scan{ProfileID: check, StartWithin: 60})
		w.Sleep(30 * time.Second)
		f := find(w, "")
		if f.Check.ObservationID == "" || f.Check.With < 3 || f.Check.Detail == "" {
			t.Errorf("check %+v", f.Check)
		}
		for id, want := range map[string]string{"fm-radio": "active", "weather-radio": "active", "wifi-24": "active", "television-uhf": "nothing", "aircraft-positions": "nothing"} {
			if got := f.entry(t, id).Reception.State; got != want {
				t.Errorf("%s is %s, want %s", id, got, want)
			}
		}
		if f.Entries[0].Rank != "active_now" {
			t.Errorf("first is %+v", f.Entries[0])
		}
		if d := f.entry(t, "television-uhf").Reception.Detail; !strings.Contains(d, "with this setup") {
			t.Errorf("nothing received reads %q", d)
		}
		w.Sleep(2 * time.Hour)
		if e := find(w, "").entry(t, "fm-radio"); e.Reception.State != "earlier" || e.Rank == "active_now" {
			t.Errorf("two hours later %+v", e)
		}
		carriers(w)
		w.Owner().Submit("check-0002", testkit.Scan{ProfileID: check, StartWithin: 60})
		w.Sleep(30 * time.Second)
		f = find(w, "")
		if f.entry(t, "fm-radio").Reception.State != "earlier" || f.Check.With != 0 || !strings.Contains(f.Check.Detail, "antenna") {
			t.Errorf("after a silent check: %+v", f.Check)
		}
	})
}

func TestP_AnotherAntennaStartsAfresh(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Duties = nil
		carriers(w, 98_500_000)
		w.Start()
		defer func() { w.Stop() }()
		const path = "/v1/admin/antenna"
		owner := w.Owner()
		owner.Submit("check-0001", testkit.Scan{ProfileID: check, StartWithin: 60})
		w.Sleep(30 * time.Second)
		discone := map[string]any{"name": "Discone on the roof", "from_hz": 25_000_000, "to_hz": 1_300_000_000}
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe"}, nil).Secret)
		reader.Refused(403, "forbidden", "PUT", path, "", discone)
		owner.Refused(400, "invalid_parameter", "PUT", path, "", map[string]any{"name": "Backwards", "from_hz": 2e9, "to_hz": 1e9})
		testkit.Want[any](owner, 200, "PUT", path, "", discone)
		testkit.Want[any](owner, 200, "PUT", path, "", discone)
		w.Stop()
		w.Start()
		f := find(w, "")
		if f.Antenna.Name != "Discone on the roof" || f.Antenna.Assumed || f.Check.ObservationID != "" || f.entry(t, "fm-radio").Reception.State != "not_checked" {
			t.Errorf("antenna %+v, check %+v", f.Antenna, f.Check)
		}
		if a, b := f.entry(t, "cb-radio").Antenna, f.entry(t, "wifi-24").Antenna; a != "fits" || b != "outside" {
			t.Errorf("CB %s, Wi-Fi %s", a, b)
		}
		if e := w.Events("antenna.changed"); len(e) != 1 || e[0].ClientID != "owner" {
			t.Errorf("events %+v", e)
		}
		if n := len(w.Rx.Calls()); n != 1 {
			t.Errorf("%d calls, but only the check needs the receiver", n)
		}
	})
}

func TestP_OwnRecipesAreEntriesAndNamesAreReserved(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		testkit.Want[any](w.Owner(), 200, "PUT", "/v1/admin/profiles/close_look", "", recipe(16))
		if e := find(w, "close look").entry(t, "close_look"); e.Source != "own" || e.Recipe.ID != "close_look" || e.Recipe.Source != "api" || e.From != 97_000_000 {
			t.Errorf("own entry %+v", e)
		}
		for _, id := range []string{"find-fm-radio", "find-mine", "finder", check} {
			w.Owner().Refused(409, "invalid_state", "PUT", "/v1/admin/profiles/"+id, "", recipe(16))
		}
	})
}

func TestP_RecordsCanBeFoundByFrequency(t *testing.T) {
	world(t, func(w *testkit.World) {
		labels(w)
		w.Start()
		defer w.Stop()
		scanAll(w)
		for q, want := range map[string]string{
			"signal_from_hz=433000000&signal_to_hz=434000000": "sensors",
			"signal_from_hz=384000000&signal_to_hz=386000000": "gap",
			"signal_from_hz=1&signal_to_hz=2":                 "",
		} {
			v, err := url.ParseQuery(q)
			if err != nil {
				t.Fatal(err)
			}
			if got := matching(w, v); got != want {
				t.Errorf("%s: %q, want %q", q, got, want)
			}
		}
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations?signal_from_hz=5", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations?signal_from_hz=5&signal_to_hz=5", "", nil)
	})
}
