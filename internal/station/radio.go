package station

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/api"
	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/receiver"
)

// radio is one of the station's receivers. It does one thing at a time, which can be to receive
// several broadcasts that lie close together.
type radio struct {
	id      string
	kind    radios.Kind
	serial  string // The only one that is accepted. Empty for main until one has worked.
	rx      receiver.Receiver
	flights []*flight // The one that began first is the first.
	on      *shared   // Nil unless others can join.
	// settledAt is when it can be used again after it hung.
	settledAt time.Time
}

func (r *radio) can(p profile.Profile) bool {
	return slices.Contains(r.rx.Classes(), p.Class) && r.kind.Receives(p.Span())
}

// free says whether it can start something now.
func (r *radio) free() bool { return len(r.flights) == 0 && !time.Now().Before(r.settledAt) }

// others are the serials of the other radios.
func (s *Station) others(r *radio) []string {
	var out []string
	for _, o := range s.radios {
		if o != r && o.serial != "" && !o.kind.Remote() {
			out = append(out, o.serial)
		}
	}
	return out
}

func (s *Station) radio(id string) *radio {
	if i := slices.IndexFunc(s.radios, func(r *radio) bool { return r.id == id }); i >= 0 {
		return s.radios[i]
	}
	return nil
}

// candidates are the radios that may do something, the preferred one first. If none can, main
// tries, and its fault says why it cannot.
func (s *Station) candidates(receiverID string, p profile.Profile) []*radio {
	if receiverID != "" {
		if r := s.radio(receiverID); r != nil {
			return []*radio{r}
		}
		return nil
	}
	var out []*radio
	for _, r := range s.radios {
		if r.can(p) {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return s.radios[:1]
	}
	return out
}

// flights lists what is going on.
func (s *Station) flights() []*flight {
	var out []*flight
	for _, r := range s.radios {
		out = append(out, r.flights...)
	}
	return out
}

func (s *Station) flightOf(jobID string) *flight {
	for _, f := range s.flights() {
		if f.jobID == jobID {
			return f
		}
	}
	return nil
}

// show changes what the API says about a radio.
func (s *Station) show(id string, f func(r *api.Receiver)) {
	s.update(func(l *liveState) {
		for i := range l.radios {
			if l.radios[i].ID == id {
				f(&l.radios[i].Receiver)
			}
		}
	})
}

// loadRadios prepares main and every registered radio. It touches none of them.
func (s *Station) loadRadios(ctx context.Context) error {
	serial, err := s.journal.Reader().ExpectedSerial(ctx)
	if err != nil {
		return fmt.Errorf("load expected receiver: %w", err)
	}
	more, err := s.journal.Reader().Radios(ctx)
	if err != nil {
		return fmt.Errorf("load radios: %w", err)
	}
	s.openRadioKeys()
	s.radios = []*radio{{id: radios.Main, kind: radios.HackRF, serial: serial, rx: s.opts.Receiver}}
	s.live.radios = []api.Radio{{
		ID: radios.Main, Kind: radios.HackRF, Name: "Main radio", Serial: serial, Classes: s.opts.Receiver.Classes(),
		Receiver: api.Receiver{State: "unknown", Expected: serial},
	}}
	for _, m := range more {
		m.Protected = m.Kind.Remote() && s.links.Of(m.Serial).Given()
		s.addRadio(m)
	}
	return nil
}

func (s *Station) addRadio(m journal.Radio) {
	r := &radio{id: m.ID, kind: m.Kind, serial: m.Serial, rx: s.opts.Host.Open(m.Kind, m.Serial)}
	s.radios = append(s.radios, r)
	s.update(func(l *liveState) {
		l.radios = append(slices.Clone(l.radios), api.Radio{
			ID: m.ID, Kind: m.Kind, Name: m.Name, Serial: m.Serial, AddedMS: m.Added, Protected: m.Protected, Classes: r.rx.Classes(),
			Receiver: api.Receiver{State: "unknown", Expected: m.Serial},
		})
	})
}

// Connected implements api.Source.
func (s *Station) Connected() ([]radios.Found, error) {
	found, err := s.opts.Host.Connected()
	return radios.Doubtful(found), err
}

// PutReceiver implements api.Control.
func (s *Station) PutReceiver(ctx context.Context, p authority.Principal, m journal.Radio, key radios.Key, antenna *finder.Antenna) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if m.ID == radios.Main {
			return authority.WrongState("main is the station's first radio; change it with PUT /v1/admin/receiver and PUT /v1/admin/antenna")
		}
		if err := s.registrable(m); err != nil {
			return err
		}
		if err := s.putRadio(disk, now, p, &m, key, antenna); err != nil {
			return err
		}
		if s.radio(m.ID) == nil {
			m.Added = now.UnixMilli()
			s.addRadio(m)
			return nil
		}
		s.update(func(l *liveState) {
			l.radios = slices.Clone(l.radios)
			for i := range l.radios {
				if l.radios[i].ID == m.ID {
					l.radios[i].Name, l.radios[i].Protected = m.Name, m.Protected
				}
			}
		})
		return nil
	})
}

// registrable says why a radio cannot be one more of the station's.
func (s *Station) registrable(m journal.Radio) error {
	if s.opts.Config.Mode == evidence.ModeSimulation {
		found, err := s.opts.Host.Connected()
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(found, func(f radios.Found) bool { return f.Kind == m.Kind && f.Serial == m.Serial }) {
			return authority.Invalid("a simulated station has only the made-up radios that are listed as connected")
		}
		return nil
	}
	if m.Kind.Remote() {
		return nil // The API checked its address, and nobody is asked who is there.
	}
	if !m.Kind.ValidSerial(m.Serial) {
		if m.Kind == radios.HackRF {
			return authority.Invalid("serial must be the 32 hexadecimal digits that hackrf_info prints")
		}
		return authority.Invalid("serial must be 1 to 32 letters, digits or signs without a space, as GET /v1/admin/receivers/connected shows it")
	}
	if m.Kind != radios.HackRF {
		found, err := s.Connected()
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(found, func(f radios.Found) bool { return f.Kind == m.Kind && f.Serial == m.Serial && f.Detail != "" }); i >= 0 {
			return authority.WrongState(found[i].Detail)
		}
	}
	switch main := s.radios[0]; main.serial {
	case "":
		return authority.WrongState("the station does not know its first radio yet; let it make one observation, or name it with PUT /v1/admin/receiver")
	case m.Serial:
		return authority.WrongState("this radio is already the station's first one, main")
	}
	return nil
}

// RemoveReceiver implements api.Control.
func (s *Station) RemoveReceiver(ctx context.Context, p authority.Principal, id string) error {
	return s.do(ctx, p, func(disk context.Context, now time.Time) error {
		if id == radios.Main {
			return authority.WrongState("main is the station's first radio and cannot be removed")
		}
		r := s.radio(id)
		if r == nil {
			return journal.ErrNotFound
		}
		if len(r.flights) > 0 {
			return authority.WrongState("this radio is working; let it finish, or stop it first")
		}
		if i := slices.IndexFunc(s.duties, func(d *duty) bool { return d.ReceiverID == id }); i >= 0 {
			return authority.WrongState("standing duty " + s.duties[i].ID + " uses this radio; remove the duty or give it another radio first")
		}
		if slices.ContainsFunc(s.queue, func(q journal.Queued) bool { return q.ReceiverID == id }) {
			return authority.WrongState("a waiting job names this radio")
		}
		if err := s.journal.RemoveRadio(disk, now, p.Attribution, id); err != nil {
			return err
		}
		if r.kind.Remote() {
			if err := s.links.Set(r.serial, radios.Key{}); err != nil {
				s.log.Write(logs.RadioKeysLost, logs.Fields{Err: err})
			}
		}
		s.radios = slices.DeleteFunc(s.radios, func(o *radio) bool { return o == r })
		s.update(func(l *liveState) {
			l.radios = slices.DeleteFunc(slices.Clone(l.radios), func(o api.Radio) bool { return o.ID == id })
		})
		return nil
	})
}
