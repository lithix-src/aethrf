package station

import (
	"context"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/root"
)

func (s *Station) loadRoot(ctx context.Context) error {
	on, keys, recovery, err := s.journal.Reader().Root(ctx)
	s.root = root.Open(on, keys, recovery)
	return err
}

// Root implements api.Source.
func (s *Station) Root() *root.Set { return s.root }

// stillRoot checks again, in the station's loop, that the session of p did not end since p asked.
func (s *Station) stillRoot(p authority.Principal) error {
	if p.Root == "" {
		return nil
	}
	if _, ok := s.root.Session(p.Root); !ok {
		return authority.RootNeeded()
	}
	return nil
}

// doRooted is do for what changes how root is proven. Also while root is off, a login alone is not enough.
func (s *Station) doRooted(ctx context.Context, p authority.Principal, f func(disk context.Context, now time.Time) error) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if !p.Rooted() {
			return &authority.Refusal{Code: "root_needed", Detail: "setting root up begins at the station, with task root:setup"}
		}
		return f(disk, now)
	})
}

var errAlwaysRoot = authority.WrongState("the station's own socket is always root, and has nothing to prove")

// AskRoot implements api.Control.
func (s *Station) AskRoot(ctx context.Context, p authority.Principal, purpose root.Purpose, at root.Site) (q root.Question, err error) {
	if p.Local {
		return q, errAlwaysRoot
	}
	err = s.do(ctx, p, func(disk context.Context, _ time.Time) error {
		c, err := s.journal.Reader().Client(disk, p.ClientID)
		if err == nil {
			q, err = s.root.Ask(p.ClientID, c.Name, purpose, at)
		}
		return err
	})
	return q, err
}

// UnlockRoot implements api.Control.
func (s *Station) UnlockRoot(ctx context.Context, p authority.Principal, proof root.Proof) (one root.Session, token string, err error) {
	if p.Local {
		return one, "", errAlwaysRoot
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		proven, wrong, err := s.root.Check(p.ClientID, proof)
		if err != nil {
			if wrong > 0 && wrong%5 == 0 {
				if err := s.journal.RootRefused(disk, now, p.Attribution, wrong); err != nil {
					return err
				}
			}
			return err
		}
		if err := s.journal.RootUnlocked(disk, now, now.Add(proven.Lasts), p.Attribution, proven.Way, proven.Recovery); err != nil {
			return err
		}
		one, token = s.root.Begin(p.ClientID, proven, now.UnixMilli())
		return nil
	})
	return one, token, err
}

// LockRoot implements api.Control.
func (s *Station) LockRoot(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if !s.root.EndOf(p.ClientID) {
			return nil
		}
		return s.journal.RootLocked(disk, now, p.Attribution)
	})
}

// EndRootSession implements api.Control.
func (s *Station) EndRootSession(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		one, ok := s.root.Session(id)
		if !ok {
			return journal.ErrNotFound
		}
		s.root.EndSession(id)
		return s.journal.RootLocked(disk, now, authority.Attribution{ClientID: one.ClientID})
	})
}

// TurnOnRoot implements api.Control.
func (s *Station) TurnOnRoot(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		switch {
		case s.root.On():
			return nil
		case s.root.CodesLeft() == 0:
			return authority.WrongState("make recovery codes first, so that nobody is locked out")
		case !p.Rooted():
			return authority.RootNeeded()
		}
		if err := s.journal.TurnRootOn(disk, now, p.Attribution); err != nil {
			return err
		}
		s.root.TurnOn()
		return nil
	})
}

// ResetRoot implements api.Control.
func (s *Station) ResetRoot(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if !s.root.On() && len(s.root.Keys()) == 0 && s.root.CodesLeft() == 0 {
			return nil
		}
		if !p.Rooted() {
			return authority.RootNeeded()
		}
		if err := s.journal.ResetRoot(disk, now, p.Attribution); err != nil {
			return err
		}
		s.root.Reset()
		return s.endSearches(disk, now, p.Attribution) // Without root every login of an owner would see the exact place.
	})
}

// MakeSetupCode implements api.Control.
func (s *Station) MakeSetupCode(ctx context.Context, p authority.Principal, day bool) (code string, until time.Time, err error) {
	if day && !p.Local {
		return "", until, authority.Forbidden("only the station itself makes a code whose session lasts a day")
	}
	err = s.doRooted(ctx, p, func(_ context.Context, now time.Time) error {
		lasts := root.Usual
		if day {
			lasts = root.Day
		}
		code, until = s.root.NewSetupCode(lasts), now.Add(root.SetupFor)
		return nil
	})
	return code, until, err
}

// MakeRecoveryCodes implements api.Control.
func (s *Station) MakeRecoveryCodes(ctx context.Context, p authority.Principal, replace bool) (codes []string, err error) {
	err = s.doRooted(ctx, p, func(disk context.Context, now time.Time) error {
		if !replace && s.root.CodesLeft() > 0 {
			return authority.WrongState("there are recovery codes that still work. replace makes them worthless")
		}
		made, hashes := root.NewRecoveryCodes()
		if err := s.journal.SetRecoveryCodes(disk, now, p.Attribution, hashes); err != nil {
			return err
		}
		s.root.SetRecovery(hashes)
		codes = made
		return nil
	})
	return codes, err
}

// AddRootKey implements api.Control.
func (s *Station) AddRootKey(ctx context.Context, p authority.Principal, proof root.Proof) (k root.Key, err error) {
	if p.Local {
		return k, authority.WrongState("a key belongs to a login, and the station's own socket has none")
	}
	err = s.doRooted(ctx, p, func(disk context.Context, now time.Time) error {
		if len(s.root.Keys()) >= 64 {
			return authority.WrongState("there are 64 keys. Remove one first")
		}
		if k, err = s.root.NewKey(p.ClientID, proof); err != nil {
			return err
		}
		k.Name = proof.KeyName
		if k, err = s.journal.AddRootKey(disk, now, p.Attribution, k); err != nil {
			return err
		}
		s.root.AddKey(k)
		return nil
	})
	return k, err
}

// RemoveRootKey implements api.Control.
func (s *Station) RemoveRootKey(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if !slices.ContainsFunc(s.root.Keys(), func(k root.Key) bool { return k.ID == id }) {
			return journal.ErrNotFound
		}
		if !p.Rooted() {
			return authority.RootNeeded()
		}
		if err := s.journal.RemoveRootKey(disk, now, p.Attribution, id); err != nil {
			return err
		}
		s.root.RemoveKey(id)
		return nil
	})
}
