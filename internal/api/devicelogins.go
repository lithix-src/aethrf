package api

import (
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/mesh"
	"github.com/lithix-src/aetherrf/internal/root"
)

// ownDevices are the logins that are devices of the owner, and not agent systems or programs that only read.
func (s *Server) ownDevices(r *http.Request) ([]object, error) {
	clients, err := s.journal.Clients(r.Context())
	if err != nil {
		return nil, err
	}
	known, err := s.journal.LoginDevices(r.Context())
	if err != nil {
		return nil, err
	}
	now, sources, set, out := s.now(), s.source.Sources(), s.source.Root(), []object{}
	keys, sessions := set.Keys(), set.Sessions()
	for _, c := range clients {
		held := 0
		for _, k := range keys {
			if k.ClientID == c.ID {
				held++
			}
		}
		d, told := known[c.ID]
		reports := slices.Contains(c.Scopes, authority.Report)
		if c.Revoked || c.Kind == authority.Broker || c.Kind != authority.Owner && !reports && held == 0 && !told {
			continue
		}
		o := object{
			"client_id": c.ID, "name": c.Name, "may": deviceMay(c), "keys": held, "asked": askedJSON(d.Asked), "trusted": d.Trusted,
			"unlocked": slices.ContainsFunc(sessions, func(one root.Session) bool { return one.ClientID == c.ID }),
		}
		from := []object{}
		for _, one := range sources {
			if one.Owner.ClientID == c.ID {
				from = append(from, sourceJSON(one, now, authority.SocketOwner()))
			}
		}
		o["sources"] = from
		if at, ok := s.used.of(c.ID); ok {
			o["last_used_at"] = journal.Stamp(at)
		}
		if c.CodeUntil > 0 {
			o["code_expires_at"] = journal.Stamp(c.CodeUntil)
		}
		if d.SaidAt > 0 {
			o["said"], o["said_at"] = d.Said, journal.Stamp(d.SaidAt)
		}
		if d.AskedAt > 0 {
			o["asked_at"] = journal.Stamp(d.AskedAt)
		}
		out = append(out, o)
	}
	return out, nil
}

func deviceMay(c journal.Client) string {
	switch {
	case c.Kind == authority.Owner:
		return "owner"
	case !slices.ContainsFunc(c.Scopes, func(s authority.Scope) bool { return s != authority.Report }):
		return "report"
	}
	return "everyday"
}

func askedJSON(a mesh.Asked) mesh.Asked {
	if a.Off == nil {
		a.Off = []string{}
	}
	return a
}

func (s *Server) deviceLogins(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	all, err := s.ownDevices(r)
	return object{"devices": all}, err
}

func (o operations) describeDevice(r *http.Request, p authority.Principal) (any, error) {
	var said mesh.Said
	if err := decode(r, &said); err != nil {
		return nil, err
	}
	if err := said.Check(); err != nil {
		return nil, invalid("%v", err)
	}
	d, err := o.control.DescribeDevice(r.Context(), p, said)
	if err != nil {
		return nil, err
	}
	c, err := o.journal.Client(r.Context(), p.ClientID)
	return struct {
		mesh.Asked
		Name    string `json:"name"`
		Trusted bool   `json:"trusted"`
	}{askedJSON(d.Asked), c.Name, d.Trusted}, err
}

func (o operations) askDevice(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Paused *bool `json:"paused"`
		mesh.Asked
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	b.Asked.Paused = given(f, "paused", b.Paused)
	if f.err != nil {
		return nil, f.err
	}
	if err := b.Check(); err != nil {
		return nil, invalid("%v", err)
	}
	id := r.PathValue("client_id")
	if _, err := o.ownDevice(r, id); err != nil {
		return nil, err
	}
	if err := o.control.AskDevice(r.Context(), p, id, b.Asked); err != nil {
		return nil, err
	}
	return o.ownDevice(r, id)
}

// ownDevice is one of the devices, or not found.
func (s *Server) ownDevice(r *http.Request, id string) (object, error) {
	all, err := s.ownDevices(r)
	if i := slices.IndexFunc(all, func(d object) bool { return d["client_id"] == id }); i >= 0 {
		return all[i], err
	}
	if err == nil {
		err = journal.ErrNotFound
	}
	return nil, err
}
