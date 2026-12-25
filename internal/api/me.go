package api

import (
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// me tells a caller who the station takes it for, so that a user interface need not offer
// what would be refused.
func (s *Server) me(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	scopes, profiles := p.Scopes, p.Profiles
	if p.Kind == authority.Owner {
		scopes, profiles = slices.Sorted(slices.Values(authority.ClientScopes)), s.everyProfile()
	}
	out := object{"kind": p.Kind, "local": p.Local, "scopes": scopes, "profiles": profiles}
	setWho(out, p.Attribution)
	if !p.Local && p.Kind != authority.Agent {
		c, err := s.journal.Client(r.Context(), p.ClientID)
		if err != nil {
			return nil, err
		}
		out["name"] = c.Name
	}
	return out, nil
}

func (s *Server) grants(r *http.Request) (any, error) {
	p := query(r, "limit")
	limit := p.limit()
	if p.err != nil {
		return nil, p.err
	}
	found, err := s.journal.Grants(r.Context(), s.source.Live().NowMS, limit)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, g := range found {
		items = append(items, s.grantJSON(g))
	}
	return object{"grants": items}, nil
}
