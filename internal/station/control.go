package station

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// A deadline of 0 seconds still has to survive the way from request to receiver.
const minStartWithin = time.Second

// soonest is how long a request that wants the receiver now may take to get it: a step of a refresh has to stop first.
func (s *Station) soonest() time.Duration {
	if s.stepFlight() != nil {
		return 2 * receiverGrace
	}
	return minStartWithin
}

// do runs f in the goroutine that owns the station, after checking there that the
// caller's credential has not ended in the meantime. Once f has begun it finishes, even
// if the caller goes away.
func (s *Station) do(ctx context.Context, p authority.Principal, f func(disk context.Context, now time.Time) error) error {
	reply := make(chan error, 1)
	command := func(disk context.Context) {
		now := s.wall()
		err := s.journal.Reader().StillValid(disk, p, now.UnixMilli())
		if err == nil {
			err = s.stillRoot(p)
		}
		if err == nil {
			err = f(disk, now)
		}
		reply <- err
	}
	select {
	case s.commands <- command:
		return <-reply
	case <-s.done:
		return &authority.Refusal{Code: "shutting_down", Detail: "the station is stopping"}
	case <-ctx.Done():
		return ctx.Err()
	}
}

// request fingerprints what a caller asked for, so that a reused key can be told from a
// repeated request.
func request(p authority.Principal, key, operation string, r any) (journal.Request, error) {
	raw, err := json.Marshal(r)
	if err != nil {
		return journal.Request{}, err
	}
	hash := sha256.Sum256(append([]byte(operation+"\n"), raw...))
	return journal.Request{Principal: p.ID(), Key: key, Hash: hash[:]}, nil
}

// Submit implements api.Control.
func (s *Station) Submit(ctx context.Context, p authority.Principal, key string, r api.JobRequest) (j journal.Job, replayed bool, err error) {
	q, err := request(p, key, "job", r)
	if err != nil {
		return j, false, err
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		reader := s.journal.Reader()
		id, err := reader.Replay(disk, q)
		if err != nil {
			return err
		}
		if replayed = id != ""; !replayed {
			if err := s.admissible(p, r); err != nil {
				return err
			}
			from, err := s.follows(disk, p, r)
			if err != nil {
				return err
			}
			declined := s.declines(p, r, now)
			if declined == "" && s.tooDeep(p, from) {
				declined = "follow_up_too_deep"
			}
			id, err = s.journal.Commission(disk, now, journal.Commission{
				Request: q, Who: p.Attribution, ProfileID: r.ProfileID, ParentJobID: from.parent, Depth: from.depth, InterpretationID: r.InterpretationID, Overrides: r.Overrides, ReceiverID: r.ReceiverID,
				StartWithin: max(r.StartWithin, s.soonest()), Declined: declined,
			})
			if err != nil {
				return err
			}
			s.reload(disk)
		}
		j, err = reader.Job(disk, id)
		return err
	})
	return j, replayed, err
}

// admissible checks what the caller may ask for and whether it makes sense.
func (s *Station) admissible(p authority.Principal, r api.JobRequest) error {
	if !p.MayUse(r.ProfileID) {
		return authority.Forbidden("this credential does not include profile " + r.ProfileID)
	}
	recipe, ok := s.profiles[r.ProfileID]
	if !ok {
		return authority.Invalid("there is no profile " + r.ProfileID)
	}
	if r.Overrides != nil && r.Overrides.Live && !p.Has(authority.Live) {
		return authority.Forbidden("this credential lacks live")
	}
	if r.Overrides != nil && r.Overrides.Manual() {
		if p.Kind != authority.Owner && !s.opts.Config.Policy.AllowManualOverrides {
			return authority.Forbidden("this station does not allow manual overrides")
		}
		if !p.Has(authority.OverrideRFParams) {
			return authority.Forbidden("this credential lacks override_rf_params")
		}
	}
	settings := profile.Overrides{} // Checked too, because one recipe needs some.
	if r.Overrides != nil {
		settings = *r.Overrides
	}
	if _, err := recipe.With(settings); err != nil {
		return authority.Invalid(err.Error())
	}
	if r.ReceiverID != "" && s.radio(r.ReceiverID) == nil {
		return authority.Invalid("there is no radio " + r.ReceiverID)
	}
	return nil
}

// declines returns why a valid request is refused now, or "".
func (s *Station) declines(p authority.Principal, r api.JobRequest, now time.Time) string {
	if s.held {
		return "emergency_stop"
	}
	recipe := s.asked(r.ProfileID, r.Overrides)
	able := s.candidates(r.ReceiverID, recipe)
	if !slices.ContainsFunc(able, func(r *radio) bool { return r.can(recipe) }) {
		return "adapter_unavailable"
	}
	mine := 0
	for _, q := range s.queue {
		if q.Who.ClientID == p.ClientID && q.Who.GrantID == p.GrantID {
			mine++
		}
	}
	if most := s.Limits(); mine >= most.Count(limits.WaitingEach) || len(s.queue) >= most.Count(limits.Waiting) {
		return "queue_full"
	}
	asks := journal.Queued{Who: p.Attribution, Overrides: r.Overrides}
	if r.StartWithin == 0 && s.wouldWait(waiting{job: asks, profile: recipe, live: r.Overrides != nil && r.Overrides.Live, radios: able}, now) {
		return "receiver_busy"
	}
	return ""
}

// Cancel implements api.Control.
func (s *Station) Cancel(ctx context.Context, p authority.Principal, id string) (j journal.Job, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		reader := s.journal.Reader()
		if j, err = reader.Job(disk, id); err != nil {
			return err
		}
		if !p.Sees(j.Who) {
			return journal.ErrNotFound
		}
		if !p.Owns(j.Who) {
			return authority.Forbidden("this job belongs to someone else")
		}
		switch j.State {
		case "queued", "running":
		case "stopping", "cancelled":
			return nil
		default:
			return authority.WrongState("the job already ended as " + j.State)
		}
		if err := s.journal.Withdraw(disk, now, id, "cancel_requested"); err != nil {
			return err
		}
		s.reload(disk)
		j, err = reader.Job(disk, id)
		return err
	})
	return j, err
}

// Mint implements api.Control.
func (s *Station) Mint(ctx context.Context, p authority.Principal, key string, r api.GrantRequest) (g journal.Grant, token string, err error) {
	q, err := request(p, key, "grant", r)
	if err != nil {
		return g, "", err
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		id, err := s.journal.Reader().Replay(disk, q)
		if err != nil {
			return err
		}
		if id != "" {
			g, err = s.journal.Reader().Grant(disk, id)
			return err
		}
		for _, scope := range r.Scopes {
			if !p.Has(scope) {
				return authority.Forbidden(fmt.Sprintf("this credential cannot delegate %s", scope))
			}
		}
		for _, name := range r.Profiles {
			if !p.MayUse(name) {
				return authority.Forbidden("this credential cannot delegate profile " + name)
			}
		}
		if err := s.knownProfiles(r.Profiles); err != nil {
			return err
		}
		secret, hash := authority.NewSecret("rfg")
		g, err = s.journal.Mint(disk, now, q, journal.Grant{
			Who:    authority.Attribution{ClientID: p.ClientID, AgentID: r.AgentID, TeamID: r.TeamID, RunID: r.RunID},
			Scopes: r.Scopes, Profiles: r.Profiles, MaxJobs: r.MaxJobs,
		}, r.TTL, hash)
		if err == nil {
			token = secret
		}
		return err
	})
	return g, token, err
}

func (s *Station) knownProfiles(names []string) error {
	for _, name := range names {
		if _, ok := s.profiles[name]; !ok && name != finder.All {
			return authority.Invalid("there is no profile " + name)
		}
	}
	return nil
}

// RevokeGrant implements api.Control.
func (s *Station) RevokeGrant(ctx context.Context, p authority.Principal, id string) (g journal.Grant, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if g, err = s.journal.Reader().Grant(disk, id); err != nil {
			return err
		}
		if !p.Sees(g.Who) {
			return journal.ErrNotFound
		}
		if !p.Owns(g.Who) {
			return authority.Forbidden("this grant belongs to another client")
		}
		if g, err = s.journal.RevokeGrant(disk, now, id); err != nil {
			return err
		}
		s.reload(disk)
		return nil
	})
	return g, err
}
