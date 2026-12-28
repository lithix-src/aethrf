package api

import (
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/outputs"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// outputs lists every form in which this station gives a result, and what changed in the list.
func (s *Server) outputs(r *http.Request) (any, error) {
	p := query(r, "after")
	after := p.integer("after", 0, 0, 1_000_000)
	if p.err != nil {
		return nil, p.err
	}
	model := slices.ContainsFunc(s.source.Connections(), func(c models.State) bool { return c.Model != "" })
	have := s.source.Live().Classes()
	all, changes := []object{}, []object{}
	for _, o := range outputs.All {
		all = append(all, outputJSON(o, have, model))
	}
	for _, c := range outputs.Since(after) {
		changes = append(changes, object{"revision": c.Revision, "change": c.What, "outputs": c.Outputs, "detail": c.Detail})
	}
	return object{"version": s.version, "revision": outputs.Revision(), "outputs": all, "changes": changes}, nil
}

func outputJSON(o outputs.Output, have []profile.Class, model bool) object {
	data := []object{}
	for _, d := range o.Data {
		one := object{"when": d.When, "method": d.Method, "path": d.Path, "media_type": d.Media}
		set(one, "field", d.Field)
		set(one, "tool", d.Tool)
		data = append(data, one)
	}
	out := object{
		"name": o.Name, "title": o.Title, "form": o.Form, "shows": o.Shows, "how": o.How, "when": o.When(), "needs": o.Needs,
		"data": data, "page": o.Page,
	}
	if o.Signals != nil {
		out["signals"] = o.Signals
	}
	if o.Holds != nil {
		out["holds"] = o.Holds
	}
	reason := ""
	if o.Classes != nil {
		made := []object{}
		reason = "adapter_unavailable"
		for _, c := range o.Classes {
			can := slices.Contains(have, c)
			made = append(made, object{"class": c, "available": can})
			if can {
				reason = ""
			}
		}
		out["made_by"] = made
	}
	if o.WithModel && !model {
		reason = "no_model"
	}
	out["available"] = reason == ""
	set(out, "reason", reason)
	return out
}
