package station

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/models"
	"github.com/lithix-src/aetherrf/internal/profile"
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

func (t talks) PutDiscussion(ctx context.Context, d journal.Discussion) error {
	return t.do(ctx, authority.SocketOwner(), func(disk context.Context, now time.Time) error { return t.journal.PutDiscussion(disk, now, d) })
}

func (t talks) RemoveDiscussion(ctx context.Context, id string) error {
	return t.do(ctx, authority.SocketOwner(), func(disk context.Context, now time.Time) error { return t.journal.RemoveDiscussion(disk, now, id) })
}

func (t talks) StillValid(ctx context.Context, p authority.Principal) error {
	return t.journal.Reader().StillValid(ctx, p, t.wall().UnixMilli())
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
	configured := s.opts.Config.Connections
	i := slices.IndexFunc(configured, func(c config.Connection) bool { return c.Name == name })
	if i < 0 {
		return out, journal.ErrNotFound
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.ChooseModel(disk, now, p.Attribution, name, configured[i].Model, model); err != nil {
			return err
		}
		out, _ = s.models.Choose(name, model)
		return nil
	})
	return out, err
}
