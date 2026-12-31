package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// Radio is one of the station's radios and what it is doing.
type Radio struct {
	ID      string
	Kind    radios.Kind
	Name    string
	Serial  string // The only one that is accepted. Empty for main until one has worked.
	AddedMS int64  // Zero for main.
	// Protected says that the station has the key of one on another computer.
	Protected bool
	Classes   []profile.Class
	Receiver
}

// busy means that a request would have to wait.
func (r Radio) busy() bool { return r.ActiveJobID != "" && !r.GivesWay || r.StopRequested }

func (r Radio) can(p profile.Profile) bool {
	return slices.Contains(r.Classes, p.Class) && r.Kind.Receives(p.Span())
}

// Classes lists what at least one radio can do.
func (l Live) Classes() []profile.Class {
	var out []profile.Class
	for _, r := range l.Radios {
		for _, c := range r.Classes {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// Radio finds one that is registered now.
func (l Live) Radio(id string) (Radio, bool) {
	if i := slices.IndexFunc(l.Radios, func(r Radio) bool { return r.ID == id }); i >= 0 {
		return l.Radios[i], true
	}
	return Radio{}, false
}

// stays is the radio that a duty without a choice always uses.
func (l Live) stays(p profile.Profile) Radio {
	if i := slices.IndexFunc(l.Radios, func(r Radio) bool { return r.can(p) }); i >= 0 {
		return l.Radios[i]
	}
	return l.Radios[0]
}

// next is the radio that would do one observation if it were requested now.
func (l Live) next(p profile.Profile) Radio {
	if i := slices.IndexFunc(l.Radios, func(r Radio) bool { return r.can(p) && !r.busy() }); i >= 0 {
		return l.Radios[i]
	}
	return l.stays(p)
}

// radio reads the optional ID of a radio that must be registered.
func (p *params) radio(l Live) string {
	id := p.slug("receiver_id")
	if _, ok := l.Radio(id); id != "" && !ok {
		p.fail("there is no radio %s", id)
	}
	return id
}

// stateOf shows what a radio is doing, for both operations that say so.
func stateOf(rx Receiver) object {
	o := object{"state": rx.State}
	set(o, "reason", rx.Reason)
	set(o, "detail", rx.Detail)
	set(o, "found_serial", rx.Found)
	set(o, "active_job_id", rx.ActiveJobID)
	set(o, "stop_requested", rx.StopRequested)
	set(o, "gives_way", rx.GivesWay)
	if rx.SweepsTotal > 0 {
		o["progress"] = object{"sweeps_done": rx.SweepsDone, "sweeps_total": rx.SweepsTotal}
	}
	if rx.SinceMS != 0 {
		o["since"] = journal.Stamp(rx.SinceMS)
	}
	return o
}

// antennas returns what is connected to each radio.
func (s *Server) antennas(ctx context.Context) (map[string]journal.Antenna, error) {
	first, err := s.journal.Antenna(ctx)
	if err != nil {
		return nil, err
	}
	more, err := s.journal.Radios(ctx)
	out := map[string]journal.Antenna{radios.Main: first}
	for _, r := range more {
		out[r.ID] = r.Antenna
	}
	return out, err
}

// radioJSON shows a radio. Where one on another computer is, is only for those who may audit.
func radioJSON(r Radio, a journal.Antenna, p authority.Principal) object {
	o := stateOf(r.Receiver)
	o["id"], o["kind"], o["model"], o["name"] = r.ID, r.Kind, r.Kind.Model(), r.Name
	o["classes"], o["antenna"] = append([]profile.Class{}, r.Classes...), antennaJSON(a)
	o["from_hz"], o["to_hz"] = r.Kind.Range()
	if !r.Kind.Remote() {
		set(o, "serial", r.Serial)
	} else {
		o["protected"] = r.Protected
		if p.SeesAll() {
			o["address"] = r.Serial
		}
	}
	if r.AddedMS != 0 {
		o["registered_at"] = journal.Stamp(r.AddedMS)
	}
	return o
}

func (s *Server) receivers(r *http.Request, caller authority.Principal) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	antennas, err := s.antennas(r.Context())
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, one := range s.source.Live().Radios {
		o := radioJSON(one, antennas[one.ID], caller)
		if one.Receiving != nil {
			if o["receiving"], err = s.receivingJSON(r.Context(), caller, *one.Receiving); err != nil {
				return nil, err
			}
		}
		items = append(items, o)
	}
	return object{"receivers": items}, nil
}

func (s *Server) connectedReceivers(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	found, err := s.source.Connected()
	if err != nil {
		return nil, err
	}
	all, items := s.source.Live().Radios, []object{}
	for _, f := range found {
		o := object{"model": f.Model, "usable": f.Detail == ""}
		set(o, "kind", f.Kind)
		set(o, "serial", f.Serial)
		set(o, "usb_id", f.USBID)
		set(o, "detail", f.Detail)
		if i := slices.IndexFunc(all, func(r Radio) bool { return r.Kind == f.Kind && f.Serial != "" && r.Serial == f.Serial }); i >= 0 {
			o["receiver_id"] = all[i].ID
		}
		items = append(items, o)
	}
	return object{"connected": items}, nil
}

func (o operations) putRadio(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Kind    *radios.Kind `json:"kind"`
		Serial  *string      `json:"serial"`
		Address *string      `json:"address"`
		Key     *string      `json:"key"`
		Name    *string      `json:"name"`
		Antenna *antennaBody `json:"antenna"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	m := journal.Radio{ID: r.PathValue("receiver_id"), Kind: given(f, "kind", b.Kind), Name: f.label("name", b.Name)}
	f.check(profile.ValidSlug(m.ID), "receiver_id must be a lowercase slug")
	f.check(slices.Contains(radios.Kinds, m.Kind), "kind must be one of %v", radios.Kinds)
	if m.Kind.Remote() {
		if !p.May(authority.Administer) {
			return nil, authority.NotYet(p, "only an owner can say which address the station connects to")
		}
		where, ok := radios.Address(given(f, "address", b.Address))
		f.check(ok, "address must be a name or a private IP address with a port, such as pi.lan:1234")
		f.check(b.Serial == nil, "a radio on another computer has no serial, because nobody can check it")
		m.Serial = where
	} else {
		m.Serial = given(f, "serial", b.Serial)
		f.check(len(m.Serial) >= 1 && len(m.Serial) <= 64, "serial must be 1 to 64 characters")
		f.check(b.Address == nil, "only a radio of the kind %s has an address", radios.RTLTCP)
	}
	var key radios.Key
	if b.Key != nil {
		var ok bool
		key, ok = radios.ParseKey(*b.Key)
		f.check(ok, "key must be the whole text that share-radio shows, which begins with rfr_")
		f.check(m.Kind.Remote(), "only a radio of the kind %s has a key", radios.RTLTCP)
	}
	antenna := f.antenna(b.Antenna)
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.PutReceiver(r.Context(), p, m, key, antenna); err != nil {
		return nil, err
	}
	antennas, err := o.antennas(r.Context())
	if err != nil {
		return nil, err
	}
	now, ok := o.source.Live().Radio(m.ID)
	if !ok {
		return nil, journal.ErrNotFound // Somebody removed it in the meantime.
	}
	return radioJSON(now, antennas[m.ID], p), nil
}

func (o operations) deleteRadio(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.RemoveReceiver(r.Context(), p, r.PathValue("receiver_id")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

func (o operations) restartRadio(r *http.Request, p authority.Principal) (any, error) {
	left, err := o.control.RestartReceiver(r.Context(), p, r.PathValue("receiver_id"))
	if err != nil {
		return nil, err
	}
	out := object{"came_back": left == nil}
	if left != nil {
		out["reason"], out["detail"] = left.Reason, left.Detail
	}
	return out, nil
}
