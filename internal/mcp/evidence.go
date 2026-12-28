package mcp

import (
	"cmp"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"

	"github.com/lithix-src/aetherrf/internal/bands"
)

const (
	signalsInList = 5
	mostGaps      = 20
	mostSenders   = 100
)

type signal struct {
	FrequencyHz int64   `json:"frequency_hz"`
	AboveDB     float64 `json:"above_noise_db"`
	LevelDB     float64 `json:"level_db"`
	Type        string  `json:"type"`
	Title       string  `json:"title"`
	Basis       string  `json:"basis"`
}

type observation struct {
	ID      string `json:"id"`
	JobID   string `json:"job_id"`
	Profile struct {
		ID string `json:"id"`
	} `json:"profile"`
	Mode         string          `json:"mode"`
	Capture      string          `json:"capture"`
	ConfigSource string          `json:"config_source"`
	StartedAt    string          `json:"started_at"`
	EndedAt      string          `json:"ended_at"`
	Description  string          `json:"description"`
	Holds        []string        `json:"holds"`
	Signals      *[]signal       `json:"signals"` // Nil if it was never examined.
	Gains        json.RawMessage `json:"applied_gains"`
	Serial       string          `json:"hardware_serial"`
	Decoded      json.RawMessage `json:"decoded"`      // Nil unless it was made to read messages.
	StationText  json.RawMessage `json:"station_text"` // Nil unless someone looked for it.
	Recordings   []struct {
		ID          string  `json:"id"`
		FrequencyHz int64   `json:"frequency_hz"`
		Seconds     float64 `json:"seconds"`
		State       string  `json:"state"`
		Heard       bool    `json:"station_heard"`
	} `json:"recordings"`
}

func (o observation) show(whole bool) object {
	signals := []signal{}
	if o.Signals != nil {
		signals = append(signals, *o.Signals...)
	}
	total := len(signals)
	slices.SortStableFunc(signals, func(a, b signal) int { return cmp.Compare(b.AboveDB, a.AboveDB) })
	if !whole {
		signals = signals[:min(total, signalsInList)]
	}
	out := object{
		"observation_id": o.ID, "job_id": o.JobID, "summary": o.Description, "profile_id": o.Profile.ID, "mode": o.Mode,
		"capture": o.Capture, "config_source": o.ConfigSource, "started_at": o.StartedAt, "ended_at": o.EndedAt,
		"signals_examined": o.Signals != nil, "signals": signals, "signals_total": total, "holds": o.Holds,
	}
	if o.Decoded != nil {
		out["decoded"] = o.Decoded
	}
	if o.StationText != nil {
		out["station_text"] = o.StationText
	}
	if !whole {
		return out
	}
	out["applied_gains"], out["hardware_serial"] = o.Gains, o.Serial
	recordings := []object{}
	for _, r := range o.Recordings {
		recordings = append(recordings, object{
			"recording_id": r.ID, "frequency_hz": r.FrequencyHz, "seconds": r.Seconds, "state": r.State, "station_heard": r.Heard,
		})
	}
	if len(recordings) > 0 {
		out["recordings"] = recordings
	}
	return out
}

// senders returns who was read in a record, as far as it fits an answer.
func (c *call) senders(id, kind string) ([]json.RawMessage, error) {
	var found map[string]json.RawMessage
	if err := c.get(in("/v1/observations", id)+"/"+kind, nil, &found); err != nil {
		return nil, err
	}
	var all []json.RawMessage
	err := json.Unmarshal(found[kind], &all)
	return all[:min(len(all), mostSenders)], err
}

// highlights adds what stands out in a record.
func (c *call) highlights(to object, id string) error {
	var found struct {
		Highlights []json.RawMessage `json:"highlights"`
		Incomplete string            `json:"incomplete_because"`
	}
	err := c.get(in("/v1/observations", id)+"/highlights", nil, &found)
	to["highlights"] = found.Highlights
	set(to, "highlights_incomplete_because", found.Incomplete)
	return err
}

func observations(c *call) (object, error) {
	a, err := args[struct {
		ID         string `json:"observation_id"`
		ProfileID  string `json:"profile_id"`
		SignalType string `json:"signal_type"`
		SignalFrom *int64 `json:"signal_from_hz"`
		SignalTo   *int64 `json:"signal_to_hz"`
		Holds      string `json:"holds"`
		From       string `json:"from"`
		To         string `json:"to"`
		Limit      int    `json:"limit"`
		Page       string `json:"page_token"`
	}](c)
	if err != nil {
		return nil, err
	}
	if a.ID != "" {
		if a.ProfileID+a.SignalType+a.Holds+a.From+a.To+a.Page != "" || a.Limit != 0 || a.SignalFrom != nil || a.SignalTo != nil {
			return nil, badArgument("observation_id names one record, so give no other argument with it")
		}
		var o observation
		if err := c.get(in("/v1/observations", a.ID), nil, &o); err != nil {
			return nil, err
		}
		one := o.show(true)
		for _, r := range bands.Readings {
			if !slices.Contains(o.Holds, r.Kind) {
				continue
			}
			if one[r.Kind], err = c.senders(o.ID, r.Kind); err != nil {
				return nil, err
			}
		}
		if err := c.highlights(one, o.ID); err != nil {
			return nil, err
		}
		if o.Capture == "scan" && o.Decoded == nil && slices.Contains(o.Holds, "spectrum") {
			c.suggest("aetherrf_read_changes", object{"observation_id": o.ID}, "Compare it with what is usual.")
			c.closer(o)
		}
		return object{"observations": []object{one}}, nil
	}
	q := url.Values{"limit": {strconv.Itoa(cmp.Or(a.Limit, 5))}}
	for name, v := range map[string]string{
		"profile_id": a.ProfileID, "signal_type": a.SignalType, "holds": a.Holds, "from": a.From, "to": a.To, "page_token": a.Page,
	} {
		if v != "" {
			q.Set(name, v)
		}
	}
	for name, hz := range map[string]*int64{"signal_from_hz": a.SignalFrom, "signal_to_hz": a.SignalTo} {
		if hz != nil {
			q.Set(name, strconv.FormatInt(*hz, 10))
		}
	}
	var page struct {
		Observations []observation `json:"observations"`
		Next         string        `json:"next_page_token"`
	}
	if err := c.get("/v1/observations", q, &page); err != nil {
		return nil, err
	}
	items := []object{}
	for _, o := range page.Observations {
		items = append(items, o.show(false))
	}
	out := object{"observations": items}
	set(out, "next_page_token", page.Next)
	if len(items) == 0 {
		c.suggest("aetherrf_read_coverage", nil, "No record matches. See whether the station was watching at all.")
	} else {
		c.suggest("aetherrf_read_observations", object{"observation_id": page.Observations[0].ID}, "See all signals and settings of one record.")
	}
	return out, nil
}

func changes(c *call) (object, error) {
	a, err := args[struct {
		ID       string `json:"observation_id"`
		Baseline string `json:"baseline_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if a.Baseline != "" {
		q.Set("baseline_id", a.Baseline)
	}
	var found struct {
		State     string            `json:"state"`
		Summary   string            `json:"summary"`
		With      json.RawMessage   `json:"compared_with"`
		Unchanged int               `json:"unchanged_signals"`
		Changes   []json.RawMessage `json:"changes"`
	}
	if err := c.get(in("/v1/observations", a.ID)+"/changes", q, &found); err != nil {
		return nil, err
	}
	kept, unexplained, blind := []object{}, false, false
	for _, raw := range found.Changes {
		var all map[string]json.RawMessage
		if err := json.Unmarshal(raw, &all); err != nil {
			return nil, err
		}
		o := object{}
		for _, name := range []string{"subject", "kind", "explained", "reason", "detail", "change_db", "frequency_hz", "type", "since", "unwatched"} {
			if v, ok := all[name]; ok {
				o[name] = v
			}
		}
		unexplained = unexplained || string(all["explained"]) == "false"
		blind = blind || all["unwatched"] != nil
		kept = append(kept, o)
	}
	if (unexplained || found.State == "too_few_scans") && c.who.May(authority.SubmitJob) {
		var o observation
		if err := c.get(in("/v1/observations", a.ID), nil, &o); err != nil {
			return nil, err
		}
		if c.who.MayUse(o.Profile.ID) {
			c.suggest("aetherrf_submit_scan", newScan(o.Profile.ID), "Scan again, to see whether it lasts.")
		}
	}
	if blind {
		c.suggest("aetherrf_read_coverage", nil, "See when nobody was watching.")
	}
	return object{
		"observation_id": a.ID, "state": found.State, "summary": found.Summary, "compared_with": found.With,
		"unchanged_signals": found.Unchanged, "changes": kept,
	}, nil
}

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
	var found struct {
		Mode     string `json:"mode"`
		From     string `json:"from"`
		To       string `json:"to"`
		Segments []struct {
			State  string    `json:"state"`
			Reason string    `json:"reason"`
			Detail string    `json:"detail"`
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
		gaps = append(gaps, o)
	}
	slices.SortStableFunc(gaps, func(a, b object) int { return cmp.Compare(b["seconds"].(float64), a["seconds"].(float64)) })
	c.suggest("aetherrf_read_observations", object{"from": found.From, "to": found.To}, "See what was measured in this window.")
	return object{
		"mode": found.Mode, "from": found.From, "to": found.To, "seconds": totals,
		"gaps": gaps[:min(len(gaps), mostGaps)], "gaps_total": len(gaps),
	}, nil
}

func events(c *call) (object, error) {
	a, err := args[struct {
		After string `json:"after"`
		Limit int    `json:"limit"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{"limit": {strconv.Itoa(cmp.Or(a.Limit, 20))}}
	if a.After != "" {
		q.Set("after", a.After)
	}
	var page struct {
		Events []json.RawMessage `json:"events"`
		Next   string            `json:"next_cursor"`
		More   bool              `json:"has_more"`
	}
	if err := c.get("/v1/events", q, &page); err != nil {
		return nil, err
	}
	if page.More {
		c.suggest("aetherrf_read_events", object{"after": page.Next}, "There are more events.")
	}
	return object{"events": page.Events, "next_cursor": page.Next, "has_more": page.More}, nil
}

func bandTable(c *call) (object, error) {
	a, err := args[struct {
		Hz int64 `json:"frequency_hz"`
	}](c)
	if err != nil {
		return nil, err
	}
	var plan struct {
		Region string `json:"region"`
		Bands  []struct {
			FromHz   int64  `json:"from_hz"`
			ToHz     int64  `json:"to_hz"`
			Type     string `json:"type"`
			Title    string `json:"title"`
			About    string `json:"about"`
			Pattern  string `json:"pattern"`
			Playable bool   `json:"playable"`
		} `json:"bands"`
		Types []object `json:"types"`
	}
	if err := c.get("/v1/bands", nil, &plan); err != nil {
		return nil, err
	}
	found, types, kind := []object{}, []object{}, ""
	for _, b := range plan.Bands {
		o := object{"from_hz": b.FromHz, "to_hz": b.ToHz, "type": b.Type, "title": b.Title, "playable": b.Playable}
		if a.Hz != 0 {
			if a.Hz < b.FromHz || a.Hz >= b.ToHz {
				continue
			}
			o["about"], o["pattern"], kind = b.About, b.Pattern, b.Type
		}
		found = append(found, o)
	}
	for _, t := range plan.Types {
		switch {
		case a.Hz == 0:
			types = append(types, object{"type": t["type"], "title": t["title"], "output": t["output"]})
		case t["type"] == kind:
			types = append(types, t)
		}
	}
	if kind != "" {
		c.suggest("aetherrf_read_observations", object{"signal_type": kind}, "See records with signals of this type.")
	}
	return object{"region": plan.Region, "bands": found, "types": types}, nil
}
