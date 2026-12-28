package mcp

import (
	"cmp"
	"net/url"
	"slices"
	"time"
)

// coverageOf returns the window to look at: the last day, unless the caller says otherwise.
func (c *call) coverageOf(from, to string) (url.Values, error) {
	if to == "" {
		var st station
		if err := c.get("/v1/station", nil, &st); err != nil {
			return nil, err
		}
		to = st.Now
	}
	if from == "" {
		end, err := time.Parse(time.RFC3339, to)
		if err != nil {
			return nil, badArgument("to must be an RFC 3339 time")
		}
		from = end.Add(-24 * time.Hour).UTC().Format("2006-01-02T15:04:05.000Z")
	}
	return url.Values{"from": {from}, "to": {to}}, nil
}

func coverage(c *call) (object, error) {
	a, err := args[struct {
		From   string `json:"from"`
		To     string `json:"to"`
		DutyID string `json:"duty_id"`
		Radio  string `json:"receiver_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	q, err := c.coverageOf(a.From, a.To)
	if err != nil {
		return nil, err
	}
	if a.DutyID != "" {
		q.Set("duty_id", a.DutyID)
	}
	if a.Radio != "" {
		q.Set("receiver_id", a.Radio)
	}
	var found struct {
		Mode     string `json:"mode"`
		From     string `json:"from"`
		To       string `json:"to"`
		Segments []struct {
			State  string    `json:"state"`
			Reason string    `json:"reason"`
			Detail string    `json:"detail"`
			Radio  string    `json:"receiver_id"`
			From   time.Time `json:"from"`
			To     time.Time `json:"to"`
		} `json:"segments"`
		TotalsMS map[string]int64 `json:"totals_ms"`
	}
	if err := c.get("/v1/coverage", q, &found); err != nil {
		return nil, err
	}
	totals, gaps := map[string]float64{}, []object{}
	for state, ms := range found.TotalsMS {
		totals[state] = seconds(ms)
	}
	for _, s := range found.Segments {
		if s.State == "observed" || s.State == "simulation" || s.State == "idle" {
			continue
		}
		o := object{"state": s.State, "from": s.From, "to": s.To, "seconds": seconds(s.To.Sub(s.From).Milliseconds())}
		set(o, "reason", s.Reason)
		set(o, "detail", s.Detail)
		set(o, "receiver_id", unlessMain(s.Radio))
		gaps = append(gaps, o)
	}
	slices.SortStableFunc(gaps, func(a, b object) int { return cmp.Compare(b["seconds"].(float64), a["seconds"].(float64)) })
	c.suggest("aetherrf_read_observations", object{"from": found.From, "to": found.To}, "See what was measured in this window.")
	return object{
		"mode": found.Mode, "from": found.From, "to": found.To, "seconds": totals,
		"gaps": gaps[:min(len(gaps), mostGaps)], "gaps_total": len(gaps),
	}, nil
}
