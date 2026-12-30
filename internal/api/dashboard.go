package api

import (
	"context"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/speech"
)

func (s *Server) dashboard(r *http.Request, caller authority.Principal) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	return s.shown(r.Context(), caller)
}

// shown is what the first page shows, filled in from the records as they are now.
func (s *Server) shown(ctx context.Context, caller authority.Principal) (any, error) {
	usual, why, err := s.usualView(ctx)
	if err != nil {
		return nil, err
	}
	_, items, err := s.described(ctx, usual)
	if err != nil {
		return nil, err
	}
	out := object{"can_go_back": false, "usual": object{"layout": usual.Shape(), "panels": items, "why": why}}
	now, err := s.journal.Shown(ctx)
	if err != nil || now == nil {
		return out, err
	}
	all, items, err := s.described(ctx, *now.View)
	if err != nil {
		return nil, err
	}
	if now.View.Shape() == dashboard.Free {
		for i, p := range now.View.Panels {
			items[i]["width"], items[i]["height"] = p.Size()
		}
	}
	summary, err := s.inSentences(ctx, all)
	if err != nil {
		return nil, err
	}
	view := object{
		"id": now.ViewID, "set_at": journal.Stamp(now.At), "by": now.By, "layout": now.View.Shape(),
		"panels": items, "speak_summary": now.View.Speak, "summary": summary,
	}
	if say := speech.Sentences(summary); now.View.Speak && len(say) > 0 {
		view["say"] = say[:min(len(say), 10)]
	}
	if caller.Sees(now.Who) {
		setWho(view, now.Who)
	}
	out["view"], out["can_go_back"] = view, true
	return out, nil
}

// described fills in what the station says about each panel now.
func (s *Server) described(ctx context.Context, v dashboard.View) (all []panel, items []object, err error) {
	for _, p := range v.Panels {
		one, err := s.later(ctx, p)
		if err != nil {
			return nil, nil, err
		}
		all, items = append(all, one), append(items, one.json())
	}
	return all, items, nil
}

func (s *Server) dashboardChanges(r *http.Request, caller authority.Principal) (any, error) {
	p := query(r, "limit", "page_token")
	page := p.page()
	if p.err != nil {
		return nil, p.err
	}
	found, more, err := s.journal.DashboardChanges(r.Context(), page)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, c := range found {
		o := object{"id": c.ID, "at": journal.Stamp(c.At), "action": c.Action, "by": c.By}
		set(o, "view_id", c.ViewID)
		if c.View != nil {
			asked := []object{}
			for _, p := range c.View.Panels {
				asked = append(asked, pointers(p))
			}
			request := object{"panels": asked}
			set(request, "layout", c.View.Layout)
			set(request, "speak_summary", c.View.Speak)
			o["request"] = request
		}
		if caller.Sees(c.Who) {
			setWho(o, c.Who)
		}
		items = append(items, o)
	}
	out := object{"changes": items}
	if more {
		out["next_page_token"] = pageToken(found[len(found)-1].Position)
	}
	return out, nil
}

// panelBody has pointers so that a zero is refused, and not taken for nothing.
type panelBody struct {
	Panel       *dashboard.Name `json:"panel"`
	FrequencyHz *int64          `json:"frequency_hz"`
	FromHz      *int64          `json:"from_hz"`
	ToHz        *int64          `json:"to_hz"`
	Observation *string         `json:"observation_id"`
	Baseline    *string         `json:"baseline_id"`
	Kind        *string         `json:"kind"`
	Hours       *int64          `json:"hours"`
	From        *time.Time      `json:"from"`
	To          *time.Time      `json:"to"`
	Width       *int64          `json:"width"`
	Height      *int64          `json:"height"`
}

func (f *fields) panel(b panelBody) dashboard.Panel {
	out := dashboard.Panel{Panel: given(f, "panel", b.Panel), From: b.From, To: b.To}
	for _, one := range []struct {
		name string
		from *int64
		to   *int64
	}{{"frequency_hz", b.FrequencyHz, &out.FrequencyHz}, {"from_hz", b.FromHz, &out.FromHz}, {"to_hz", b.ToHz, &out.ToHz}} {
		if one.from != nil {
			*one.to = f.integer(one.name, one.from, profile.MinHz, profile.MaxHz)
		}
	}
	for _, one := range []struct {
		name string
		from *string
		to   *string
	}{{"observation_id", b.Observation, &out.ObservationID}, {"baseline_id", b.Baseline, &out.BaselineID}, {"kind", b.Kind, &out.Kind}} {
		if one.from != nil {
			*one.to = *one.from
			f.check(len(*one.from) >= 1 && len(*one.from) <= 100, "%s must have 1 to 100 characters", one.name)
		}
	}
	if b.Hours != nil {
		out.Hours = int(f.integer("hours", b.Hours, 1, 168))
	}
	if b.Width != nil {
		out.Width = int(f.integer("width", b.Width, 3, 12))
	}
	if b.Height != nil {
		out.Height = int(f.integer("height", b.Height, 2, 12))
	}
	return out
}

func (o operations) arrange(r *http.Request, caller authority.Principal) (any, error) {
	var b struct {
		Layout *string     `json:"layout"`
		Panels []panelBody `json:"panels"`
		Speak  bool        `json:"speak_summary"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, v := &fields{}, dashboard.View{Speak: b.Speak}
	if b.Layout != nil {
		v.Layout = *b.Layout
		f.check(v.Layout != "", "layout is empty")
	}
	for _, one := range b.Panels {
		v.Panels = append(v.Panels, f.panel(one))
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := v.Check(); err != nil {
		return nil, invalid("%s", err)
	}
	for _, p := range v.Panels {
		if _, err := o.lookAt(r.Context(), p); err != nil {
			return nil, err
		}
	}
	if err := o.control.Arrange(r.Context(), caller, v); err != nil {
		return nil, err
	}
	return o.shown(r.Context(), caller)
}

func (o operations) stepBack(r *http.Request, caller authority.Principal) (any, error) {
	if err := o.control.StepBack(r.Context(), caller); err != nil {
		return nil, err
	}
	return o.shown(r.Context(), caller)
}

func (o operations) usualPage(r *http.Request, caller authority.Principal) (any, error) {
	if err := o.control.ShowUsualPage(r.Context(), caller); err != nil {
		return nil, err
	}
	return o.shown(r.Context(), caller)
}
