package station

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// loadProfiles gathers the config's profiles and the custom recipes. If both use an ID,
// the config wins: it is what the owner wrote down.
func (s *Station) loadProfiles(ctx context.Context) error {
	for _, p := range s.opts.Config.Profiles {
		s.profiles[p.ID] = p
	}
	for _, p := range finder.Recipes() {
		s.profiles[p.ID] = p
	}
	custom, err := s.journal.Reader().Recipes(ctx)
	if err != nil {
		return fmt.Errorf("load recipes: %w", err)
	}
	for _, p := range custom {
		if finder.Reserved(p.ID) {
			s.log.Write(logs.RecipeLeftOut, logs.Fields{ProfileID: p.ID, Detail: "The finder needs its name now."})
			continue
		}
		if s.configured(p.ID) {
			s.log.Write(logs.RecipeLeftOut, logs.Fields{ProfileID: p.ID, Detail: "The configuration has one with the same ID."})
			continue
		}
		s.recipes = append(s.recipes, p)
		s.profiles[p.ID] = p
	}
	s.showRecipes()
	return nil
}

func (s *Station) configured(id string) bool {
	return slices.ContainsFunc(s.opts.Config.Profiles, func(p profile.Profile) bool { return p.ID == id })
}

// showRecipes gives the API its own copy.
func (s *Station) showRecipes() {
	shown := slices.Clone(s.recipes)
	s.update(func(l *liveState) { l.recipes = shown })
}

// free says why a custom recipe cannot change now. A standing duty's baseline must never
// change silently, nor may a job that was already accepted.
func (s *Station) free(id string) error {
	if s.configured(id) {
		return authority.WrongState("this recipe belongs to the config file")
	}
	if finder.Reserved(id) {
		return authority.WrongState("this name belongs to the finder; choose another one")
	}
	for _, d := range s.duties {
		if d.ProfileID == id {
			return authority.WrongState("standing duty " + d.ID + " uses this recipe; save it under another ID")
		}
	}
	if slices.ContainsFunc(s.queue, func(q journal.Queued) bool { return q.ProfileID == id }) {
		return authority.WrongState("a waiting job uses this recipe")
	}
	return nil
}

func same(a, b profile.Profile) bool {
	return reflect.DeepEqual(a, b)
}

// PutProfile implements api.Control.
func (s *Station) PutProfile(ctx context.Context, p authority.Principal, recipe profile.Profile) error {
	if err := recipe.Validate(); err != nil {
		return authority.Invalid(err.Error())
	}
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if old, ok := s.profiles[recipe.ID]; ok && !s.configured(recipe.ID) && same(old, recipe) {
			return nil
		}
		if err := s.free(recipe.ID); err != nil {
			return err
		}
		if err := s.journal.SaveRecipe(disk, now, p.Attribution, recipe); err != nil {
			return err
		}
		s.dropRecipe(recipe.ID)
		at, _ := slices.BinarySearchFunc(s.recipes, recipe.ID, func(p profile.Profile, id string) int {
			if p.ID < id {
				return -1
			}
			return 1
		})
		s.recipes = slices.Insert(s.recipes, at, recipe)
		s.profiles[recipe.ID] = recipe
		s.showRecipes()
		return nil
	})
}

func (s *Station) dropRecipe(id string) {
	s.recipes = slices.DeleteFunc(s.recipes, func(p profile.Profile) bool { return p.ID == id })
	delete(s.profiles, id)
}

// RemoveProfile implements api.Control.
func (s *Station) RemoveProfile(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if _, ok := s.profiles[id]; !ok {
			return journal.ErrNotFound
		}
		if err := s.free(id); err != nil {
			return err
		}
		if err := s.journal.RemoveRecipe(disk, now, p.Attribution, id); err != nil {
			return err
		}
		s.dropRecipe(id)
		s.showRecipes()
		return nil
	})
}

// SetUI implements api.Control.
func (s *Station) SetUI(ctx context.Context, p authority.Principal, ui config.UI) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.SetUI(disk, now, p.Attribution, s.opts.Config.UI, ui); err != nil {
			return err
		}
		s.update(func(l *liveState) { l.ui = ui })
		return nil
	})
}

// SetAgentAccess implements api.Control.
func (s *Station) SetAgentAccess(ctx context.Context, p authority.Principal, on bool) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.SetAgentAccess(disk, now, p.Attribution, s.opts.Config.MCP.Enabled, on); err != nil {
			return err
		}
		s.update(func(l *liveState) { l.agentAccess = on })
		s.log.Write(logs.AgentAccess, logs.Fields{Enabled: &on, ClientID: p.ClientID})
		return nil
	})
}
