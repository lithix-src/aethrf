package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/refresh"
)

// refresh says how current everything is that arrives here, and what is new or unusually busy.
func (s *Server) refresh(r *http.Request, p authority.Principal) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	return s.refreshJSON(r.Context(), p)
}

func (s *Server) refreshJSON(ctx context.Context, p authority.Principal) (object, error) {
	l := s.source.Live()
	since, err := s.journal.Here(ctx, l.NowMS, refresh.Days)
	if err != nil {
		return nil, err
	}
	found, err := s.found(ctx, l, since)
	if err != nil {
		return nil, err
	}
	news, summary := s.news(found, l.NowMS)
	out := object{
		"as_of": journal.Stamp(l.NowMS), "every_seconds": int64(l.Refresh.Every / time.Second), "news": news, "news_summary": summary,
	}
	kinds, oldest, missing := []object{}, int64(0), false
	for _, k := range found.kinds {
		kinds = append(kinds, k.json())
		if !k.can {
			continue
		}
		missing = missing || k.at == 0
		if oldest == 0 || k.at < oldest {
			oldest = k.at
		}
	}
	out["kinds"] = kinds
	if !missing && oldest != 0 {
		out["looked_at"] = journal.Stamp(oldest)
	}
	if l.Refresh.NextMS != 0 {
		out["next_at"] = journal.Stamp(max(l.Refresh.NextMS, l.NowMS))
	}
	if l.MovedMS != 0 {
		out["moved_at"] = journal.Stamp(l.MovedMS)
	}
	if l.Refresh.Round != nil {
		out["round"] = roundJSON(l.Refresh.Round, p)
	}
	out["summary"] = howCurrent(l, oldest, missing)
	return out, nil
}

func howCurrent(l Live, oldest int64, missing bool) string {
	text := ""
	if oldest != 0 && !missing {
		text = "Everything was looked at in the last " + roughly(time.Duration(max(l.NowMS-oldest, 60_000))*time.Millisecond) + "."
	} else if missing {
		text = "Not everything was looked at yet here."
	} else {
		text = "No radio of this station can look for anything now."
	}
	if r := l.Refresh.Round; !r.Over() {
		left, tried := r.Left()
		if r.State == refresh.Waiting {
			return text + fmt.Sprintf(" A refresh has done %d of %d steps. Someone uses the radio, and it goes on afterwards.", tried, len(r.Steps))
		}
		return text + fmt.Sprintf(" A refresh is under way: %d of %d steps, about %s left.", tried, len(r.Steps), roughly(time.Duration(left)*time.Second))
	}
	switch {
	case l.HeldSinceMS != 0:
		return text + " The owner holds the receiver, so nothing looks."
	case l.Refresh.NextMS == 0:
		return text + " The station does not look by itself."
	case l.Refresh.NextMS <= l.NowMS:
		return text + " The station looks again as soon as a radio is free."
	}
	return text + " The station looks again in " + roughly(time.Duration(l.Refresh.NextMS-l.NowMS)*time.Millisecond) + ", if a radio is free then."
}

func roundJSON(r *refresh.Round, p authority.Principal) object {
	by, steps := "station", []object{}
	if r.Requested {
		by = "request"
	}
	for _, one := range r.Steps {
		title := one.Recipe
		if a, ok := refresh.Of(one.Kind); ok {
			title = a.Title
		}
		o := object{"kind": one.Kind, "title": title, "profile_id": one.Recipe, "state": one.State}
		set(o, "reason", one.Reason)
		set(o, "observation_id", one.ObservationID)
		if p.Sees(r.Who) {
			set(o, "job_id", one.JobID)
		}
		steps = append(steps, o)
	}
	left, tried := r.Left()
	out := object{"id": r.ID, "state": r.State, "by": by, "started_at": journal.Stamp(r.StartedMS), "done": tried, "total": len(r.Steps), "steps": steps}
	set(out, "reason", r.Reason)
	if r.Over() {
		out["ended_at"] = journal.Stamp(r.EndedMS)
		done := 0
		for _, one := range r.Steps {
			if one.State == refresh.Done {
				done++
			}
		}
		out["done"] = done
	} else {
		out["seconds_left"] = left
	}
	return out
}

func (o operations) startRefresh(r *http.Request, p authority.Principal) (any, error) {
	b := struct {
		Kinds *[]refresh.Kind `json:"kinds"`
		Moved bool            `json:"moved"`
	}{}
	if r.ContentLength != 0 {
		if err := decode(r, &b); err != nil {
			return nil, err
		}
	}
	kinds := []refresh.Kind{}
	for _, a := range refresh.Kinds {
		kinds = append(kinds, a.Kind)
	}
	if b.Kinds != nil {
		kinds = *b.Kinds
	}
	f := &fields{}
	f.check(len(kinds) > 0, "kinds must name at least one kind, or be absent for all")
	for i, k := range kinds {
		_, ok := refresh.Of(k)
		f.check(ok && !slices.Contains(kinds[:i], k), "kinds must be different ones of television, fm_radio, weather_radio, aircraft, ships, sensors and everything")
	}
	if f.err != nil {
		return nil, f.err
	}
	started, declined, err := o.control.StartRefresh(r.Context(), p, kinds, b.Moved)
	if err != nil {
		return nil, err
	}
	if declined != "" {
		return nil, &problem{Status: http.StatusUnprocessableEntity, Code: "declined", Reason: declined, Detail: "the station will not refresh now; see reason"}
	}
	out, err := o.refreshJSON(r.Context(), p)
	if err != nil || !started {
		return out, err
	}
	return &reply{http.StatusAccepted, out}, nil
}

func (o operations) stopRefresh(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.StopRefresh(r.Context(), p); err != nil {
		return nil, err
	}
	return o.refreshJSON(r.Context(), p)
}

func (o operations) setRefresh(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Every *int64 `json:"every_seconds"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	every := f.integer("every_seconds", b.Every, 0, int64(refresh.Most/time.Second))
	f.check(every == 0 || every >= int64(refresh.Least/time.Second), "every_seconds must be 0 for never, or at least 600")
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetRefresh(r.Context(), p, time.Duration(every)*time.Second); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

// kindOf is the kind of channels that a kind of a refresh renews.
func kindOf(k refresh.Kind) (channels.Kind, bool) {
	i := slices.Index([]refresh.Kind{refresh.Television, refresh.FMRadio, refresh.WeatherRadio}, k)
	if i < 0 {
		return channels.Kind{}, false
	}
	return channels.Kinds[i], true
}
