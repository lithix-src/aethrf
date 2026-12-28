package api

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
)

const problemsWindow = 24 * time.Hour

func (s *Server) logEntries(r *http.Request, who authority.Principal) (any, error) {
	p := query(r, "from", "to", "level", "part", "code", "job_id", "limit", "page_token")
	q := logs.Query{
		Level: logs.Level(p.values.Get("level")), Part: logs.Part(p.values.Get("part")), Code: p.slug("code"), JobID: p.values.Get("job_id"),
		Before: p.entry(),
	}
	q.From, q.To = p.window()
	if p.values.Has("level") && !q.Level.Valid() {
		p.fail("level must be debug, info, warn or error")
	}
	if p.values.Has("part") && !q.Part.Valid() {
		p.fail("part must be station, receiver, journal, api, network, agents or models")
	}
	if p.values.Has("job_id") && (q.JobID == "" || len(q.JobID) > 64) {
		p.fail("job_id is not a valid ID")
	}
	limit := p.limit()
	if p.err != nil {
		return nil, p.err
	}
	found, err := s.visible(r, who, s.log.Read(q), limit+1)
	if err != nil {
		return nil, err
	}
	out := s.logState(who)
	if len(found) > limit {
		found = found[:limit]
		out["next_page_token"] = base64.RawURLEncoding.EncodeToString(strconv.AppendInt([]byte("log:"), found[limit-1].ID, 10))
	}
	items := []object{}
	for _, e := range found {
		o := object{
			"id": e.ID, "at": logs.Stamp(e.At), "level": e.Level, "part": e.Part, "code": e.Code, "message": e.Message, "fields": e.Fields,
		}
		if e.Repeated > 0 {
			o["repeated"], o["last_at"] = e.Repeated, logs.Stamp(e.LastAt)
		}
		items = append(items, o)
	}
	out["entries"] = items
	return out, nil
}

func (s *Server) logProblems(r *http.Request, who authority.Principal) (any, error) {
	p := query(r, "from", "to")
	from, to := p.window()
	if p.err != nil {
		return nil, p.err
	}
	if to.IsZero() {
		// What was logged in this millisecond belongs to it.
		to = time.UnixMilli(s.source.Live().NowMS + 1)
	}
	if from.IsZero() {
		from = to.Add(-problemsWindow)
	}
	if !from.Before(to) {
		return nil, invalid("from must be before to")
	}
	found, err := s.visible(r, who, s.log.Read(logs.Query{From: from, To: to, Level: logs.Info}), 0)
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, one := range logs.Problems(found) {
		o := object{
			"code": one.Code, "part": one.Part, "level": one.Level, "message": one.Message, "times": one.Times,
			"first_at": logs.Stamp(one.FirstAt), "last_at": logs.Stamp(one.FinalAt), "fields": one.Fields,
		}
		if k := logs.Find(one.Code); k != nil {
			set(o, "means", k.Means)
			set(o, "advice", k.Advice)
		}
		if !one.OverAt.IsZero() {
			o["over_at"] = logs.Stamp(one.OverAt)
		}
		items = append(items, o)
	}
	out := s.logState(who)
	out["from"], out["to"], out["problems"] = logs.Stamp(from), logs.Stamp(to), items
	return out, nil
}

// logState says what the log cannot tell this caller.
func (s *Server) logState(who authority.Principal) object {
	since, onDisk := s.log.Kept()
	out := object{"on_disk": onDisk, "limited": !who.SeesAll()}
	if !since.IsZero() {
		out["kept_since"] = logs.Stamp(since)
	}
	return out
}

// visible leaves out what who may not know, and stops after most entries unless that is 0.
func (s *Server) visible(r *http.Request, who authority.Principal, all []logs.Entry, most int) ([]logs.Entry, error) {
	if who.SeesAll() {
		if most > 0 && len(all) > most {
			all = all[:most]
		}
		return all, nil
	}
	var out []logs.Entry
	mine := map[string]bool{}
	for _, e := range all {
		if most > 0 && len(out) == most {
			break
		}
		seen := logs.Auditors
		if k := logs.Find(e.Code); k != nil {
			seen = k.Seen
		}
		if seen == logs.Auditors {
			continue
		}
		if id := e.Fields.JobID; id != "" {
			may, known := mine[id]
			if !known {
				j, err := s.journal.Job(r.Context(), id)
				if err != nil && !errors.Is(err, journal.ErrNotFound) {
					return nil, err
				}
				may = err == nil && who.Sees(j.Who)
				mine[id] = may
			}
			if !may && seen == logs.OwnJobs {
				continue
			}
			if !may {
				e.Fields.JobID = ""
			}
		}
		e.Fields = e.Fields.Public()
		out = append(out, e)
	}
	return out, nil
}

func (p *params) window() (from, to time.Time) {
	if t := p.time("from", false); t != nil {
		from = *t
	}
	if t := p.time("to", false); t != nil {
		to = *t
	}
	return from, to
}

// entry is where a page of the log goes on.
func (p *params) entry() int64 {
	if !p.values.Has("page_token") {
		return 0
	}
	raw, err := base64.RawURLEncoding.DecodeString(p.values.Get("page_token"))
	if err == nil && len(raw) > 4 && string(raw[:4]) == "log:" {
		if id, err := strconv.ParseInt(string(raw[4:]), 10, 64); err == nil && id > 0 {
			return id
		}
	}
	p.fail("page_token is not one this station issued")
	return 0
}
