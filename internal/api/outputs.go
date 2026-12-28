package api

import (
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/outputs"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// outputs lists every form in which this station gives a result, how the caller starts one, and what
// changed in the list.
func (s *Server) outputs(r *http.Request, caller authority.Principal) (any, error) {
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
	return object{"version": s.version, "revision": outputs.Revision(), "start": s.starting(caller, have), "outputs": all, "changes": changes}, nil
}

// starting says with which recipes the caller can have new outputs made. The names of the classes are
// those in made_by.
func (s *Server) starting(caller authority.Principal, have []profile.Class) object {
	may := func(also ...authority.Scope) string {
		for _, scope := range append(also, authority.Submit) {
			if !caller.Has(scope) {
				return "no"
			}
		}
		if !caller.May(authority.SubmitJob) {
			return "grant"
		}
		return "self"
	}
	classes, recipes := []object{}, s.recipes()
	for _, c := range profile.Classes {
		if !slices.ContainsFunc(outputs.All, func(o outputs.Output) bool { return slices.Contains(o.Classes, c) }) {
			continue
		}
		ids := []string{}
		for _, p := range recipes {
			if p.Class == c && caller.MayUse(p.ID) {
				ids = append(ids, p.ID)
			}
		}
		one := object{"class": c, "available": slices.Contains(have, c), "profiles": ids}
		if ranges := tunedTo(c); ranges != nil {
			one["tune"] = object{"ranges": ranges, "program": c == profile.BroadcastTV}
		}
		classes = append(classes, one)
	}
	return object{"method": "POST", "path": "/v1/jobs", "once": may(), "live": may(authority.Live), "classes": classes}
}

// tunedTo lists the frequencies that a job may choose in a class, or nothing if its recipes do.
func tunedTo(c profile.Class) []object {
	var out []object
	add := func(from, to int64, signal bands.Type) {
		out = append(out, object{"from_hz": from, "to_hz": to, "signal": signal})
	}
	switch c {
	case profile.BroadcastAudio:
		for _, k := range bands.Kinds {
			if k.Output != bands.Audio {
				continue
			}
			for _, b := range bands.Ranges(k.Type) {
				from, to := b.PlayableEnds()
				add(from, to, k.Type)
			}
		}
	case profile.BroadcastTV:
		for _, r := range bands.TelevisionRanges() {
			add(r[0], r[1], bands.TVBroadcast)
		}
	}
	return out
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
