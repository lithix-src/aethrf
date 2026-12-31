package api

import (
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/coverage"
	"github.com/lithix-src/aetherrf/internal/journal"
)

const maxCoverageWindow = 7 * 24 * time.Hour

func (s *Server) coverage(r *http.Request) (any, error) {
	p := query(r, "from", "to", "duty_id", "receiver_id")
	from, to, duty, radio := p.time("from", true), p.time("to", true), p.slug("duty_id"), p.slug("receiver_id")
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
	spans, err := s.journal.Coverage(r.Context(), a, b, s.source.Live().NowMS, duty, radio)
	if err != nil {
		return nil, err
	}
	segments, totals := []object{}, map[coverage.State]int64{}
	for _, sp := range spans {
		o := object{"state": sp.State, "from": journal.Stamp(sp.From), "to": journal.Stamp(sp.To)}
		set(o, "reason", sp.Reason)
		set(o, "detail", sp.Detail)
		set(o, "observation_id", sp.ObservationID)
		set(o, "receiver_id", sp.ReceiverID)
		segments = append(segments, o)
		totals[sp.State] += sp.To - sp.From
	}
	return object{
		"mode": s.cfg.Mode, "from": journal.Stamp(a), "to": journal.Stamp(b), "segments": segments, "totals_ms": totals,
	}, nil
}

func observationJSON(o journal.Observation) object {
	recipe := recipeOf(o)
	out := object{
		"id": o.ID, "job_id": o.JobID, "station_id": o.StationID, "receiver_id": o.ReceiverID, "receiver_kind": o.ReceiverKind, "mode": o.Mode,
		"profile": o.Profile, "applied_gains": o.Gains, "config_source": o.ConfigSource,
		"started_at": journal.Stamp(o.StartedAt), "ended_at": journal.Stamp(o.EndedAt), "recorded_at": journal.Stamp(o.RecordedAt),
		"spectrum_state": o.SpectrumState, "capture": o.Capture,
		"description": describe(o, recipe), "holds": holds(o), "playback": playback(o, recipe),
	}
	if !o.ReceiverKind.Remote() { // Then it is where the radio is, which says nothing about which one it is.
		out["hardware_serial"] = o.HardwareSerial
	}
	set(out, "duty_id", o.DutyID)
	set(out, "reception_id", o.ReceptionID)
	set(out, "averaged_sweeps", o.Sweeps)
	if o.Examined {
		out["signals"] = signalsJSON(o)
	}
	if len(o.Recordings) > 0 {
		out["recordings"] = recordingsJSON(o)
	}
	if len(o.Videos) > 0 {
		out["videos"] = videosJSON(o)
	}
	if recipeOf(o).SSTV != nil {
		out["pictures"] = picturesJSON(o)
	}
	if o.Television != nil {
		out["television"] = o.Television
	}
	if o.StationText != nil {
		out["station_text"] = o.StationText
	}
	if o.Alerts != nil {
		out["alerts"] = o.Alerts
	}
	if o.Decoded != nil {
		out["decoded"] = o.Decoded
	}
	if o.Dropouts != nil {
		out["dropouts"] = *o.Dropouts
	}
	if o.Summary != nil {
		out["summary"] = o.Summary
	}
	return out
}

func (s *Server) observations(r *http.Request) (any, error) {
	p := query(r, "from", "to", "duty_id", "profile_id", "signal_type", "signal_from_hz", "signal_to_hz", "holds", "receiver_id", "reception_id", "limit", "page_token")
	f := journal.ObservationFilter{
		From: p.time("from", false), To: p.time("to", false), DutyID: p.slug("duty_id"), ProfileID: p.slug("profile_id"), ReceiverID: p.slug("receiver_id"), ReceptionID: p.values.Get("reception_id"),
		SignalType: bands.Type(p.values.Get("signal_type")),
	}
	if p.values.Has("signal_type") && !f.SignalType.Valid() {
		p.fail("signal_type %q is not one of those in /v1/bands", f.SignalType)
	}
	if p.values.Has("signal_from_hz") || p.values.Has("signal_to_hz") {
		f.SignalHz = &[2]int64{int64(p.integer("signal_from_hz", -1, 0, 1e10)), int64(p.integer("signal_to_hz", -1, 0, 1e10))}
		if f.SignalHz[0] < 0 || f.SignalHz[0] >= f.SignalHz[1] {
			p.fail("signal_from_hz and signal_to_hz go together, and the first must be lower")
		}
	}
	if p.values.Has("reception_id") && !receptionID.MatchString(f.ReceptionID) {
		p.fail("reception_id is not valid")
	}
	kind := p.values.Get("holds")
	switch _, readable := bands.ReadingOf(kind); {
	case kind == "spectrum":
		f.Spectrum = true
	case kind == "audio":
		f.Audio = true
	case kind == "video":
		f.Video = true
	case kind == "pictures":
		f.Pictures = true
	case kind == "station_text":
		f.StationText = true
	case kind == "alerts":
		f.Alerts = true
	case readable:
		f.Decoded = kind
	case p.values.Has("holds"):
		p.fail("holds must be spectrum, audio, video, pictures, station_text, alerts, aircraft, ships or devices")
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
	return spectrumJSON(id, sp), nil
}

// readings lists who was read in one record. Nothing is received for it.
func (s *Server) readings(kind string) func(*http.Request) (any, error) {
	return func(r *http.Request) (any, error) {
		if p := query(r); p.err != nil {
			return nil, p.err
		}
		id := r.PathValue("observation_id")
		found, err := s.journal.DecodedItems(r.Context(), id, kind)
		if err != nil {
			return nil, err
		}
		return object{"observation_id": id, kind: found}, nil
	}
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
	set(o, "interpretation_id", j.Interpreted)
	set(o, "follow_up_depth", j.Depth)
	set(o, "receiver_id", j.ReceiverID)
	set(o, "reception_id", j.ReceptionID)
	set(o, "refresh_id", j.RefreshID)
	set(o, "live", j.Overrides.Live)
	set(o, "make_room", j.Overrides.MakeRoom)
	if j.Overrides.Tune != nil {
		o["tune"] = j.Overrides.Tune
	}
	if j.Overrides.Range != nil {
		o["range"] = j.Overrides.Range
	}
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
