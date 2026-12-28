package api

import (
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/outputs"
	"github.com/lithix-src/aetherrf/internal/profile"
)

type object = map[string]any

// set adds a value unless it is empty, because the contract leaves absent facts out.
func set[T comparable](o object, key string, v T) {
	var zero T
	if v != zero {
		o[key] = v
	}
}

func setTime(o object, key string, ms *int64) {
	if ms != nil {
		o[key] = journal.Stamp(*ms)
	}
}

func (s *Server) health(r *http.Request) (any, error) {
	if err := s.journal.Ping(r.Context()); err != nil {
		return nil, err
	}
	return object{"status": "ok", "version": s.version}, nil
}

func (s *Server) station(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	l := s.source.Live()
	rx := object{"state": l.Receiver.State}
	set(rx, "reason", l.Receiver.Reason)
	set(rx, "detail", l.Receiver.Detail)
	set(rx, "hardware_serial", l.Receiver.Serial)
	set(rx, "expected_serial", l.Receiver.Expected)
	set(rx, "found_serial", l.Receiver.Found)
	set(rx, "active_job_id", l.Receiver.ActiveJobID)
	set(rx, "stop_requested", l.Receiver.StopRequested)
	if l.Receiver.SweepsTotal > 0 {
		rx["progress"] = object{"sweeps_done": l.Receiver.SweepsDone, "sweeps_total": l.Receiver.SweepsTotal}
	}
	if l.Receiver.SinceMS != 0 {
		rx["since"] = journal.Stamp(l.Receiver.SinceMS)
	}
	j := object{"state": "ok", "size_bytes": s.journal.SizeBytes()}
	if l.JournalDetail != "" {
		j["state"], j["detail"] = "degraded", l.JournalDetail
	}
	out := object{
		"station_id": s.cfg.StationID, "mode": s.cfg.Mode, "version": s.version, "outputs_revision": outputs.Revision(), "now": journal.Stamp(l.NowMS),
		"session": object{
			"id": l.SessionID, "started_at": journal.Stamp(l.StartedMS), "last_heartbeat_at": journal.Stamp(l.HeartbeatMS),
		},
		"receiver": rx, "journal": j,
	}
	if l.HeldSinceMS != 0 {
		out["hold"] = object{"since": journal.Stamp(l.HeldSinceMS)}
	}
	return out, nil
}

func (s *Server) capabilities(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	have := s.source.Live().Classes
	classes := []object{}
	for _, c := range profile.Classes {
		o := object{"class": c, "available": slices.Contains(have, c)}
		if o["available"] == false {
			o["reason"] = "adapter_unavailable"
		}
		classes = append(classes, o)
	}
	levels := []object{}
	for _, l := range authority.Levels {
		levels = append(levels, object{"level": l.Name, "scopes": l.Scopes})
	}
	return object{"receive_only": true, "profile_classes": classes, "permission_levels": levels}, nil
}

func (s *Server) profiles(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	return object{"profiles": s.allProfiles()}, nil
}

func (s *Server) duties(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	stored, err := s.journal.Duties(r.Context())
	if err != nil {
		return nil, err
	}
	now := s.source.Live().NowMS
	out := []object{}
	for _, d := range stored {
		out = append(out, dutyJSON(d, now))
	}
	return object{"duties": out}, nil
}

func dutyJSON(d journal.Duty, now int64) object {
	o := object{
		"id": d.ID, "profile_id": d.ProfileID, "cadence_seconds": float64(d.CadenceMS) / 1000,
		"source": d.Source, "state": d.State, "freshness": "never",
	}
	if d.State == "active" {
		setTime(o, "next_due_at", &d.NextDueAt)
	}
	if d.LastObservedAt != nil {
		setTime(o, "last_observed_at", d.LastObservedAt)
		o["freshness"] = "fresh"
		// Evidence from "the future" was taken before the clock went back. Its age is unknown.
		if age := now - *d.LastObservedAt; age > 2*d.CadenceMS || age < 0 {
			o["freshness"] = "stale"
		}
	}
	return o
}

func (s *Server) retention(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	k := s.source.Live().Retention
	return object{
		"spectra_seconds": int64(k.Spectra / time.Second), "observations_seconds": int64(k.Observations / time.Second),
		"events_seconds": int64(k.Events / time.Second), "audio_seconds": int64(k.Audio / time.Second), "audio_max_bytes": k.AudioMaxBytes,
		"discussions_seconds": int64(k.Discussions / time.Second),
	}, nil
}
