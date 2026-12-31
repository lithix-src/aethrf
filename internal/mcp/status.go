package mcp

import (
	"crypto/rand"
	"errors"
	"net/url"
	"slices"
	"strings"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/finder"
)

// These are the parts of the API's answers that the tools use.
type (
	station struct {
		StationID string `json:"station_id"`
		Mode      string `json:"mode"`
		Now       string `json:"now"`
		Outputs   int    `json:"outputs_revision"`
		Receiver  struct {
			State         string `json:"state"`
			Reason        string `json:"reason"`
			Detail        string `json:"detail"`
			ActiveJobID   string `json:"active_job_id"`
			StopRequested bool   `json:"stop_requested"`
			GivesWay      bool   `json:"gives_way"`
		} `json:"receiver"`
		Hold *struct{} `json:"hold"`
	}
	me struct {
		Kind     string   `json:"kind"`
		ClientID string   `json:"client_id"`
		AgentID  string   `json:"agent_id"`
		TeamID   string   `json:"team_id"`
		RunID    string   `json:"run_id"`
		Scopes   []string `json:"scopes"`
		Profiles []string `json:"profiles"`
		Grant    *struct {
			ExpiresAt string `json:"expires_at"`
			MaxJobs   int    `json:"max_jobs"`
			JobsUsed  int    `json:"jobs_used"`
		} `json:"grant"`
	}
	duty struct {
		ID           string  `json:"id"`
		ProfileID    string  `json:"profile_id"`
		Cadence      float64 `json:"cadence_seconds"`
		Source       string  `json:"source"`
		State        string  `json:"state"`
		Freshness    string  `json:"freshness"`
		NextDueAt    string  `json:"next_due_at"`
		LastObserved string  `json:"last_observed_at"`
	}
)

// set adds a value unless it is empty. The contract leaves out what is not known.
func set[T comparable](o object, key string, v T) {
	var zero T
	if v != zero {
		o[key] = v
	}
}

func (c *call) duties() ([]duty, error) {
	var out struct {
		Duties []duty `json:"duties"`
	}
	err := c.get("/v1/duties", nil, &out)
	return slices.DeleteFunc(out.Duties, func(d duty) bool { return d.State != "active" }), err
}

// nextDuty returns the one that is due first. Its times have a fixed format, so they sort
// as text.
func nextDuty(all []duty) *duty {
	var first *duty
	for i, d := range all {
		if d.NextDueAt != "" && (first == nil || d.NextDueAt < first.NextDueAt) {
			first = &all[i]
		}
	}
	return first
}

func status(c *call) (object, error) {
	var st station
	var who me
	if err := errors.Join(c.get("/v1/station", nil, &st), c.get("/v1/me", nil, &who)); err != nil {
		return nil, err
	}
	duties, err := c.duties()
	if err != nil {
		return nil, err
	}
	all, err := c.radios()
	if err != nil {
		return nil, err
	}
	open := []job{}
	for _, state := range []string{"stopping", "running", "queued"} {
		found, err := c.jobs(url.Values{"state": {state}, "limit": {"20"}})
		if err != nil {
			return nil, err
		}
		open = append(open, found...)
	}
	open = open[:min(len(open), 20)]
	holder, err := c.holder(st)
	if err != nil {
		return nil, err
	}

	rx := object{"state": st.Receiver.State, "free": holder.name == "nobody" || holder.name == "refresh", "held_by": holder.name}
	set(rx, "reason", st.Receiver.Reason)
	set(rx, "detail", st.Receiver.Detail)
	set(rx, "job_id", holder.jobID)
	set(rx, "receiving", all[0].Receiving)
	mayScan := []string{}
	if c.who.May(authority.SubmitJob) {
		mayScan = append(mayScan, who.Profiles...)
	}
	you := object{"kind": who.Kind, "client_id": who.ClientID, "scopes": who.Scopes, "may_scan_with": mayScan}
	set(you, "agent_id", who.AgentID)
	set(you, "team_id", who.TeamID)
	set(you, "run_id", who.RunID)
	left := -1 // No budget.
	if g := who.Grant; g != nil {
		left = max(0, g.MaxJobs-g.JobsUsed)
		you["scans_left"], you["access_ends_at"] = left, g.ExpiresAt
	}
	out := object{"station_id": st.StationID, "mode": st.Mode, "now": st.Now, "outputs_revision": st.Outputs, "receiver": rx, "you": you, "open_jobs": c.showJobs(open)}
	if len(all) > 1 {
		out["receivers"] = showRadios(all, st.Hold != nil)
	}
	if d := nextDuty(duties); d != nil && st.Hold == nil {
		out["next_duty"] = object{"duty_id": d.ID, "profile_id": d.ProfileID, "due_at": d.NextDueAt}
	}
	c.afterStatus(st, all, open, mayScan, left)
	return out, nil
}

type holder struct{ name, jobID string }

// holder says who has the receiver, as far as the caller may know.
func (c *call) holder(st station) (holder, error) {
	id := st.Receiver.ActiveJobID
	switch {
	case st.Hold != nil:
		return holder{name: "owner_stop"}, nil
	case id == "" && !st.Receiver.StopRequested:
		return holder{name: "nobody"}, nil
	case st.Receiver.GivesWay:
		return holder{name: "refresh"}, nil
	case id == "":
		return holder{name: "other"}, nil
	}
	j, err := c.job(id)
	var r *refusal
	switch {
	case errors.As(err, &r) && r.Code == "not_found":
		return holder{name: "other"}, nil
	case err != nil:
		return holder{}, err
	case j.Kind == "standing_duty":
		return holder{"standing_duty", id}, nil
	case c.mine(j):
		return holder{"you", id}, nil
	case c.who.Kind == authority.Agent:
		return holder{"your_run", id}, nil
	}
	return holder{"other", id}, nil
}

func (c *call) afterStatus(st station, all []radio, open []job, mayScan []string, left int) {
	for _, j := range open {
		if c.mine(j) {
			c.suggest("aetherrf_read_jobs", object{"job_id": j.ID, "wait_seconds": longestWait}, "Wait for your scan, which is "+j.State+".")
			break
		}
	}
	c.suggest("aetherrf_read_observations", nil, "See what was measured last. This never uses the radio.")
	switch {
	case allBroken(all):
		c.suggest("aetherrf_read_logs", nil, "See what went wrong, and what to do about it.")
		c.suggest("aetherrf_read_coverage", nil, "See since when the station has not been watching.")
	case st.Hold != nil || left == 0 || len(mayScan) == 0:
	case c.mayScan(finder.Check) && slices.Equal(mayScan, []string{finder.All}):
		c.suggest("aetherrf_find_signals", nil, "Choose what to look for, if the recorded observations do not answer the question.")
	case len(mayScan) == 1:
		c.suggest("aetherrf_submit_scan", newScan(mayScan[0]), "Take a new observation, if the recorded ones do not answer the question.")
	default:
		c.suggest("aetherrf_list_profiles", nil, "Choose a profile, if the recorded observations do not answer the question.")
	}
}

// newScan are the arguments for one more scan. The key is new, so that following the
// suggestion once means one scan, and repeating the same call never means two.
func newScan(profile string) object {
	return object{"profile_id": profile, "idempotency_key": "scan-" + strings.ToLower(rand.Text())}
}

func profiles(c *call) (object, error) {
	var found struct {
		Profiles []struct {
			ID     string `json:"id"`
			Title  string `json:"title"`
			Class  string `json:"class"`
			Source string `json:"source"`
			Sweep  *struct {
				StartHz    int64 `json:"start_hz"`
				StopHz     int64 `json:"stop_hz"`
				BinWidthHz int64 `json:"bin_width_hz"`
				Sweeps     int   `json:"sweeps"`
			} `json:"spectrum_sweep"`
			Audio *struct {
				FrequencyHz int64 `json:"frequency_hz"`
				Seconds     int   `json:"seconds"`
			} `json:"broadcast_audio"`
			TV *struct {
				FrequencyHz int64 `json:"frequency_hz"`
				Seconds     int   `json:"seconds"`
			} `json:"broadcast_tv"`
			ADSB *struct {
				Seconds int `json:"seconds"`
			} `json:"aviation_adsb"`
			AIS *struct {
				Seconds int `json:"seconds"`
			} `json:"maritime_ais"`
			SSTV *struct {
				FrequencyHz int64 `json:"frequency_hz"`
				Seconds     int   `json:"seconds"`
			} `json:"iss_sstv"`
			ISM *struct {
				FrequencyHz int64 `json:"frequency_hz"`
				Seconds     int   `json:"seconds"`
			} `json:"ism_sensors"`
		} `json:"profiles"`
	}
	if err := c.get("/v1/profiles", nil, &found); err != nil {
		return nil, err
	}
	duties, err := c.duties()
	if err != nil {
		return nil, err
	}
	items, first := []object{}, ""
	for _, p := range found.Profiles {
		repeats := []object{}
		for _, d := range duties {
			if d.ProfileID != p.ID {
				continue
			}
			o := object{"duty_id": d.ID, "cadence_seconds": d.Cadence, "freshness": d.Freshness, "source": d.Source}
			set(o, "next_due_at", d.NextDueAt)
			set(o, "last_observed_at", d.LastObserved)
			repeats = append(repeats, o)
		}
		usable := c.who.May(authority.SubmitJob) && c.who.MayUse(p.ID)
		if usable && first == "" {
			first = p.ID
		}
		o := object{"profile_id": p.ID, "title": p.Title, "class": p.Class, "source": p.Source, "usable": usable, "duties": repeats}
		if s := p.Sweep; s != nil {
			o["start_hz"], o["stop_hz"], o["bin_width_hz"], o["sweeps"] = s.StartHz, s.StopHz, s.BinWidthHz, s.Sweeps
		}
		if a := p.Audio; a != nil {
			o["frequency_hz"], o["seconds"] = a.FrequencyHz, a.Seconds
		}
		if t := p.TV; t != nil {
			o["frequency_hz"], o["seconds"] = t.FrequencyHz, t.Seconds
		}
		if d := p.ADSB; d != nil {
			o["frequency_hz"], o["seconds"] = bands.AircraftMessagesHz, d.Seconds
		}
		if d := p.AIS; d != nil { // The lower of the two channels. The title names the system.
			o["frequency_hz"], o["seconds"] = bands.ShipMessagesLowHz, d.Seconds
		}
		if d := p.SSTV; d != nil {
			o["frequency_hz"], o["seconds"] = d.FrequencyHz, d.Seconds
		}
		if d := p.ISM; d != nil {
			o["frequency_hz"], o["seconds"] = d.FrequencyHz, d.Seconds
		}
		items = append(items, o)
	}
	if first != "" {
		c.suggest("aetherrf_estimate_scan", object{"profile_id": first}, "See what a scan costs before you ask for one. Any usable profile works.")
	}
	if len(items) > 0 {
		c.suggest("aetherrf_read_observations", object{"profile_id": items[0]["profile_id"]}, "See what a profile measured last.")
	}
	return object{"profiles": items}, nil
}
