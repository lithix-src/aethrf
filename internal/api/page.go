package api

import (
	"cmp"
	"context"
	"net/http"
	"strconv"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/page"
	"github.com/lithix-src/aetherrf/internal/visual"
)

// page describes what the web page can show and do, from the tables that the page and the station work with.
func (s *Server) page(r *http.Request, caller authority.Principal) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	now, err := s.onEveryPage(r.Context(), caller)
	if err != nil {
		return nil, err
	}
	screens, visuals, panels, layouts, actions := []object{}, []object{}, []object{}, []object{}, []object{}
	for _, one := range page.Screens {
		screens = append(screens, object{"name": one.Name, "title": one.Title, "shows": one.Shows, "page": one.Path()})
	}
	for _, one := range visual.All {
		visuals = append(visuals, object{"name": one.Name, "title": one.Title, "shows": one.Shows})
	}
	for _, one := range dashboard.Kinds() {
		panels = append(panels, object{"name": one.Name, "shows": one.Shows, "takes": one.Takes})
	}
	for _, name := range dashboard.Layouts() {
		layouts = append(layouts, object{"name": name, "panels": dashboard.Fits(name)})
	}
	free := object{"name": dashboard.Free, "most_panels": dashboard.MostFree, "columns": 12, "most_rows": 12}
	for _, one := range page.Actions {
		actions = append(actions, object{"name": one.Name, "does": one.Does, "say": one.Say, "uses_receiver": one.Uses, "from_a_program": one.Instead})
	}
	return object{"screens": screens, "visuals": visuals, "panels": panels, "layouts": layouts, "free_layout": free, "actions": actions, "now": now}, nil
}

// onEveryPage is what all open pages have in common. The station does not know what one person looks at.
func (s *Server) onEveryPage(ctx context.Context, caller authority.Principal) (object, error) {
	arranged, err := s.journal.Shown(ctx)
	if err != nil {
		return nil, err
	}
	usual, view := arranged == nil || arranged.View == nil, dashboard.View{}
	if usual {
		view, _, err = s.usualView(ctx)
	} else {
		view = *arranged.View
	}
	if err != nil {
		return nil, err
	}
	all, _, err := s.described(ctx, view)
	if err != nil {
		return nil, err
	}
	shown := []string{}
	for _, one := range all {
		shown = append(shown, one.title())
	}
	live, err := s.goingLive(ctx, caller)
	return object{"dashboard": object{"usual": usual, "layout": view.Shape(), "panels": shown}, "live": live}, err
}

// goingLive lists the live sessions that the caller may see.
func (s *Server) goingLive(ctx context.Context, caller authority.Principal) ([]object, error) {
	out := []object{}
	for _, state := range []string{"running", "stopping", "queued"} {
		found, _, err := s.journal.Jobs(ctx, caller, state, "", journal.Page{Limit: 100})
		if err != nil {
			return nil, err
		}
		for _, j := range found {
			if !j.Overrides.Live {
				continue
			}
			recipe, _ := s.profile(j.ProfileID)
			one := object{"job_id": j.ID, "state": j.State, "title": cmp.Or(recipe.Title, j.ProfileID)}
			set(one, "receiver_id", j.ReceiverID)
			if t := j.Overrides.Tune; t != nil && t.FrequencyHz > 0 {
				one["frequency_hz"], one["title"] = t.FrequencyHz, stationAt(t.FrequencyHz)
			}
			out = append(out, one)
		}
	}
	return out, nil
}

func stationAt(hz int64) string {
	if c, ok := bands.TelevisionAt(hz); ok {
		return "Television channel " + strconv.Itoa(c.Number)
	}
	return mhz(hz) + " MHz"
}
