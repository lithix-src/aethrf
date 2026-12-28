package api

import (
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// source says whether someone set it here, or the configuration.
func source(chosen bool) string {
	if chosen {
		return "chosen"
	}
	return "config"
}

// connectionJSON lists what is shown. The key is not among it.
func connectionJSON(c models.State) object {
	out := object{
		"name": c.Name, "type": c.Type, "url": c.URL, "url_source": source(c.Moved), "level": c.Level, "has_key": c.Key != "",
		"allow_public": c.AllowPublic, "timeout_seconds": int64(c.Timeout / time.Second),
	}
	if c.Model != "" {
		out["model"], out["model_source"] = c.Model, source(c.Chosen)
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
	return listJSON(all), nil
}

func listJSON(all models.List) object {
	out := object{"state": "listed", "asked_at": journal.Stamp(all.Asked.UnixMilli()), "models": []models.Offered{}}
	if f := all.Problem; f != nil {
		problem := object{"reason": f.Reason, "detail": f.Detail}
		if a := f.Advice(); a != "" {
			problem["advice"] = a
		}
		out["state"], out["problem"] = "failed", problem
		return out
	}
	out["models"], out["server"], out["not_reported"] = all.Models, all.Server, models.NotReported(all.Server)
	if all.LeftOut > 0 {
		out["left_out"] = all.LeftOut
	}
	return out
}

// typed completes an address, and puts what is wrong with it into f.
func typed(f *fields, text, port string) string {
	if utf8.RuneCountInString(text) > 300 {
		f.check(false, "url must have at most 300 characters")
		return ""
	}
	address, err := config.Address(text, port)
	if err != nil {
		f.check(false, "%s", err)
	}
	return address
}

func (o operations) searchForModels(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Program *string `json:"program"`
		URL     *string `json:"url"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	program, address := given(f, "program", b.Program), ""
	port, known := models.Ports[program]
	f.check(known, "program must be ollama, lm_studio, vllm or other")
	f.check(program != models.Other || b.URL != nil, "url is required for another program")
	if b.URL != nil {
		address = typed(f, *b.URL, port)
	}
	if f.err != nil {
		return nil, f.err
	}
	tried := []object{}
	for _, one := range o.control.SearchModels(r.Context(), p, program, address) {
		tried = append(tried, object{"url": one.URL, "answer": listJSON(one.Answer)})
	}
	return object{"tried": tried}, nil
}

func (o operations) setConnection(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		URL   *string `json:"url"`
		Model *string `json:"model"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, name, model := &fields{}, r.PathValue("connection_name"), ""
	f.check(profile.ValidSlug(name), "the name must be a lowercase slug")
	address := typed(f, given(f, "url", b.URL), "")
	if b.Model != nil {
		model = *b.Model
		f.check(model != "" && utf8.RuneCountInString(model) <= 200, "model must have 1 to 200 characters")
	}
	if f.err != nil {
		return nil, f.err
	}
	c, err := o.control.SetConnection(r.Context(), p, name, address, model)
	if err != nil {
		return nil, err
	}
	return connectionJSON(c), nil
}

func (o operations) forgetConnection(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.ForgetConnection(r.Context(), p, r.PathValue("connection_name")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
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
