package station

import (
	"context"

	"github.com/lithix-src/aetherrf/internal/authority"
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
