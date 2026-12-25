package scenario

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/testkit"
)

type changes struct {
	State    string
	Compared struct {
		Kind   string
		Scans  int
		Needed int    `json:"scans_needed"`
		ID     string `json:"observation_id"`
	} `json:"compared_with"`
	Summary   string
	Unchanged int `json:"unchanged_signals"`
	Changes   []struct {
		Subject, Kind, Reason, Detail, Type string
		Explained                           bool
		Hz                                  int64 `json:"frequency_hz"`
		Seen                                *int  `json:"seen_in"`
		Since                               time.Time
		Unwatched                           *struct{ From, To time.Time }
		Actions                             []string
	}
}

func getChanges(w *testkit.World, id, baseline string) changes {
	q := url.Values{}
	if baseline != "" {
		q.Set("baseline_id", baseline)
	}
	return testkit.Get[changes](w, "/v1/observations/"+id+"/changes", q)
}

// N. Someone wants to know what changed, and whether it means anything.
func TestN_AChangeIsExplainedOrMarked(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		carriers(w, 90_150_000, 94_950_000)
		w.Sleep(5 * time.Minute)
		first := getChanges(w, w.Records()[0].ID, "")
		if first.State != "too_few_scans" || first.Compared.Needed != 12 || len(first.Changes) != 0 || first.Summary == "" {
			t.Errorf("a young station: %+v", first)
		}
		w.Sleep(80 * time.Minute)
		usual := w.Records()[0]
		if c := getChanges(w, usual.ID, ""); c.State != "compared" || c.Compared.Kind != "usual" || len(c.Changes) != 0 || c.Unchanged != 2 {
			t.Errorf("nothing changed: %+v", c)
		}

		// A new station comes on while nobody is watching.
		w.Stop()
		carriers(w, 90_150_000, 94_950_000, 98_550_000)
		w.Sleep(time.Hour)
		w.Start()
		defer w.Stop()
		w.Sleep(12 * time.Minute)
		calls := len(w.Rx.Calls())
		now := w.Records()[0]
		c := getChanges(w, now.ID, "")
		if len(c.Changes) != 1 || c.Unchanged != 2 || !strings.Contains(c.Summary, "1 change the station cannot explain") {
			t.Fatalf("%+v", c)
		}
		x := c.Changes[0]
		if x.Kind != "appeared" || x.Explained || x.Reason != "never_seen_before" || x.Type != "fm_broadcast" || x.Hz != 98_550_000 || len(x.Actions) == 0 || x.Actions[0] != "listen" {
			t.Errorf("%+v", x)
		}
		if x.Unwatched == nil || x.Unwatched.To.Sub(x.Unwatched.From) < time.Hour || !x.Since.Before(now.StartedAt) {
			t.Errorf("since %v, unwatched %+v", x.Since, x.Unwatched)
		}

		// With more gain, everything is louder, and that is no news.
		id := scan(w, "more-gain", testkit.Scan{ProfileID: "fm_baseline", StartWithin: 60, Gains: &profile.Gains{LNAGainDB: 32, VGAGainDB: 20}})
		if c := getChanges(w, id, ""); c.State != "too_few_scans" || c.Compared.Scans != 0 {
			t.Errorf("other gains are not alike: %+v", c)
		}
		if c := getChanges(w, id, usual.ID); c.State != "compared" || c.Compared.Kind != "observation" || c.Compared.ID != usual.ID || len(c.Changes) != 1 {
			t.Errorf("one baseline: %+v", c)
		}
		if n := len(w.Rx.Calls()); n != calls+1 {
			t.Errorf("reading changes used the receiver: %d calls", n-calls-1)
		}
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/obs_missing/changes", "", nil)
		w.Owner().Refused(400, "invalid_parameter", "GET", "/v1/observations/"+id+"/changes?with=x", "", nil)
	})
}

func TestN_WhatCannotBeCompared(t *testing.T) {
	world(t, func(w *testkit.World) {
		labels(w)
		w.Cfg.Retention.Spectra = time.Hour
		w.Start()
		defer w.Stop()
		scanAll(w)
		byProfile := map[string]string{}
		for _, o := range w.Records() {
			byProfile[o.Profile.ID] = o.ID
		}
		if c := getChanges(w, byProfile["listen"], ""); c.State != "not_comparable" || c.Summary == "" {
			t.Errorf("a recording: %+v", c)
		}
		w.Owner().Refused(409, "invalid_state", "GET", "/v1/observations/"+byProfile["gap"]+"/changes?baseline_id="+byProfile["sensors"], "", nil)
		w.Sleep(3 * time.Hour)
		w.Owner().Refused(410, "spectrum_expired", "GET", "/v1/observations/"+byProfile["gap"]+"/changes", "", nil)
	})
}

// The guide to a band comes from the same table as its labels.
func TestN_EveryTypeHasAGuide(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		p := testkit.Get[struct {
			Bands []struct{ Title, Pattern string }
			Types []struct{ Type, Look, Next, Technical string }
		}](w, "/v1/bands", nil)
		for _, k := range p.Types {
			if k.Look == "" || k.Next == "" || k.Technical == "" {
				t.Errorf("no guide to %s", k.Type)
			}
		}
		for _, b := range p.Bands {
			if b.Pattern == "" {
				t.Errorf("%s does not say how its signals behave", b.Title)
			}
		}
	})
}
