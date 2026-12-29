package api

import (
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/research"
)

// searchable lists where the local agent may search. A token is not among it.
func (s *Server) searchable(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	return s.researchJSON(), nil
}

func (s *Server) researchJSON() object {
	set, items := s.source.Research(), []object{}
	on := set.On()
	for _, one := range research.All() {
		items = append(items, object{
			"id": one.ID, "title": one.Title, "url": one.Address, "needs_token": one.NeedsToken, "has_token": set.HasToken(one.ID), "keeps_results": one.Keeps,
			"on": slices.ContainsFunc(on, func(x research.Service) bool { return x.ID == one.ID }),
		})
	}
	return object{"services": items}
}

func (s *Server) searchNames() (out []string) {
	for _, one := range s.source.Research().On() {
		out = append(out, one.Title)
	}
	return out
}

func (o operations) putResearch(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Services *[]string `json:"services"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	want, on := given(f, "services", b.Services), []string{}
	lacks := ""
	for _, one := range research.All() {
		if slices.Contains(want, one.ID) {
			on = append(on, one.ID)
			if one.NeedsToken && !o.source.Research().HasToken(one.ID) {
				lacks = one.Title
			}
		}
	}
	f.check(len(on) == len(want), "services can have wikipedia and brave, each once")
	if f.err != nil {
		return nil, f.err
	}
	if lacks != "" {
		return nil, authority.WrongState(lacks + " needs a token, and none is set where the station starts")
	}
	if err := o.control.SetResearch(r.Context(), p, on); err != nil {
		return nil, err
	}
	return o.researchJSON(), nil
}
