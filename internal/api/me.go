package api

import (
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// me tells a caller who the station takes it for, so that a user interface need not offer
// what would be refused.
func (s *Server) me(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	scopes, profiles := p.Scopes, p.Profiles
	if p.Kind == authority.Owner {
		// Nothing limits an owner. The scopes are those a level can give, for clients that look
		// for them.
		scopes, _ = authority.LevelScopes("full")
		profiles = s.everyProfile()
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
	if p.May(authority.Converse) {
		var all []object
		for _, c := range s.source.Connections() {
			if c.Model != "" {
				all = append(all, object{"name": c.Name, "model": c.Model})
			}
		}
		if all != nil {
			ask := object{"connections": all, "looks_live": !s.source.Live().UI.AgentStaysOff, "agent_name": s.source.Live().UI.Agent()}
			if names := s.searchNames(); len(names) > 0 {
				ask["research"] = names
			}
			if names := s.toolServerNames(p); len(names) > 0 {
				ask["tool_servers"] = names
			}
			out["discuss"] = ask
		}
	}
	if p.Kind == authority.Agent {
		g, err := s.journal.Grant(r.Context(), p.GrantID)
		if err != nil {
			return nil, err
		}
		out["grant"] = object{"expires_at": journal.Stamp(g.ExpiresAt), "max_jobs": g.MaxJobs, "jobs_used": g.JobsUsed}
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
