package station

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/devices"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const (
	// searchTime is how long the station listens for the owner's remote.
	searchTime = 2 * time.Minute
	// searchKept is how long a found remote waits to be confirmed. Then its code is forgotten.
	searchKept = 5 * time.Minute
	// searchWait is how long the search may wait for the receiver.
	searchWait = 2 * time.Minute
)

// search is the one discovery of a remote. It is never written to the journal or the log.
type search struct {
	id, jobID   string
	frequencyHz int64
	heard       devices.Discovery
	until       time.Time // When it is forgotten.
}

// hear is given to the receiver only while an owner searches.
func (s *Station) hear(q *search) func(devices.Press) {
	return func(p devices.Press) {
		q.heard.Hear(p)
		if state, _ := q.heard.State(); state == devices.Found {
			select {
			case s.found <- struct{}{}:
			default:
			}
		}
	}
}

// endSearch frees the receiver as soon as the remote is known.
func (s *Station) endSearch() {
	if q := s.search; q != nil && s.flight != nil && s.flight.jobID == q.jobID {
		if state, _ := q.heard.State(); state == devices.Found {
			q.until = time.Now().Add(searchKept)
			s.finishFlight("live_finished")
		}
	}
}

// forgetSearch drops a found code that nobody confirmed.
func (s *Station) forgetSearch() {
	if s.search != nil && time.Now().After(s.search.until) {
		s.search = nil
	}
}

func (s *Station) discovery(ctx context.Context) (api.Discovery, error) {
	s.forgetSearch()
	out := api.Discovery{State: "idle", Needed: devices.Needed, WithinSeconds: int(devices.Window / time.Second)}
	q := s.search
	if q == nil {
		return out, nil
	}
	out.ID, out.JobID, out.FrequencyHz = q.id, q.jobID, q.frequencyHz
	out.State, out.Presses = q.heard.State()
	if c, ok := q.heard.Candidate(); ok {
		out.Candidate = &api.Candidate{
			Kind: c.Device.Kind, Model: c.Device.Model, CodeType: c.Device.CodeType, Button: c.Device.Button, Checked: c.Device.Checked,
			LevelDB: c.Device.LevelDB, ExpiresAt: journal.Stamp(s.wall().Add(time.Until(q.until)).UnixMilli()),
		}
		if out.Candidate.CodeType == "" { // A sensor's message that may as well be a remote's.
			out.Candidate.CodeType = "unknown"
		}
		for _, m := range s.mine {
			if m.Key == c.Secret.Key {
				out.Candidate.RegisteredAs = m.Name
			}
		}
		return out, nil
	}
	j, err := s.journal.Reader().Job(ctx, q.jobID)
	if err != nil {
		return out, err
	}
	switch j.State {
	case "queued":
		out.State = "waiting"
	case "running":
		if f := s.flight; f != nil && f.jobID == q.jobID {
			out.EndsAt = journal.Stamp(f.started.Add(f.limit).UnixMilli())
		}
	case "succeeded":
		q.heard.End()
		out.State, _ = q.heard.State()
	default:
		out.State = "failed"
	}
	return out, nil
}

// Discovery implements api.Control.
func (s *Station) Discovery(ctx context.Context, p authority.Principal) (out api.Discovery, err error) {
	err = s.do(ctx, p, func(disk context.Context, _ time.Time) error {
		out, err = s.discovery(disk)
		return err
	})
	return out, err
}

// StartDiscovery implements api.Control.
func (s *Station) StartDiscovery(ctx context.Context, p authority.Principal, frequencyHz int64) (out api.Discovery, declined string, err error) {
	recipe, ok := finder.DeviceRecipe(frequencyHz)
	if !ok {
		return out, "", authority.Invalid("frequency_hz is not one at which the station can read remotes")
	}
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if old, err := s.discovery(disk); err != nil {
			return err
		} else if old.State == "waiting" || old.State == "listening" || old.State == devices.Several && old.EndsAt != "" {
			return authority.WrongState("a search is under way; stop it first")
		}
		r := api.JobRequest{ProfileID: recipe.ID, StartWithin: searchWait, Overrides: &profile.Overrides{Live: true}}
		if err := s.admissible(disk, p, r); err != nil {
			return err
		}
		id := "dsc_" + strings.ToLower(rand.Text())
		q, err := request(p, id, "job", r)
		if err != nil {
			return err
		}
		declined = s.declines(p, r, now)
		jobID, err := s.journal.Commission(disk, now, journal.Commission{
			Request: q, Who: p.Attribution, ProfileID: r.ProfileID, Overrides: r.Overrides, StartWithin: r.StartWithin, Declined: declined,
		})
		if err != nil || declined != "" {
			return err
		}
		s.search = &search{id: id, jobID: jobID, frequencyHz: frequencyHz, until: time.Now().Add(searchWait + searchTime + searchKept)}
		s.reload(disk)
		out, err = s.discovery(disk)
		return err
	})
	return out, declined, err
}

// StopDiscovery implements api.Control.
func (s *Station) StopDiscovery(ctx context.Context, p authority.Principal) (out api.Discovery, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if q := s.search; q != nil {
			s.search = nil
			j, err := s.journal.Reader().Job(disk, q.jobID)
			if err != nil {
				return err
			}
			if j.State == "queued" || j.State == "running" {
				if err := s.journal.Withdraw(disk, now, q.jobID, "cancel_requested"); err != nil {
					return err
				}
				s.reload(disk)
			}
		}
		out, err = s.discovery(disk)
		return err
	})
	return out, err
}

// RegisterDevice implements api.Control. What is registered comes from the search alone, so
// nobody can register a remote that was not just pressed near the station.
func (s *Station) RegisterDevice(ctx context.Context, p authority.Principal, discoveryID, name string) (d journal.Device, err error) {
	err = s.do(ctx, p, func(disk context.Context, now time.Time) error {
		s.forgetSearch()
		if s.search == nil || s.search.id != discoveryID {
			return authority.WrongState("this search is over; start another one and press your remote again")
		}
		c, ok := s.search.heard.Candidate()
		if !ok {
			return authority.WrongState("no remote was found yet")
		}
		for _, m := range s.mine {
			if m.Key == c.Secret.Key {
				return authority.WrongState("this remote is already registered as " + m.Name)
			}
		}
		if d, err = s.journal.RegisterDevice(disk, now, p.Attribution, name, c); err != nil {
			return err
		}
		s.search = nil
		return s.loadDevices(disk)
	})
	return d, err
}

// RemoveDevice implements api.Control.
func (s *Station) RemoveDevice(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		return errors.Join(s.journal.RemoveDevice(disk, now, p.Attribution, id), s.loadDevices(disk))
	})
}

func (s *Station) loadDevices(ctx context.Context) (err error) {
	s.mine, err = s.journal.Reader().Recognized(ctx)
	return err
}
