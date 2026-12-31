package station

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// codeWorks is how long someone has to scan a one-time code.
const codeWorks = 15 * time.Minute

// Enroll implements api.Control.
func (s *Station) Enroll(ctx context.Context, p authority.Principal, c journal.Client, oneTime bool) (enrolled journal.Client, secret string, err error) {
	if c.Kind == authority.Owner && !p.Local {
		return c, "", authority.Forbidden("an owner can be enrolled only on the station itself, through its socket")
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.knownProfiles(c.Profiles); err != nil {
			return err
		}
		var hash []byte
		secret, hash = authority.NewSecret("rfc")
		if oneTime {
			secret, hash = authority.NewSecret("rfc_once")
			c.CodeUntil = now.Add(codeWorks).UnixMilli()
		}
		if err := s.journal.EndUnusedCodes(disk, now); err != nil {
			return err
		}
		enrolled, err = s.journal.Enroll(disk, now, c, hash)
		return err
	})
	return enrolled, secret, err
}

// UseCode implements api.Control.
func (s *Station) UseCode(ctx context.Context, p authority.Principal, hash []byte) (c journal.Client, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		c, err = s.journal.UseCode(disk, now, p.ClientID, hash)
		return err
	})
	return c, err
}

// RevokeClient implements api.Control.
func (s *Station) RevokeClient(ctx context.Context, p authority.Principal, id string) (c journal.Client, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		c, err = s.endLogin(disk, now, p.Attribution, id)
		return err
	})
	return c, err
}

// endLogin ends a login and everything that hangs on it: its grants, its work, and what it reported to the mesh.
func (s *Station) endLogin(disk context.Context, now time.Time, by authority.Attribution, id string) (journal.Client, error) {
	c, err := s.journal.RevokeClient(disk, now, id)
	if err != nil {
		return c, err
	}
	s.root.Forget(id)
	s.reload(disk)
	return c, errors.Join(s.phones.Drop(id), s.dropSourcesOf(disk, now, by, id))
}

// checkDuty says why a duty cannot run with the profiles the station has.
func (s *Station) checkDuty(d config.Duty) error {
	p, ok := s.profiles[d.ProfileID]
	if !ok {
		return authority.Invalid("there is no profile " + d.ProfileID)
	}
	if _, err := p.With(profile.Overrides{}); err != nil {
		return authority.Invalid(d.ProfileID + " has no range of its own. Save a recipe for the range, and use that one")
	}
	if d.ReceiverID != "" && s.radio(d.ReceiverID) == nil {
		return authority.Invalid("there is no radio " + d.ReceiverID)
	}
	if d.Cadence < p.MaxDuration {
		return authority.Invalid(fmt.Sprintf("the cadence must be at least the profile's max_duration, %v", p.MaxDuration))
	}
	return nil
}

func (s *Station) storedDuty(ctx context.Context, id string) (journal.Duty, error) {
	all, err := s.journal.Reader().Duties(ctx)
	if err != nil {
		return journal.Duty{}, err
	}
	for _, d := range all {
		if d.ID == id {
			return d, nil
		}
	}
	return journal.Duty{}, journal.ErrNotFound
}

var errConfigDuty = authority.WrongState("this duty belongs to the config file")

// PutDuty implements api.Control.
func (s *Station) PutDuty(ctx context.Context, p authority.Principal, d config.Duty) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.checkDuty(d); err != nil {
			return err
		}
		if r := s.radio(d.ReceiverID); r != nil && !r.can(s.profiles[d.ProfileID]) {
			return authority.Invalid("the radio " + r.id + " cannot do what " + d.ProfileID + " asks for")
		}
		if old, err := s.storedDuty(disk, d.ID); err == nil && old.Source == "config" && old.State == "active" {
			return errConfigDuty
		} else if err != nil && !errors.Is(err, journal.ErrNotFound) {
			return err
		}
		next, err := s.journal.PutDuty(disk, now, p.Attribution, d)
		if err != nil {
			return err
		}
		s.dropDuty(d.ID)
		s.addAPIDuty(d, next)
		return nil
	})
}

// addAPIDuty keeps API duties after the config's, in order of their IDs, so that ties
// are broken the same way after a restart.
func (s *Station) addAPIDuty(d config.Duty, next time.Time) {
	at := len(s.opts.Config.Duties)
	for at < len(s.duties) && s.duties[at].ID < d.ID {
		at++
	}
	s.duties = slices.Insert(s.duties, at, &duty{Duty: d, profile: s.profiles[d.ProfileID], next: next})
}

func (s *Station) dropDuty(id string) {
	s.duties = slices.DeleteFunc(s.duties, func(d *duty) bool { return d.ID == id })
}

// RetireDuty implements api.Control.
func (s *Station) RetireDuty(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		d, err := s.storedDuty(disk, id)
		if err != nil {
			return err
		}
		if d.Source == "config" {
			return errConfigDuty
		}
		if err := s.journal.RetireDuty(disk, now, p.Attribution, configDuty(d)); err != nil {
			return err
		}
		s.dropDuty(id)
		return nil
	})
}

func configDuty(d journal.Duty) config.Duty {
	return config.Duty{ID: d.ID, ReceiverID: d.ReceiverID, ProfileID: d.ProfileID, Cadence: time.Duration(d.CadenceMS) * time.Millisecond}
}

// loadAPIDuties resumes the duties that the API manages. One that no longer fits the
// config is retired: the station must start, and must not guess.
func (s *Station) loadAPIDuties(ctx context.Context, now time.Time) error {
	stored, err := s.journal.Reader().Duties(ctx)
	if err != nil {
		return err
	}
	for _, d := range stored {
		if d.Source != "api" || d.State != "active" {
			continue
		}
		c := configDuty(d)
		if why := s.checkDuty(c); why != nil {
			s.log.Write(logs.DutyRetired, logs.Fields{DutyID: d.ID, ProfileID: d.ProfileID, Detail: why.Error()})
			if err := s.journal.RetireDuty(ctx, now, authority.Attribution{}, c); err != nil {
				return err
			}
			continue
		}
		s.addAPIDuty(c, time.UnixMilli(d.NextDueAt))
	}
	return nil
}

// SetRetention implements api.Control.
func (s *Station) SetRetention(ctx context.Context, p authority.Principal, keep config.Retention) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		configured := s.opts.Config.Retention
		keep.Interval = configured.Interval
		keep.Audio, keep.AudioMaxBytes = cmp.Or(keep.Audio, s.keep.Audio), cmp.Or(keep.AudioMaxBytes, s.keep.AudioMaxBytes)
		keep.Video, keep.VideoMaxBytes = cmp.Or(keep.Video, s.keep.Video), cmp.Or(keep.VideoMaxBytes, s.keep.VideoMaxBytes)
		keep.Discussions = cmp.Or(keep.Discussions, s.keep.Discussions)
		if err := s.journal.SetRetention(disk, now, p.Attribution, configured, keep); err != nil {
			return err
		}
		s.keep = keep
		s.update(func(l *liveState) { l.keep = keep })
		return nil
	})
}

// ExpectReceiver implements api.Control.
func (s *Station) ExpectReceiver(ctx context.Context, p authority.Principal, serial string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if s.opts.Config.Mode != evidence.ModeHackRF {
			return authority.WrongState("a simulated station has no receiver to choose")
		}
		if slices.Contains(s.others(s.radios[0]), serial) {
			return authority.WrongState("this radio is registered as another one of the station; remove it there first")
		}
		if err := s.journal.ExpectSerial(disk, now, p.Attribution, serial); err != nil {
			return err
		}
		s.knowMain(serial)
		return nil
	})
}

// SetHardwareDefaults implements api.Control.
func (s *Station) SetHardwareDefaults(ctx context.Context, p authority.Principal, g profile.Gains) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return s.journal.SetHardwareDefaults(disk, now, p.Attribution, g)
	})
}

// SetAntenna implements api.Control.
func (s *Station) SetAntenna(ctx context.Context, p authority.Principal, a finder.Antenna) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		s.fresh.stale = true
		return s.journal.SetAntenna(disk, now, p.Attribution, a)
	})
}

// Hold implements api.Control. The radios stop first: safety does not wait for a
// disk. If the journal then fails, the hold is in force but would not survive a restart,
// and the owner is told that the call failed.
func (s *Station) Hold(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		for _, f := range s.flights() {
			s.stopFlight(f, "emergency_stop")
		}
		if !s.held {
			s.held = true
			s.update(func(l *liveState) { l.heldSinceMS = now.UnixMilli() })
			s.log.Write(logs.ReceiverHeld, logs.Fields{})
		}
		since, err := s.journal.Hold(disk, now, p.Attribution)
		if err != nil {
			return fmt.Errorf("the receiver is held, but this could not be recorded: %w", err)
		}
		s.update(func(l *liveState) { l.heldSinceMS = since })
		return nil
	})
}

// Release implements api.Control.
func (s *Station) Release(ctx context.Context, p authority.Principal) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if err := s.journal.Release(disk, now, p.Attribution); err != nil {
			return err
		}
		if s.held {
			s.held, s.heldUntil = false, now
			s.update(func(l *liveState) { l.heldSinceMS = 0 })
			s.log.Write(logs.ReceiverReleased, logs.Fields{})
		}
		return nil
	})
}
