package mcp

import (
	"cmp"
	"net/url"
	"strconv"
	"time"
)

const (
	otherTool = "aetherrf_read_other_station"
	// mostListed is how long a list from another station can be, so that a small model can read it.
	mostListed = 20
)

// there says how to ask for one thing: its path, and what has to be known for it.
var there = map[string]struct{ path, after, needs string }{
	"status":       {path: "/v1/station"},
	"radios":       {path: "/v1/receivers"},
	"observations": {path: "/v1/observations"},
	"observation":  {path: "/v1/observations/", needs: "observation_id"},
	"highlights":   {path: "/v1/observations/", after: "/highlights", needs: "observation_id"},
	"snapshot":     {path: "/v1/observations/", after: "/snapshot", needs: "observation_id"},
	"aircraft":     {path: "/v1/observations/", after: "/aircraft", needs: "observation_id"},
	"ships":        {path: "/v1/observations/", after: "/ships", needs: "observation_id"},
	"devices":      {path: "/v1/observations/", after: "/devices", needs: "observation_id"},
	"signals":      {path: "/v1/signals"},
	"frequency":    {path: "/v1/frequencies/", needs: "frequency_hz"},
	"coverage":     {path: "/v1/coverage"},
	"positions":    {path: "/v1/positions"},
}

type wantedThere struct {
	OtherID       string `json:"other_id"`
	What          string `json:"what"`
	ObservationID string `json:"observation_id"`
	FrequencyHz   *int64 `json:"frequency_hz"`
	Hours         int    `json:"hours"`
	Limit         int    `json:"limit"`
}

// path is what the other station is asked for.
func (a wantedThere) path() (string, error) {
	one, q := there[a.What], url.Values{}
	path := one.path
	switch {
	case one.needs == "observation_id" && a.ObservationID == "", one.needs == "frequency_hz" && a.FrequencyHz == nil:
		return "", badArgument("%s needs %s", a.What, one.needs)
	case one.needs == "observation_id":
		path += a.ObservationID + one.after
	case one.needs == "frequency_hz":
		path += strconv.FormatInt(*a.FrequencyHz, 10)
	}
	switch a.What {
	case "observations", "signals":
		q.Set("limit", strconv.Itoa(a.Limit))
	case "coverage", "positions":
		now := time.Now().UTC()
		q.Set("from", now.Add(-time.Duration(a.Hours)*time.Hour).Format(time.RFC3339))
		q.Set("to", now.Format(time.RFC3339))
	}
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	return path, nil
}

func readElsewhere(c *call) (object, error) {
	a, err := args[wantedThere](c)
	if err != nil {
		return nil, err
	}
	if a.OtherID == "" {
		if a.What != "" {
			return nil, badArgument("%s needs other_id. Without arguments you get the list of the stations", a.What)
		}
		return c.others()
	}
	if a.What == "" {
		a.What = "status"
	}
	a.Hours, a.Limit = max(a.Hours, 1), cmp.Or(a.Limit, 5)
	path, err := a.path()
	if err != nil {
		return nil, err
	}
	var out struct {
		Station struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"station"`
		AskedAt string         `json:"asked_at"`
		Answer  map[string]any `json:"answer"`
	}
	if err := c.get(in("/v1/stations", a.OtherID)+"/read", url.Values{"path": {path}}, &out); err != nil {
		return nil, err
	}
	short := false
	for name, v := range out.Answer {
		out.Answer[name] = shorten(v, &short)
	}
	result := object{"station": object{"other_id": out.Station.ID, "name": out.Station.Name}, "what": a.What, "asked_at": out.AskedAt, "answer": out.Answer}
	if short {
		result["shortened"] = true
	}
	c.afterElsewhere(a, out.Answer)
	return result, nil
}

// shorten cuts long lists, also inside of others.
func shorten(v any, short *bool) any {
	switch v := v.(type) {
	case []any:
		if len(v) > mostListed {
			v, *short = v[:mostListed], true
		}
		for i, one := range v {
			v[i] = shorten(one, short)
		}
		return v
	case map[string]any:
		for name, one := range v {
			v[name] = shorten(one, short)
		}
	}
	return v
}

func (c *call) others() (object, error) {
	var all struct {
		Stations []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			State      string `json:"state"`
			Reason     string `json:"reason"`
			Detail     string `json:"detail"`
			AnsweredAt string `json:"answered_at"`
		} `json:"stations"`
	}
	if err := c.get("/v1/stations", nil, &all); err != nil {
		return nil, err
	}
	list := []object{}
	for _, one := range all.Stations {
		o := object{"other_id": one.ID, "name": one.Name, "state": one.State}
		set(o, "reason", one.Reason)
		set(o, "detail", one.Detail)
		set(o, "answered_at", one.AnsweredAt)
		list = append(list, o)
		c.suggest(otherTool, object{"other_id": one.ID, "what": "observations"}, "See what "+one.Name+" recorded last.")
	}
	return object{"stations": list}, nil
}

func (c *call) afterElsewhere(a wantedThere, answer map[string]any) {
	if a.What == "observations" {
		if found, _ := answer["observations"].([]any); len(found) > 0 {
			newest, _ := found[0].(map[string]any)
			if id, _ := newest["id"].(string); id != "" && len(id) <= 64 {
				c.suggest(otherTool, object{"other_id": a.OtherID, "what": "highlights", "observation_id": id}, "See what stands out in the newest record of that station.")
			}
		}
		return
	}
	c.suggest(otherTool, object{"other_id": a.OtherID, "what": "observations"}, "See what that station recorded last.")
}
