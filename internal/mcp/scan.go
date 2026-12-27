package mcp

import (
	"context"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Scan is a job that the station's own model asked for.
type Scan struct{ JobID, State, Reason, ObservationID string }

// Submit asks for a scan as an agent, whose grant limits it. If the station refuses, the
// text says why, in words for a model.
func (b *Toolbox) Submit(ctx context.Context, agent authority.Principal, key, profileID string, frequencyHz int64, at *profile.Range, within time.Duration) (s Scan, refused string, err error) {
	body := object{"profile_id": profileID, "start_within_seconds": int(within / time.Second)}
	if frequencyHz > 0 {
		body["tune"] = object{"frequency_hz": frequencyHz}
	}
	if at != nil {
		body["range"] = at
	}
	var j job
	_, err = b.asked(ctx, agent).request(http.MethodPost, "/v1/jobs", nil, key, body, &j)
	return b.scan(j, err)
}

// Look returns the present state of a scan.
func (b *Toolbox) Look(ctx context.Context, agent authority.Principal, jobID string) (s Scan, refused string, err error) {
	return b.scan(b.asked(ctx, agent).job(jobID))
}

// Ended reports whether nothing more will happen to it.
func (s Scan) Ended() bool { return !job{State: s.State}.open() }

func (b *Toolbox) asked(ctx context.Context, p authority.Principal) *call {
	return &call{ctx: ctx, server: &server{api: b.as(p), log: b.log, limits: b.limits}, who: p}
}

func (b *Toolbox) scan(j job, err error) (Scan, string, error) {
	if err == nil {
		return Scan{j.ID, j.State, j.Reason, j.ObservationID}, "", nil
	}
	r := asRefusal(err)
	if r.Code == "internal" {
		return Scan{}, "", err
	}
	r.advise()
	why := r.Detail
	if r.Reason != "" {
		why = r.Reason + ": " + why
	}
	return Scan{}, why + " " + r.Advice, nil
}
