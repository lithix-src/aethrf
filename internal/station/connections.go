package station

import (
	"context"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/models"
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
