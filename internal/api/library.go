package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/library"
	"github.com/lithix-src/aetherrf/internal/profile"
)

func sourceOf(m library.Method) string {
	if m.Own {
		return "config"
	}
	return "built_in"
}

func (s *Server) methods(r *http.Request) (any, error) {
	p := query(r, "q")
	q, found := strings.TrimSpace(p.values.Get("q")), s.library
	if p.values.Has("q") {
		if q == "" || len(q) > 100 {
			p.fail("q must have 1 to 100 characters")
		}
		found = s.library.Find(q)
	}
	if p.err != nil {
		return nil, p.err
	}
	items := []object{}
	for _, m := range found {
		items = append(items, object{"id": m.ID, "title": m.Title, "use_when": m.UseWhen, "source": sourceOf(m)})
	}
	return object{"methods": items}, nil
}

func (s *Server) method(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	m, ok := s.library.Of(r.PathValue("method_id"))
	if !ok {
		return nil, &problem{Status: http.StatusNotFound, Code: "not_found", Detail: "no such method"}
	}
	recipes, steps := []object{}, []object{}
	for _, id := range m.Recipes {
		recipes = append(recipes, s.recipeOf(id))
	}
	for _, one := range m.Steps {
		o := object{"do": one.Do, "uses_receiver": one.Scans()}
		set(o, "tool", one.Tool)
		if one.Arguments != nil {
			o["arguments"] = one.Arguments
		}
		if one.FillIn != nil {
			o["fill_in"] = one.FillIn
		}
		steps = append(steps, o)
	}
	out := object{
		"id": m.ID, "title": m.Title, "use_when": m.UseWhen, "source": sourceOf(m), "signals": append([]string{}, m.Signals...),
		"needs": m.Needs, "time": m.Time, "recipes": recipes, "steps": steps, "complete_when": m.Complete, "results": m.Results,
		"cannot_tell": m.CannotTell, "tried": m.Tried, "see_also": append([]string{}, m.SeeAlso...),
	}
	set(out, "processing", m.Processing)
	return out, nil
}

// recipeOf shows a recipe as the station has it now. The owner may have changed it since the
// method was written.
func (s *Server) recipeOf(id string) object {
	p, ok := s.profile(id)
	o := object{"profile_id": id, "available": ok && slices.Contains(s.source.Live().Classes(), p.Class)}
	if !ok {
		return o
	}
	o["title"], o["class"], o["gains"] = p.Title, p.Class, p.Gains()
	switch {
	case p.ID == profile.LookCloser: // Its settings depend on the range of the job.
	case p.Class == profile.SpectrumSweep:
		o["from_hz"], o["to_hz"], o["bin_width_hz"], o["sweeps"] = p.Sweep.StartHz, p.Sweep.StopHz, p.Sweep.BinWidthHz, p.Sweep.Sweeps
	case p.Audio != nil:
		o["frequency_hz"], o["seconds"] = p.Audio.FrequencyHz, p.Audio.Seconds
	case p.Reading() != nil:
		o["seconds"] = p.Reading().Seconds
		set(o, "frequency_hz", p.Reading().FrequencyHz)
	}
	return o
}
