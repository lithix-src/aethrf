package mcp

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

const (
	longestWait = 20 // Seconds. The server ends any answer after 30.
	lookEvery   = 500 * time.Millisecond
)

type job struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	State         string `json:"state"`
	Reason        string `json:"reason"`
	Detail        string `json:"detail"`
	ProfileID     string `json:"profile_id"`
	RequestedAt   string `json:"requested_at"`
	StartedAt     string `json:"started_at"`
	EndedAt       string `json:"ended_at"`
	ObservationID string `json:"observation_id"`
	ParentJobID   string `json:"parent_job_id"`
	Interpreted   string `json:"interpretation_id"`
	Depth         int    `json:"follow_up_depth"`
	Radio         string `json:"receiver_id"`
	Reception     string `json:"reception_id"`
	Live          bool   `json:"live"`
	ClientID      string `json:"client_id"`
	GrantID       string `json:"grant_id"`
	AgentID       string `json:"agent_id"`
	RunID         string `json:"run_id"`
}

func (j job) open() bool { return slices.Contains([]string{"queued", "running", "stopping"}, j.State) }

// mine reports whether the caller's own credential requested the job.
func (c *call) mine(j job) bool { return j.ClientID == c.who.ClientID && j.GrantID == c.who.GrantID }

func (c *call) jobs(q url.Values) ([]job, error) {
	var out struct {
		Jobs []job `json:"jobs"`
	}
	err := c.get("/v1/jobs", q, &out)
	return out.Jobs, err
}

func (c *call) job(id string) (j job, err error) {
	err = c.get(in("/v1/jobs", id), nil, &j)
	return j, err
}

func (c *call) showJob(j job) object {
	o := object{"job_id": j.ID, "state": j.State, "profile_id": j.ProfileID, "requested_at": j.RequestedAt, "mine": c.mine(j)}
	set(o, "kind", j.Kind)
	set(o, "reason", j.Reason)
	set(o, "detail", j.Detail)
	set(o, "started_at", j.StartedAt)
	set(o, "ended_at", j.EndedAt)
	set(o, "observation_id", j.ObservationID)
	set(o, "parent_job_id", j.ParentJobID)
	set(o, "interpretation_id", j.Interpreted)
	set(o, "follow_up_depth", j.Depth)
	set(o, "receiver_id", j.Radio)
	set(o, "reception_id", j.Reception)
	set(o, "live", j.Live)
	set(o, "agent_id", j.AgentID)
	set(o, "run_id", j.RunID)
	return o
}

func (c *call) showJobs(all []job) []object {
	out := []object{}
	for _, j := range all {
		out = append(out, c.showJob(j))
	}
	return out
}

// afterJob suggests what to do with a job in the state it is in.
func (c *call) afterJob(j job) {
	switch {
	case j.open():
		c.suggest("aetherrf_read_jobs", object{"job_id": j.ID, "wait_seconds": longestWait}, "Wait until it has ended.")
		if c.mine(j) {
			c.suggest("aetherrf_cancel_scan", object{"job_id": j.ID}, "Only if the result is no longer needed.")
		}
	case j.ObservationID != "":
		c.suggest("aetherrf_read_observations", object{"observation_id": j.ObservationID}, "Read what it measured.")
		c.suggest("aetherrf_read_changes", object{"observation_id": j.ObservationID}, "Compare it with what is usual.")
	default:
		if j.State == "failed" || j.State == "expired" {
			c.suggest("aetherrf_read_logs", object{"job_id": j.ID}, "See why it "+j.State+".")
		}
		c.suggest("aetherrf_get_status", nil, "It ended without an observation. See whether the receiver works and is free.")
	}
}

func readJobs(c *call) (object, error) {
	a, err := args[struct {
		JobID string `json:"job_id"`
		Wait  int    `json:"wait_seconds"`
		Limit int    `json:"limit"`
	}](c)
	if err != nil {
		return nil, err
	}
	if a.JobID == "" {
		if a.Wait > 0 {
			return nil, badArgument("wait_seconds needs the job_id to wait for")
		}
		if a.Limit == 0 {
			a.Limit = 10
		}
		found, err := c.jobs(url.Values{"limit": {strconv.Itoa(a.Limit)}})
		if err != nil {
			return nil, err
		}
		if len(found) > 0 {
			c.afterJob(found[0])
		}
		return object{"jobs": c.showJobs(found)}, nil
	}
	deadline := time.Now().Add(time.Duration(a.Wait) * time.Second)
	for {
		j, err := c.job(a.JobID)
		if err != nil {
			return nil, err
		}
		if !j.open() || !time.Now().Before(deadline) {
			c.afterJob(j)
			return object{"jobs": c.showJobs([]job{j})}, nil
		}
		select {
		case <-c.ctx.Done():
			return nil, c.ctx.Err()
		case <-time.After(min(lookEvery, time.Until(deadline))):
		}
	}
}

func submit(c *call) (object, error) {
	a, err := args[struct {
		ProfileID string  `json:"profile_id"`
		Key       string  `json:"idempotency_key"`
		Within    *int    `json:"start_within_seconds"`
		Radio     string  `json:"receiver_id"`
		Parent    string  `json:"parent_job_id"`
		Approves  string  `json:"interpretation_id"`
		Tune      *object `json:"tune"`
		Range     *object `json:"range"`
		MakeRoom  bool    `json:"make_room"`
		BinWidth  int     `json:"bin_width_hz"`
		Gains     *object `json:"gain_overrides"`
	}](c)
	if err != nil {
		return nil, err
	}
	within := 120
	if a.Within != nil {
		within = *a.Within
	}
	body := object{"profile_id": a.ProfileID, "start_within_seconds": within}
	set(body, "receiver_id", a.Radio)
	set(body, "parent_job_id", a.Parent)
	set(body, "interpretation_id", a.Approves)
	set(body, "bin_width_hz", a.BinWidth)
	set(body, "tune", a.Tune)
	set(body, "range", a.Range)
	set(body, "make_room", a.MakeRoom)
	set(body, "gain_overrides", a.Gains)
	var j job
	status, err := c.request(http.MethodPost, "/v1/jobs", nil, a.Key, body, &j)
	if err != nil {
		return nil, err
	}
	c.afterJob(j)
	return object{"job": c.showJob(j), "already_requested": status == http.StatusOK}, nil
}

func cancel(c *call) (object, error) {
	a, err := args[struct {
		JobID string `json:"job_id"`
	}](c)
	if err != nil {
		return nil, err
	}
	var j job
	if _, err := c.request(http.MethodPost, in("/v1/jobs", a.JobID)+"/cancel", nil, "", nil, &j); err != nil {
		return nil, err
	}
	if j.open() {
		c.suggest("aetherrf_read_jobs", object{"job_id": j.ID, "wait_seconds": longestWait}, "The receiver is still stopping.")
	}
	return object{"job": c.showJob(j)}, nil
}

func estimate(c *call) (object, error) {
	a, err := args[struct {
		ProfileID string `json:"profile_id"`
		Radio     string `json:"receiver_id"`
		BinWidth  int    `json:"bin_width_hz"`
		Range     *struct {
			From int64 `json:"from_hz"`
			To   int64 `json:"to_hz"`
		} `json:"range"`
	}](c)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if a.BinWidth != 0 {
		q.Set("bin_width_hz", strconv.Itoa(a.BinWidth))
	}
	if a.Radio != "" {
		q.Set("receiver_id", a.Radio)
	}
	if a.Range != nil {
		q.Set("from_hz", strconv.FormatInt(a.Range.From, 10))
		q.Set("to_hz", strconv.FormatInt(a.Range.To, 10))
	}
	var e struct {
		DurationMS int64  `json:"duration_ms"`
		Basis      string `json:"duration_basis"`
		MaxMS      int64  `json:"max_duration_ms"`
		Spectrum   int64  `json:"spectrum_bytes"`
		Audio      int64  `json:"audio_bytes"`
		Video      int64  `json:"video_bytes"`
		Busy       bool   `json:"receiver_busy"`
		Radio      string `json:"receiver_id"`
		Next       *struct {
			DutyID    string `json:"duty_id"`
			DelayedMS int64  `json:"delayed_by_ms"`
		} `json:"next_duty"`
	}
	if err := c.get(in("/v1/profiles", a.ProfileID)+"/estimate", q, &e); err != nil {
		return nil, err
	}
	out := object{"profile_id": a.ProfileID, "duration_seconds": seconds(e.DurationMS), "duration_basis": e.Basis, "receiver_busy": e.Busy}
	set(out, "max_duration_seconds", seconds(e.MaxMS))
	set(out, "stored_bytes", e.Spectrum+e.Audio+e.Video)
	all, err := c.radios()
	if err != nil {
		return nil, err
	}
	if len(all) > 1 {
		out["receiver_id"] = e.Radio
	}
	if e.Next != nil && e.Next.DelayedMS > 0 {
		out["delays_duty"], out["delay_seconds"] = e.Next.DutyID, seconds(e.Next.DelayedMS)
	}
	if c.who.May(authority.SubmitJob) && c.who.MayUse(a.ProfileID) {
		scan := newScan(a.ProfileID)
		set(scan, "bin_width_hz", a.BinWidth)
		set(scan, "range", a.Range)
		set(scan, "receiver_id", a.Radio)
		c.suggest("aetherrf_submit_scan", scan, "Take the observation, if it is worth the cost.")
	}
	return out, nil
}

func seconds(ms int64) float64 { return float64(ms) / 1000 }
