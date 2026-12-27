package api

import (
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/models"
)

// connectionJSON lists what is shown. The key is not among it.
func connectionJSON(c models.State) object {
	out := object{
		"name": c.Name, "type": c.Type, "url": c.URL, "level": c.Level, "has_key": c.Key != "",
		"allow_public": c.AllowPublic, "timeout_seconds": int64(c.Timeout / time.Second),
	}
	if c.Model != "" {
		out["model"], out["model_source"] = c.Model, "config"
		if c.Chosen {
			out["model_source"] = "chosen"
		}
	}
	if t := c.Test; t != nil {
		test := object{"state": t.State, "summary": t.Summary, "started_at": journal.Stamp(t.Began.UnixMilli()), "checks": t.Checks}
		if !t.End.IsZero() {
			test["finished_at"] = journal.Stamp(t.End.UnixMilli())
		}
		if len(t.Offers) > 0 {
			test["available_models"] = t.Offers
		}
		if t.About != nil {
			out["about"] = t.About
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

func (o operations) askForModels(r *http.Request, p authority.Principal) (any, error) {
	all, err := o.control.OfferedModels(r.Context(), p, r.PathValue("connection_name"))
	if err != nil {
		return nil, err
	}
	out := object{"state": "listed", "asked_at": journal.Stamp(all.Asked.UnixMilli()), "models": []models.Offered{}}
	if f := all.Problem; f != nil {
		problem := object{"reason": f.Reason, "detail": f.Detail}
		if a := f.Advice(); a != "" {
			problem["advice"] = a
		}
		out["state"], out["problem"] = "failed", problem
		return out, nil
	}
	out["models"], out["server"], out["not_reported"] = all.Models, all.Server, models.NotReported(all.Server)
	if all.LeftOut > 0 {
		out["left_out"] = all.LeftOut
	}
	return out, nil
}

func (o operations) chooseModel(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Name *string `json:"name"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	name := given(f, "name", b.Name)
	f.check(name != "" && utf8.RuneCountInString(name) <= 200, "name must have 1 to 200 characters")
	if f.err != nil {
		return nil, f.err
	}
	c, err := o.control.ChooseModel(r.Context(), p, r.PathValue("connection_name"), name)
	if err != nil {
		return nil, err
	}
	return connectionJSON(c), nil
}
