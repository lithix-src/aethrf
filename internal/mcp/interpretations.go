package mcp

import (
	"encoding/json"
	"net/http"
	"strings"
)

type interpretation struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Model     string `json:"model"`
	Question  string `json:"question"`
	CreatedAt string `json:"created_at"`
	Parts     []struct {
		Text string `json:"text"`
	} `json:"parts"`
	FollowUps []json.RawMessage `json:"follow_ups"`
	AgentID   string            `json:"agent_id"`
	RunID     string            `json:"run_id"`
}

func (v interpretation) show() object {
	var text strings.Builder
	for _, p := range v.Parts {
		text.WriteString(p.Text)
	}
	o := object{"interpretation_id": v.ID, "author": v.Author, "created_at": v.CreatedAt, "text": text.String(), "follow_ups": v.FollowUps}
	set(o, "model", v.Model)
	set(o, "question", v.Question)
	set(o, "agent_id", v.AgentID)
	set(o, "run_id", v.RunID)
	return o
}

func interpretationsOf(record string) string {
	return in("/v1/observations", record) + "/interpretations"
}

func readInterpretations(c *call) (object, error) {
	a, err := args[struct {
		ID string `json:"observation_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	var got struct {
		All []interpretation `json:"interpretations"`
	}
	if err := c.get(interpretationsOf(a.ID), nil, &got); err != nil {
		return nil, err
	}
	all := []object{}
	for _, v := range got.All {
		all = append(all, v.show())
	}
	c.suggest("aetherrf_read_snapshot", object{"observation_id": a.ID}, "Check it against what was measured.")
	return object{"observation_id": a.ID, "interpretations": all}, nil
}

func addInterpretation(c *call) (object, error) {
	a, err := args[struct {
		ID        string   `json:"observation_id"`
		Text      string   `json:"text"`
		FollowUps []object `json:"follow_ups"`
	}](c)
	if err != nil {
		return nil, err
	}
	body := object{"text": a.Text}
	if len(a.FollowUps) > 0 {
		body["follow_ups"] = a.FollowUps
	}
	var v interpretation
	if _, err := c.request(http.MethodPost, interpretationsOf(a.ID), nil, "", body, &v); err != nil {
		return nil, err
	}
	c.suggest("aetherrf_read_interpretations", object{"observation_id": a.ID}, "See it next to the others, and whether a scan was approved.")
	return object{"interpretation": v.show()}, nil
}
