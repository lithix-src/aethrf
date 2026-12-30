package station

import (
	"context"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/dashboard"
	"github.com/lithix-src/aetherrf/internal/discuss"
	"github.com/lithix-src/aetherrf/internal/journal"
)

// arranger says in one word who changes the first page. Everyone who sees it may know that much.
func arranger(p authority.Principal) string {
	switch {
	case p.GrantID == "" && p.AgentID == discuss.LocalAgent:
		return "local_agent"
	case p.Kind == authority.Agent:
		return "agent"
	case p.Kind == authority.Owner:
		return "owner"
	}
	return "login"
}

func (s *Station) loadDashboard(ctx context.Context) error {
	now, err := s.journal.Reader().Shown(ctx)
	if err == nil && now != nil {
		s.live.viewID = now.ViewID
	}
	return err
}

// Arrange implements api.Control.
func (s *Station) Arrange(ctx context.Context, p authority.Principal, v dashboard.View) error {
	return s.rearrange(ctx, p, func(disk context.Context, now time.Time) (string, error) {
		return s.journal.Arrange(disk, now, arranger(p), p.Attribution, v)
	})
}

// StepBack implements api.Control.
func (s *Station) StepBack(ctx context.Context, p authority.Principal) error {
	return s.rearrange(ctx, p, func(disk context.Context, now time.Time) (string, error) {
		id, err := s.journal.StepBack(disk, now, arranger(p), p.Attribution)
		if errors.Is(err, journal.ErrUsualPage) {
			err = authority.WrongState("the usual page is shown, and nothing comes before it")
		}
		return id, err
	})
}

// ShowUsualPage implements api.Control.
func (s *Station) ShowUsualPage(ctx context.Context, p authority.Principal) error {
	return s.rearrange(ctx, p, func(disk context.Context, now time.Time) (string, error) {
		return "", s.journal.ShowUsualPage(disk, now, arranger(p), p.Attribution)
	})
}

func (s *Station) rearrange(ctx context.Context, p authority.Principal, change func(disk context.Context, now time.Time) (string, error)) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		id, err := change(disk, now)
		if err == nil {
			s.update(func(l *liveState) { l.viewID = id })
		}
		return err
	})
}
