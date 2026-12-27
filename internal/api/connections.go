package api

import (
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/models"
)

// connectionJSON lists what is shown. The key is not among it.
func connectionJSON(c models.State) object {
	out := object{
		"name": c.Name, "type": c.Type, "url": c.URL, "model": c.Model, "level": c.Level, "has_key": c.Key != "",
		"allow_public": c.AllowPublic, "timeout_seconds": int64(c.Timeout / time.Second),
	}
	if t := c.Test; t != nil {
		test := object{"state": t.State, "summary": t.Summary, "started_at": journal.Stamp(t.Began.UnixMilli()), "checks": t.Checks}
		if !t.End.IsZero() {
			test["finished_at"] = journal.Stamp(t.End.UnixMilli())
		}
		if len(t.Offers) > 0 {
			test["available_models"] = t.Offers
		}
		out["test"] = test
	}
	return out
}

func (s *Server) connections(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	items := []object{}
	for _, c := range s.source.Connections() {
		items = append(items, connectionJSON(c))
	}
	return object{"connections": items}, nil
}

func (o operations) testConnection(r *http.Request, p authority.Principal) (any, error) {
	c, err := o.control.TestConnection(r.Context(), p, r.PathValue("connection_name"))
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusAccepted, connectionJSON(c)}, nil
}
