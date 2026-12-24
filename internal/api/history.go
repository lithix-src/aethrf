package api

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/journal"
)

const maxCoverageWindow = 7 * 24 * time.Hour

func (s *Server) coverage(r *http.Request) (any, error) {
	p := query(r, "from", "to", "duty_id")
	from, to, duty := p.time("from", true), p.time("to", true), p.slug("duty_id")
	if p.err != nil {
		return nil, p.err
	}
	a, b := from.UnixMilli(), to.UnixMilli()
	if a >= b {
		return nil, invalid("from must be before to")
	}
	if to.Sub(*from) > maxCoverageWindow {
		return nil, &problem{Status: http.StatusBadRequest, Code: "window_too_large", Detail: "the window may span at most 7 days"}
	}
	spans, err := s.journal.Coverage(r.Context(), a, b, s.source.Live().NowMS, duty)
	if err != nil {
		return nil, err
	}
	segments, totals := []object{}, map[coverage.State]int64{}
	for _, sp := range spans {
		o := object{"state": sp.State, "from": journal.Stamp(sp.From), "to": journal.Stamp(sp.To)}
		set(o, "reason", sp.Reason)
		set(o, "detail", sp.Detail)
		set(o, "observation_id", sp.ObservationID)
		segments = append(segments, o)
		totals[sp.State] += sp.To - sp.From
	}
	return object{
		"mode": s.cfg.Mode, "from": journal.Stamp(a), "to": journal.Stamp(b), "segments": segments, "totals_ms": totals,
	}, nil
}

func observationJSON(o journal.Observation) object {
	out := object{
		"id": o.ID, "job_id": o.JobID, "station_id": o.StationID, "hardware_serial": o.HardwareSerial, "mode": o.Mode,
		"profile": o.Profile, "applied_gains": o.Gains, "config_source": o.ConfigSource,
		"started_at": journal.Stamp(o.StartedAt), "ended_at": journal.Stamp(o.EndedAt), "recorded_at": journal.Stamp(o.RecordedAt),
		"spectrum_state": o.SpectrumState,
	}
	set(out, "duty_id", o.DutyID)
	if o.Summary != nil {
		out["summary"] = o.Summary
	}
	return out
}

func (s *Server) observations(r *http.Request) (any, error) {
	p := query(r, "from", "to", "duty_id", "profile_id", "limit", "page_token")
	f := journal.ObservationFilter{
		From: p.time("from", false), To: p.time("to", false), DutyID: p.slug("duty_id"), ProfileID: p.slug("profile_id"),
	}
	page := p.page()
	if p.err != nil {
		return nil, p.err
	}
	found, more, err := s.journal.Observations(r.Context(), f, page)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, o := range found {
		items = append(items, observationJSON(o))
	}
	out := object{"observations": items}
	if more {
		out["next_page_token"] = pageToken(found[len(found)-1].Position)
	}
	return out, nil
}

func (s *Server) observation(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	o, err := s.journal.Observation(r.Context(), r.PathValue("observation_id"))
	if err != nil {
		return nil, err
	}
	return observationJSON(o), nil
}

func (s *Server) spectrum(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	id := r.PathValue("observation_id")
	sp, err := s.journal.Spectrum(r.Context(), id)
	if err != nil {
		return nil, err
	}
	return object{
		"observation_id": id, "start_hz": sp.StartHz, "bin_width_hz": sp.BinWidthHz, "bin_count": len(sp.Data),
		"encoding": evidence.EncodingQ8, "offset_db": sp.OffsetDB, "scale_db": sp.ScaleDB, "data": sp.Data,
	}, nil
}

var jobStates = []string{"queued", "running", "stopping", "succeeded", "failed", "cancelled", "expired", "interrupted", "declined"}

func setWho(o object, who authority.Attribution) {
	set(o, "client_id", who.ClientID)
	set(o, "grant_id", who.GrantID)
	set(o, "agent_id", who.AgentID)
	set(o, "team_id", who.TeamID)
	set(o, "run_id", who.RunID)
}

func jobJSON(j journal.Job) object {
	o := object{"id": j.ID, "kind": j.Kind, "state": j.State, "profile_id": j.ProfileID, "requested_at": journal.Stamp(j.RequestedAt)}
	set(o, "duty_id", j.DutyID)
	set(o, "reason", j.Reason)
	set(o, "detail", j.Detail)
	set(o, "observation_id", j.ObservationID)
	set(o, "parent_job_id", j.ParentJobID)
	setWho(o, j.Who)
	setTime(o, "scheduled_for", j.ScheduledFor)
	setTime(o, "started_at", j.StartedAt)
	setTime(o, "ended_at", j.EndedAt)
	return o
}

func (s *Server) jobs(r *http.Request, caller authority.Principal) (any, error) {
	p := query(r, "state", "duty_id", "limit", "page_token")
	state, duty, page := p.values.Get("state"), p.slug("duty_id"), p.page()
	if p.values.Has("state") && !slices.Contains(jobStates, state) {
		p.fail("state %q is not a job state", state)
	}
	if p.err != nil {
		return nil, p.err
	}
	found, more, err := s.journal.Jobs(r.Context(), caller, state, duty, page)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, j := range found {
		items = append(items, jobJSON(j))
	}
	out := object{"jobs": items}
	if more {
		out["next_page_token"] = pageToken(found[len(found)-1].Position)
	}
	return out, nil
}

func (s *Server) job(r *http.Request, caller authority.Principal) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	j, err := s.journal.Job(r.Context(), r.PathValue("job_id"))
	if err == nil && !caller.Sees(j.Who) {
		err = journal.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return jobJSON(j), nil
}

func (s *Server) events(r *http.Request, caller authority.Principal) (any, error) {
	p := query(r, "after", "limit")
	limit := p.limit()
	if p.values.Has("after") && p.values.Get("after") == "" {
		p.fail("after is empty")
	}
	if p.err != nil {
		return nil, p.err
	}
	found, next, more, err := s.journal.Events(r.Context(), caller, p.values.Get("after"), limit)
	var gap *journal.CursorGapError
	switch {
	case errors.Is(err, journal.ErrBadCursor):
		return nil, invalid("after is not one this station issued")
	case errors.As(err, &gap):
		code := "cursor_expired"
		if gap.Foreign {
			code = "cursor_unknown_journal"
		}
		return nil, &problem{Status: http.StatusGone, Code: code, Detail: gap.Error(), OldestCursor: gap.Oldest, MissedEvents: gap.Missed}
	case err != nil:
		return nil, err
	}
	items := []object{}
	for _, e := range found {
		o := object{"cursor": e.Cursor, "type": e.Type, "occurred_at": journal.Stamp(e.OccurredAt), "data": e.Data}
		set(o, "job_id", e.JobID)
		set(o, "observation_id", e.ObservationID)
		set(o, "duty_id", e.DutyID)
		setWho(o, e.Who)
		items = append(items, o)
	}
	return object{"events": items, "next_cursor": next, "has_more": more}, nil
}
