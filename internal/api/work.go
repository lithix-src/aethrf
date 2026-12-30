package api

import (
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// operations are the ones that change something. They alone hold Control.
type operations struct {
	*Server
	control Control
}

func (o operations) submit(r *http.Request, p authority.Principal) (any, error) {
	key, err := idempotencyKey(r)
	if err != nil {
		return nil, err
	}
	var b struct {
		ProfileID   *string    `json:"profile_id"`
		StartWithin *int64     `json:"start_within_seconds"`
		Parent      *string    `json:"parent_job_id"`
		Gains       *gainsBody `json:"gain_overrides"`
		BinWidthHz  *int64     `json:"bin_width_hz"`
		Live        bool       `json:"live"`
		Tune        *struct {
			FrequencyHz *int64 `json:"frequency_hz"`
			Seconds     *int64 `json:"seconds"`
			Program     *int64 `json:"program"`
		} `json:"tune"`
		Range *struct {
			FromHz *int64 `json:"from_hz"`
			ToHz   *int64 `json:"to_hz"`
		} `json:"range"`
		MakeRoom bool    `json:"make_room"`
		Receiver *string `json:"receiver_id"`
		Approves *string `json:"interpretation_id"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	req := JobRequest{
		ProfileID:   f.slug("profile_id", b.ProfileID),
		StartWithin: time.Duration(f.integer("start_within_seconds", b.StartWithin, 0, 3600)) * time.Second,
	}
	if b.Parent != nil {
		req.ParentJobID = f.label("parent_job_id", b.Parent)
	}
	if b.Approves != nil {
		req.InterpretationID = f.label("interpretation_id", b.Approves)
	}
	if b.Receiver != nil {
		req.ReceiverID = f.slug("receiver_id", b.Receiver)
	}
	if b.Gains != nil || b.BinWidthHz != nil || b.Live || b.Tune != nil || b.Range != nil || b.MakeRoom {
		req.Overrides = &profile.Overrides{Gains: f.gains(b.Gains), Live: b.Live, MakeRoom: b.MakeRoom}
		if b.BinWidthHz != nil {
			req.Overrides.BinWidthHz = f.integer("bin_width_hz", b.BinWidthHz, 10_000, 1_000_000)
		}
		if b.Tune != nil {
			// Which frequencies can be heard is decided in one place, for profiles too.
			req.Overrides.Tune = &profile.Tune{FrequencyHz: given(f, "tune.frequency_hz", b.Tune.FrequencyHz)}
			if b.Tune.Program != nil {
				req.Overrides.Tune.Program = int(f.integer("tune.program", b.Tune.Program, 1, 65535))
			}
			if b.Tune.Seconds != nil {
				req.Overrides.Tune.Seconds = int(f.integer("tune.seconds", b.Tune.Seconds, 5, 120))
			}
		}
		if b.Range != nil {
			req.Overrides.Range = &profile.Range{FromHz: given(f, "range.from_hz", b.Range.FromHz), ToHz: given(f, "range.to_hz", b.Range.ToHz)}
		}
	}
	if f.err != nil {
		return nil, f.err
	}
	j, replayed, err := o.control.Submit(r.Context(), p, key, req)
	switch {
	case err != nil:
		return nil, err
	case j.State == "declined":
		return nil, &problem{Status: http.StatusUnprocessableEntity, Code: "declined", Reason: j.Reason, Detail: "the station will not run this; see reason"}
	case replayed:
		return jobJSON(j), nil
	}
	return &reply{http.StatusAccepted, jobJSON(j)}, nil
}

func (o operations) cancel(r *http.Request, p authority.Principal) (any, error) {
	j, err := o.control.Cancel(r.Context(), p, r.PathValue("job_id"))
	if err != nil {
		return nil, err
	}
	return jobJSON(j), nil
}

func (s *Server) grantJSON(g journal.Grant) object {
	o := object{
		"id": g.ID, "scopes": g.Scopes, "profiles": g.Profiles, "max_jobs": g.MaxJobs, "jobs_used": g.JobsUsed,
		"state": g.State(s.source.Live().NowMS), "expires_at": journal.Stamp(g.ExpiresAt),
	}
	who := g.Who
	who.GrantID = "" // It is the id.
	setWho(o, who)
	return o
}

func (o operations) mint(r *http.Request, p authority.Principal) (any, error) {
	key, err := idempotencyKey(r)
	if err != nil {
		return nil, err
	}
	var b struct {
		AgentID  *string            `json:"agent_id"`
		TeamID   *string            `json:"team_id"`
		RunID    *string            `json:"run_id"`
		Scopes   *[]authority.Scope `json:"scopes"`
		Profiles *[]string          `json:"profiles"`
		TTL      *int64             `json:"ttl_seconds"`
		MaxJobs  *int64             `json:"max_jobs"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	req := GrantRequest{
		AgentID: f.label("agent_id", b.AgentID), TeamID: f.label("team_id", b.TeamID), RunID: f.label("run_id", b.RunID),
		Scopes: f.scopes(b.Scopes, authority.GrantScopes), Profiles: f.profiles(b.Profiles),
		TTL:     time.Duration(f.integer("ttl_seconds", b.TTL, 1, 86400)) * time.Second,
		MaxJobs: f.integer("max_jobs", b.MaxJobs, 0, 1000),
	}
	f.check(len(req.Scopes) > 0, "scopes must name at least one scope")
	if f.err != nil {
		return nil, f.err
	}
	g, token, err := o.control.Mint(r.Context(), p, key, req)
	if err != nil {
		return nil, err
	}
	out := o.grantJSON(g)
	if token == "" {
		return out, nil
	}
	out["token"] = token
	return &reply{http.StatusCreated, out}, nil
}

func (s *Server) grant(r *http.Request, p authority.Principal) (any, error) {
	g, err := s.journal.Grant(r.Context(), r.PathValue("grant_id"))
	if err == nil && !p.Sees(g.Who) {
		err = journal.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.grantJSON(g), nil
}

func (o operations) revokeGrant(r *http.Request, p authority.Principal) (any, error) {
	g, err := o.control.RevokeGrant(r.Context(), p, r.PathValue("grant_id"))
	if err != nil {
		return nil, err
	}
	return o.grantJSON(g), nil
}
