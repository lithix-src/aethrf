package scenario

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lithix-src/aetherrf/internal/testkit"
)

// changed runs f in a station where 98.55 MHz came on a moment ago.
func changed(t *testing.T, f func(w *testkit.World, path func(observation string) string)) {
	world(t, func(w *testkit.World) {
		w.Start()
		defer w.Stop()
		carriers(w, 90_150_000, 94_950_000)
		w.Sleep(20 * time.Minute)
		carriers(w, 90_150_000, 94_950_000, 98_550_000)
		w.Sleep(2 * time.Minute)
		id := highlights(w, w.Records()[0].ID).find("unexplained_change").ID
		f(w, func(o string) string { return "/v1/admin/observations/" + o + "/highlights/" + id + "/review" })
	})
}

// V. Someone looked at it, and does not want to look at it again every minute.
func TestV_AReviewHoldsForTheSameThing(t *testing.T) {
	changed(t, func(w *testkit.World, path func(string) string) {
		if open, examined := toReview(w, "?limit=5"); !slices.Contains(open, "unexplained_change") || examined != 5 {
			t.Fatalf("open %v in %d records", open, examined)
		}
		first := w.Records()[0]
		r := testkit.Want[review](w.Owner(), 200, "PUT", path(first.ID), "", map[string]any{"note": "The new station in town"})
		if r.ObservationID != first.ID || r.Note != "The new station in town" || r.At.IsZero() {
			t.Fatalf("%+v", r)
		}
		w.Sleep(3 * time.Minute)
		later := w.Records()[0]
		x := highlights(w, later.ID).find("unexplained_change")
		if later.ID == first.ID || x == nil || x.Review == nil || x.Review.ObservationID != first.ID {
			t.Fatalf("a later record: %+v", x)
		}
		if open, _ := toReview(w, ""); len(open) != 0 {
			t.Errorf("still open: %v", open)
		}
		// The evidence is the same as before.
		if o := testkit.Get[testkit.Record](w, "/v1/observations/"+first.ID, nil); o.Description != first.Description {
			t.Errorf("the record changed: %q", o.Description)
		}

		// Something else on the same band is not covered.
		carriers(w, 90_150_000, 94_950_000, 98_550_000, 103_350_000)
		w.Sleep(2 * time.Minute)
		if open, _ := toReview(w, "?limit=1"); len(open) != 1 {
			t.Errorf("another new signal: %v", open)
		}

		// Taking it back opens it everywhere, also from another record.
		testkit.Want[struct{}](w.Owner(), 204, "DELETE", path(later.ID), "", nil)
		if x := highlights(w, first.ID).find("unexplained_change"); x.Review != nil {
			t.Errorf("%+v", x.Review)
		}
		w.Owner().Refused(404, "not_found", "DELETE", path(first.ID), "", nil)
		if e := w.Events("highlight.reviewed", "highlight.review_removed"); len(e) != 2 || e[0].ObservationID != first.ID || e[0].ClientID != "owner" || strings.Contains(string(e[0].Data), "town") {
			t.Errorf("events %+v", e)
		}
	})
}

func TestV_WhoMayReview(t *testing.T) {
	changed(t, func(w *testkit.World, path func(string) string) {
		here := path(w.Records()[0].ID)
		reader := w.As(w.Enroll("reader", "standalone", []string{"observe", "submit"}, []string{"fm_baseline"}).Secret)
		manager := w.Enroll("manager", "standalone", []string{"observe", "manage"}, nil)
		reader.Refused(403, "forbidden", "PUT", here, "", map[string]any{})
		w.Owner().Refused(400, "invalid_parameter", "PUT", here, "", map[string]any{"note": strings.Repeat("a", 501)})
		w.Owner().Refused(400, "invalid_parameter", "PUT", here, "", map[string]any{"weight": "context"})
		w.Owner().Refused(404, "not_found", "PUT", strings.Replace(here, "unexplained_change", "made_up", 1), "", map[string]any{})
		testkit.Want[review](w.As(manager.Secret), 200, "PUT", here, "", map[string]any{})
		if e := w.Events("highlight.reviewed"); len(e) != 1 || e[0].ClientID != manager.ID {
			t.Errorf("events %+v", e)
		}
	})
}

func TestV_AReviewSurvivesARestartAndGoesWithItsRecord(t *testing.T) {
	world(t, func(w *testkit.World) {
		w.Cfg.Retention.Observations, w.Cfg.Retention.Spectra = 2*time.Hour, time.Hour
		w.Cfg.Duties = nil
		w.Start()
		id := scan(w, "scan-0001", fm)
		x := highlights(w, id).find("strongest_signal")
		testkit.Want[review](w.Owner(), 200, "PUT", "/v1/admin/observations/"+id+"/highlights/"+x.ID+"/review", "", map[string]any{"note": "zebra"})
		w.Stop()
		w.Start()
		if x := highlights(w, id).find("strongest_signal"); x.Review == nil || x.Review.Note != "zebra" {
			t.Errorf("after a restart: %+v", x)
		}
		w.Sleep(4 * time.Hour)
		w.Owner().Refused(404, "not_found", "GET", "/v1/observations/"+id+"/highlights", "", nil)
		w.Stop()
		// Copying the reviews onto themselves only works if there are none.
		if err := w.SQL(`INSERT INTO reviews SELECT * FROM reviews`); err != nil {
			t.Errorf("the review outlived its record: %v", err)
		}
	})
}

// An agent gets the same, and may not mark anything unless it was given that right.
func TestV_AgentsGetHighlights(t *testing.T) {
	quiet(t, func(t *testing.T, w *testkit.World) {
		_, broker := w.Broker("broker")
		agent := w.Agent(broker.Mint("mint-run-1", testkit.ForRun("run-1", "observe")).Token)
		id := scan(w, "scan-0001", fm)
		type page struct {
			Observations []struct {
				Highlights []highlight
			}
		}
		one := testkit.Use[page](agent, "aetherrf_read_observations", args{"observation_id": id}).Observations[0]
		if want := highlights(w, id); len(one.Highlights) == 0 || len(one.Highlights) != len(want.Highlights) || one.Highlights[0].Plain != want.Highlights[0].Plain {
			t.Errorf("%+v", one.Highlights)
		}
		if many := testkit.Use[page](agent, "aetherrf_read_observations", args{}); many.Observations[0].Highlights != nil {
			t.Error("a list of records should stay short")
		}
	})
}
