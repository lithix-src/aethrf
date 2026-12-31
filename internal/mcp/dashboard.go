package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/lithix-src/aetherrf/internal/authority"
)

const setDashboardView = "aetherrf_set_dashboard_view"

type arranged struct {
	View *struct {
		ID      string `json:"id"`
		Layout  string `json:"layout"`
		Summary string `json:"summary"`
		Panels  []struct {
			Panel   string `json:"panel"`
			Title   string `json:"title"`
			Ready   bool   `json:"ready"`
			Missing string `json:"missing,omitempty"`
		} `json:"panels"`
	} `json:"view"`
	CanGoBack bool `json:"can_go_back"`
}

// arrangeDashboard changes what the first page shows. The API decides what fits, and the page draws it.
func arrangeDashboard(c *call) (object, error) {
	a, err := args[struct {
		Action string            `json:"action"`
		Layout string            `json:"layout,omitempty"`
		Panels []json.RawMessage `json:"panels"`
		Speak  bool              `json:"speak_summary,omitempty"`
	}](c)
	if err != nil {
		return nil, err
	}
	var now arranged
	switch a.Action {
	case "", "set":
		if len(a.Panels) == 0 {
			return nil, badArgument("panels is needed: one to three of them, or up to eight with the layout free, such as {\"panel\":\"geo_map\"}")
		}
		body := object{"panels": a.Panels, "speak_summary": a.Speak}
		if a.Layout != "" {
			body["layout"] = a.Layout
		}
		_, err = c.request(http.MethodPut, "/v1/dashboard/view", nil, "", body, &now)
	case "previous", "reset":
		if len(a.Panels) > 0 || a.Layout != "" {
			return nil, badArgument("%s takes no panels and no layout", a.Action)
		}
		if a.Action == "reset" {
			_, err = c.request(http.MethodDelete, "/v1/dashboard/view", nil, "", nil, &now)
		} else {
			_, err = c.request(http.MethodPost, "/v1/dashboard/back", nil, "", nil, &now)
		}
	}
	if err != nil {
		return nil, err
	}
	out := object{"can_go_back": now.CanGoBack}
	if c.address != "" {
		out["link"] = strings.TrimSuffix(c.address, "/") + "/#/live"
	}
	if now.View == nil {
		return out, nil
	}
	out["view"] = now.View
	for _, p := range now.View.Panels {
		if !p.Ready {
			c.suggest("aetherrf_read_library", nil, "Find a way to record what is missing.")
			break
		}
	}
	c.suggest(setDashboardView, object{"action": "previous"}, "Bring back what was shown before, if the person did not want this.")
	return out, nil
}

// ArrangingTool describes the tool for the first page to a model. It is not among the others,
// because it changes something.
func (b *Toolbox) ArrangingTool() ReadingTool {
	raw, _ := b.arrange.def.InputSchema.(json.RawMessage)
	return ReadingTool{b.arrange.def.Name, b.arrange.def.Title, b.arrange.def.Description, raw}
}

// Arrange changes the first page as p, who has to have the right to. If it is refused, ok is false
// and the text says why, in words for a model.
func (b *Toolbox) Arrange(ctx context.Context, p authority.Principal, arguments json.RawMessage) (text string, ok bool, err error) {
	return b.apart(ctx, p, b.arrange, arguments)
}

// apart calls a tool that is not among the others.
func (b *Toolbox) apart(ctx context.Context, p authority.Principal, t *tool, arguments json.RawMessage) (text string, ok bool, err error) {
	c := b.asked(ctx, p)
	c.raw = arguments
	out, err := c.do(t)
	if ctx.Err() != nil {
		return "", false, ctx.Err()
	}
	if err != nil {
		r := asRefusal(err)
		if r.Code == "internal" {
			return "", false, err
		}
		return r.Detail, false, nil
	}
	delete(out, "next_actions")
	raw, err := json.Marshal(out)
	return string(raw), err == nil, err
}
