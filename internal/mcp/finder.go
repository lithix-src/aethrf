package mcp

import (
	"cmp"
	"encoding/json"
	"net/url"

	"github.com/lithix-src/aetherrf/internal/authority"
)

const entriesInList = 10

type kind struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	FromHz    int64  `json:"from_hz"`
	ToHz      int64  `json:"to_hz"`
	Type      string `json:"signal_type"`
	Rank      string `json:"rank"`
	Ease      string `json:"ease"`
	Antenna   string `json:"antenna"`
	Advice    string `json:"antenna_advice"`
	View      string `json:"view"`
	About     string `json:"about"`
	Look      string `json:"look"`
	When      string `json:"when"`
	Needs     string `json:"needs"`
	Output    string `json:"output"`
	Reception object `json:"reception"`
	Recipe    struct {
		ID string `json:"id"`
	} `json:"recipe"`
	Decoder *struct {
		ID string `json:"id"`
	} `json:"decoder"`
}

// mayScan reports whether the caller may request a scan with a profile.
func (c *call) mayScan(profile string) bool {
	return c.who.May(authority.SubmitJob) && c.who.MayUse(profile)
}

func (c *call) showKind(k kind, whole bool) object {
	o := object{
		"entry_id": k.ID, "title": k.Title, "from_hz": k.FromHz, "to_hz": k.ToHz, "rank": k.Rank, "ease": k.Ease,
		"antenna": k.Antenna, "view": k.View, "reception": k.Reception, "profile_id": k.Recipe.ID, "usable": c.mayScan(k.Recipe.ID),
	}
	set(o, "signal_type", k.Type)
	if k.Decoder != nil {
		o["decoder_profile_id"], o["decoder_usable"] = k.Decoder.ID, c.mayScan(k.Decoder.ID)
	}
	if whole {
		o["about"], o["look"], o["when"], o["needs"], o["antenna_advice"], o["output"] = k.About, k.Look, k.When, k.Needs, k.Advice, k.Output
	}
	return o
}

func findSignals(c *call) (object, error) {
	a, err := args[struct {
		Query string `json:"query"`
		Rank  string `json:"rank"`
		ID    string `json:"entry_id"`
		Limit int    `json:"limit"`
	}](c)
	if err != nil {
		return nil, err
	}
	if a.ID != "" && (a.Query+a.Rank != "" || a.Limit != 0) {
		return nil, badArgument("entry_id names one kind, so give no other argument with it")
	}
	q := url.Values{}
	if a.Query != "" {
		q.Set("q", a.Query)
	}
	var found struct {
		Region  string          `json:"region"`
		Antenna json.RawMessage `json:"antenna"`
		Check   object          `json:"check"`
		Entries []kind          `json:"entries"`
	}
	if err := c.get("/v1/finder", q, &found); err != nil {
		return nil, err
	}
	kept := []kind{}
	for _, k := range found.Entries {
		if (a.ID == "" || k.ID == a.ID) && (a.Rank == "" || k.Rank == a.Rank) {
			kept = append(kept, k)
		}
	}
	if a.ID != "" && len(kept) == 0 {
		return nil, &refusal{Code: "not_found", Detail: "the finder has no entry " + a.ID}
	}
	items := []object{}
	for _, k := range kept[:min(len(kept), cmp.Or(a.Limit, entriesInList))] {
		items = append(items, c.showKind(k, a.ID != ""))
	}
	c.afterFinding(kept, a.ID != "", found.Check)
	return object{
		"region": found.Region, "antenna": found.Antenna, "check": found.Check, "entries": items, "entries_total": len(kept),
	}, nil
}

func (c *call) afterFinding(kept []kind, one bool, check object) {
	if len(kept) > 0 {
		first := kept[0]
		if id, ok := first.Reception["observation_id"].(string); ok {
			c.suggest("aetherrf_read_observations", object{"observation_id": id}, "Read the evidence for “"+first.Title+"”.")
		}
		if one {
			if first.Decoder != nil && c.mayScan(first.Decoder.ID) {
				why := "Read the messages once, if the records are too old for the question."
				if first.View == "pictures" {
					why = "Look for pictures for 10 minutes. That makes sense only during a pass on an announced day."
				}
				c.suggest("aetherrf_submit_scan", newScan(first.Decoder.ID), why)
			}
			c.suggest("aetherrf_read_library", object{"query": megahertz((first.FromHz + first.ToHz) / 2)}, "See how to receive it well, and what an empty result means.")
			if c.mayScan(first.Recipe.ID) {
				c.suggest("aetherrf_submit_scan", newScan(first.Recipe.ID), "Look at this range once, if the records are too old for the question.")
			}
			return
		}
		c.suggest("aetherrf_find_signals", object{"entry_id": first.ID}, "See what to expect of one kind, and how to look for it.")
	}
	profile, _ := check["profile_id"].(string)
	if check["looked_at"] == nil && c.mayScan(profile) {
		c.suggest("aetherrf_submit_scan", newScan(profile), "Nobody has checked what this antenna receives. This looks once at everything, and holds the receiver meanwhile.")
	}
}
