package api

import (
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/models"
)

// limits shows the limits in force. What the station knows about the owner's computer and model
// is only for those who may see the rest of it.
func (s *Server) limits(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	in := s.source.Live().Limits
	all, sizes := []object{}, []object{}
	for _, d := range limits.Sizes {
		sizes = append(sizes, object{"size": d.Size, "title": d.Title, "about": d.About})
	}
	for _, l := range limits.All {
		_, own := in.Own[l.Name]
		values := object{}
		for _, d := range limits.Sizes {
			values[string(d.Size)] = l.In(d.Size)
		}
		all = append(all, object{
			"name": l.Name, "group": l.Group, "title": l.Title, "about": l.About, "unit": l.Unit, "value": in.Of(l.Name), "default": l.Default(),
			"minimum": l.Min, "maximum": l.Max, "sizes": values, "own": own,
		})
	}
	size := in.Size
	if size == "" {
		size = limits.Normal
	}
	out := object{"size": size, "sizes": sizes, "limits": all}
	if p.May(authority.Inspect) {
		out["suggestion"] = suggestion(limits.Measure(), tested(s.source.Connections()))
	}
	return out, nil
}

// tested returns the first model that a test loaded, or nil.
func tested(all []models.State) *limits.Model {
	for _, c := range all {
		if c.Test != nil && c.Test.About != nil && (c.Test.State == models.Ready || c.Test.State == models.Limited) {
			return &limits.Model{Name: c.Test.About.Name, Memory: c.Test.About.Memory, Graphics: c.Test.About.Graphics}
		}
	}
	return nil
}

func suggestion(c limits.Computer, m *limits.Model) object {
	fits := limits.Suggest(c, m)
	measured := object{"processors": c.Processors}
	set(measured, "memory_bytes", c.Memory)
	if m != nil {
		model := object{"name": m.Name}
		set(model, "memory_bytes", m.Memory)
		if m.Graphics != nil {
			model["graphics_memory_bytes"] = *m.Graphics
		}
		measured["model"] = model
	}
	return object{"size": fits.Size, "reasons": fits.Reasons, "measured": measured}
}

func (o operations) putLimits(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Size *limits.Size          `json:"size"`
		Own  map[limits.Name]int64 `json:"own"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	to := limits.Settings{Size: given(f, "size", b.Size), Own: b.Own}
	f.check(to.Size != "", "size must be small, normal or large")
	if f.err != nil {
		return nil, f.err
	}
	if err := to.Check(); err != nil {
		return nil, authority.Invalid(err.Error())
	}
	if err := o.control.SetLimits(r.Context(), p, to); err != nil {
		return nil, err
	}
	return o.limits(r, p)
}
