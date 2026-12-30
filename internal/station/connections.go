package station

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/limits"
	"github.com/lithix-src/aetherrf/internal/live"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/research"
)

// Connections implements api.Source.
func (s *Station) Connections() []models.State { return s.models.All() }

// TestConnection implements api.Control. It does not go through the station's loop,
// because it changes nothing there and must not wait for it.
func (s *Station) TestConnection(_ context.Context, _ authority.Principal, name string) (models.State, error) {
	c, ok := s.models.Test(name)
	if !ok {
		return c, journal.ErrNotFound
	}
	return c, nil
}

// Discussions implements api.Control.
func (s *Station) Discussions() *discuss.Engine { return s.discuss }

// talks gives the discussions what they need of the station.
type talks struct{ *Station }

func (t talks) Now() time.Time { return t.wall() }

func (t talks) Keep() time.Duration { return t.Live().Retention.Discussions }

func (t talks) PutDiscussion(ctx context.Context, q journal.Request, d journal.Discussion) error {
	return t.do(ctx, authority.SocketOwner(), func(disk context.Context, now time.Time) error { return t.journal.PutDiscussion(disk, now, q, d) })
}

func (t talks) RemoveDiscussion(ctx context.Context, id string) error {
	return t.do(ctx, authority.SocketOwner(), func(disk context.Context, now time.Time) error { return t.journal.RemoveDiscussion(disk, now, id) })
}

func (t talks) StillValid(ctx context.Context, p authority.Principal) error {
	return t.journal.Reader().StillValid(ctx, p, t.wall().UnixMilli())
}

// Permit mints an ordinary grant, so that queue, budget, record of who did it, revocation and
// the emergency stop hold for the station's own model as for every agent.
func (t talks) Permit(ctx context.Context, p authority.Principal, discussionID string, question int, within limits.Settings) (authority.Principal, error) {
	var recipes []string
	for _, all := range [][]profile.Profile{t.opts.Config.Profiles, t.Live().Recipes} {
		for _, one := range all {
			if p.MayUse(one.ID) {
				recipes = append(recipes, one.ID)
			}
		}
	}
	for _, one := range finder.Recipes() {
		if p.MayUse(one.ID) {
			recipes = append(recipes, one.ID)
		}
	}
	slices.Sort(recipes)
	g, _, err := t.Mint(ctx, p, fmt.Sprintf("%s-%d", discussionID, question), api.GrantRequest{
		AgentID: discuss.LocalAgent, TeamID: t.opts.Config.StationID, RunID: discussionID, Scopes: []authority.Scope{authority.Observe, authority.Submit},
		Profiles: slices.Compact(recipes), TTL: within.Time(limits.AnswerSeconds), MaxJobs: within.Of(limits.Scans) + within.Of(limits.Looks),
	})
	return authority.Principal{Kind: authority.Agent, Attribution: g.Who, Scopes: g.Scopes, Profiles: g.Profiles}, err
}

func (t talks) Watched(ctx context.Context, p authority.Principal) (string, *live.Session, bool) {
	for _, radio := range t.Live().Radios {
		all := []string{radio.ActiveJobID}
		if radio.Receiving != nil {
			all = all[:0]
			for _, j := range radio.Receiving.Jobs {
				all = append(all, j.ID)
			}
		}
		for _, id := range all {
			session := t.Session(id)
			if session == nil {
				continue
			}
			if j, err := t.journal.Reader().Job(ctx, id); err == nil && p.Sees(j.Who) {
				return id, session, t.opts.Config.Mode == evidence.ModeSimulation
			}
		}
	}
	return "", nil, false
}

func (t talks) Others() (out []discuss.Other) {
	for _, o := range t.elsewhere.All() {
		out = append(out, discuss.Other{ID: o.ID, Name: o.Name})
	}
	return out
}

func (t talks) Withdraw(ctx context.Context, agent authority.Principal) error {
	_, err := t.RevokeGrant(ctx, authority.SocketOwner(), agent.GrantID)
	return err
}

func (t talks) Recipe(id string, at *profile.Range) (string, error) {
	for _, all := range [][]profile.Profile{t.opts.Config.Profiles, finder.Recipes(), t.Live().Recipes} {
		for _, p := range all {
			if p.ID != id {
				continue
			}
			if _, err := p.With(profile.Overrides{Range: at}); err != nil {
				return "", err
			}
			if at == nil {
				return p.Title, nil
			}
			return fmt.Sprintf("%s, %d to %d MHz", p.Title, at.FromHz/1e6, at.ToHz/1e6), nil
		}
	}
	return "", fmt.Errorf("there is no recipe %s, and aetherrf_list_profiles and aetherrf_find_signals name those there are", id)
}

// Research implements api.Source.
func (s *Station) Research() *research.Set { return s.research }

// SetResearch implements api.Control.
func (s *Station) SetResearch(ctx context.Context, p authority.Principal, on []string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.SetResearch(disk, now, p.Attribution, s.opts.Config.Research.Services, on); err != nil {
			return err
		}
		s.research.Put(on)
		return nil
	})
}

func (t talks) On() []research.Service { return t.research.On() }

// Look sends a search, unless it holds something that must not leave the station.
func (t talks) Look(ctx context.Context, one research.Service, query string) (sent string, found []research.Page, refusal string, err error) {
	secret := []string{t.opts.Config.StationID}
	for _, r := range t.Live().Radios {
		secret = append(secret, r.Serial, r.Receiver.Serial, r.Expected, r.Found)
		if r.Kind.Remote() {
			secret = append(secret, radios.Host(r.Serial))
		}
	}
	for _, o := range t.elsewhere.All() {
		secret = append(secret, o.StationID, radios.Host(o.Address))
	}
	if sent, refusal = research.Allowed(query, secret); refusal != "" {
		return "", nil, refusal, nil
	}
	if wait := t.research.Waits(one.ID); wait > 0 {
		return "", nil, fmt.Sprintf("%s asked to wait for %v more.", one.Title, wait.Round(time.Second)), nil
	}
	found, err = t.research.Search(ctx, one, sent)
	return sent, found, "", err
}

// OfferedModels implements api.Control. Like a test, it stays out of the station's loop.
func (s *Station) OfferedModels(ctx context.Context, _ authority.Principal, name string) (models.List, error) {
	all, ok := s.models.Offers(ctx, name)
	if !ok {
		return all, journal.ErrNotFound
	}
	return all, nil
}

// ChooseModel implements api.Control.
func (s *Station) ChooseModel(ctx context.Context, p authority.Principal, name, model string) (out models.State, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		all := s.models.All()
		i := slices.IndexFunc(all, func(c models.State) bool { return c.Name == name })
		if i < 0 {
			return journal.ErrNotFound
		}
		configured := ""
		if c := s.inConfiguration(name); c != nil && !all[i].Moved {
			configured = c.Model
		}
		if err := s.journal.ChooseModel(disk, now, p.Attribution, name, configured, model); err != nil {
			return err
		}
		out, _ = s.models.Choose(name, model)
		return nil
	})
	return out, err
}

// inConfiguration is the connection of the configuration with this name, or nil.
func (s *Station) inConfiguration(name string) *config.Connection {
	for i, c := range s.opts.Config.Connections {
		if c.Name == name {
			return &s.opts.Config.Connections[i]
		}
	}
	return nil
}

// withoutThose leaves out the connections that an owner gave another address.
func withoutThose(all, moved []config.Connection) []config.Connection {
	return slices.DeleteFunc(slices.Clone(all), func(c config.Connection) bool {
		return slices.ContainsFunc(moved, func(m config.Connection) bool { return m.Name == c.Name })
	})
}

// SearchModels implements api.Control. It changes nothing, and stays out of the station's loop.
func (s *Station) SearchModels(ctx context.Context, _ authority.Principal, program, address string) []models.Tried {
	return s.models.Search(ctx, program, address)
}

var errOfTheFile = authority.WrongState("this connection belongs to the configuration, which has to be changed there")

// SetConnection implements api.Control.
func (s *Station) SetConnection(ctx context.Context, p authority.Principal, name, address, model string) (out models.State, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		preset, instead := s.inConfiguration(name), ""
		if preset != nil && !preset.Preset {
			return errOfTheFile
		}
		if preset != nil {
			instead = preset.URL
		}
		if err := s.journal.SetAddress(disk, now, p.Attribution, name, instead, address, model); err != nil {
			return err
		}
		out = s.models.Put(config.OnPage(name, address), model)
		return nil
	})
	return out, err
}

// ForgetConnection implements api.Control.
func (s *Station) ForgetConnection(ctx context.Context, p authority.Principal, name string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		all := s.models.All()
		i := slices.IndexFunc(all, func(c models.State) bool { return c.Name == name })
		if i < 0 {
			return journal.ErrNotFound
		}
		if !all[i].Moved {
			return errOfTheFile
		}
		if err := s.journal.SetAddress(disk, now, p.Attribution, name, "", "", ""); err != nil {
			return err
		}
		s.models.Restore(name, s.inConfiguration(name))
		return nil
	})
}
