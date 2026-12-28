package mcp

import (
	"encoding/json"
	"net/url"
	"time"
)

// mostLog is how many characters an answer about the log may have, so that a small model can
// read it together with everything else.
const mostLog = 6500

func readLogs(c *call) (object, error) {
	a, err := args[struct {
		Code  string `json:"code"`
		Part  string `json:"part"`
		Level string `json:"level"`
		JobID string `json:"job_id"`
		Hours int    `json:"hours"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if a.Hours > 0 {
		q.Set("from", time.Now().UTC().Add(-time.Duration(a.Hours)*time.Hour).Format(time.RFC3339))
	}
	path, list := "/v1/logs/problems", "problems"
	for name, value := range map[string]string{"code": a.Code, "part": a.Part, "level": a.Level, "job_id": a.JobID} {
		if value != "" {
			path, list = "/v1/logs", "entries"
			q.Set(name, value)
		}
	}
	var out object
	if err := c.get(path, q, &out); err != nil {
		return nil, err
	}
	found, _ := out[list].([]any)
	short, size := []any{}, 0
	for _, one := range found {
		raw, err := json.Marshal(one)
		if err != nil {
			return nil, err
		}
		if size += len(raw); size > mostLog {
			break
		}
		if e, ok := one.(object); ok {
			delete(e, "id")
		}
		short = append(short, one)
	}
	out[list], out["left_out"] = short, len(found)-len(short)
	for _, name := range []string{"from", "to", "next_page_token"} {
		delete(out, name)
	}
	c.afterLogs(a.JobID, list, short)
	return out, nil
}

func (c *call) afterLogs(jobID, list string, found []any) {
	if len(found) > 0 {
		newest, _ := found[0].(object)
		if code, _ := newest["code"].(string); list == "problems" && code != "" {
			c.suggest("aetherrf_read_logs", object{"code": code}, "See each time that the newest one happened.")
		}
	} else if list == "entries" && jobID == "" {
		c.suggest("aetherrf_read_logs", nil, "Nothing fits. See every problem of the last day.")
	}
	if jobID != "" {
		c.suggest("aetherrf_read_jobs", object{"job_id": jobID}, "See the state of the scan itself.")
	}
	c.suggest("aetherrf_get_status", nil, "See how the station is now. The log says only what was.")
}
