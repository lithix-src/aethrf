package station

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/stations"
)

// Stations implements api.Source.
func (s *Station) Stations() *stations.Set { return s.elsewhere }

// PutStation implements api.Control. It asks the other station before it goes into the station's
// loop, which must not wait for a network.
func (s *Station) PutStation(ctx context.Context, p authority.Principal, next journal.OtherStation) error {
	old, known := s.elsewhere.Find(next.ID)
	if next.Login == "" {
		if !known || old.Fingerprint != next.Fingerprint {
			return &authority.Refusal{Code: "invalid_parameter", Detail: "login is required for a new station and for another fingerprint"}
		}
		next.Login = old.Login
	}
	same := known && old.Address == next.Address && old.Fingerprint == next.Fingerprint && old.Login == next.Login
	var tried stations.Tried
	if !same {
		var err error
		if tried, err = s.elsewhere.Try(ctx, next); err != nil {
			return err
		}
	}
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		kept, err := s.journal.PutOtherStation(disk, now, p.Attribution, next)
		if err != nil {
			return err
		}
		if same {
			s.elsewhere.Rename(next.ID, next.Name)
		} else {
			s.elsewhere.Put(tried, kept)
		}
		return nil
	})
}

// RemoveStation implements api.Control.
func (s *Station) RemoveStation(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.RemoveOtherStation(disk, now, p.Attribution, id); err != nil {
			return err
		}
		s.elsewhere.Remove(id)
		return nil
	})
}
