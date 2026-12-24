package api

import (
	"math"
	"net/http"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

func clientJSON(c journal.Client) object {
	o := object{"id": c.ID, "name": c.Name, "kind": c.Kind, "scopes": c.Scopes, "profiles": c.Profiles, "state": "active"}
	if c.Revoked {
		o["state"] = "revoked"
	}
	return o
}

func (s *Server) clients(r *http.Request) (any, error) {
	found, err := s.journal.Clients(r.Context())
	if err != nil {
		return nil, err
	}
	items := []object{}
	for _, c := range found {
		items = append(items, clientJSON(c))
	}
	return object{"clients": items}, nil
}

func (o operations) enroll(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Name     *string            `json:"name"`
		Kind     *authority.Kind    `json:"kind"`
		Scopes   *[]authority.Scope `json:"scopes"`
		Profiles *[]string          `json:"profiles"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	c := journal.Client{
		Name: f.slug("name", b.Name), Kind: given(f, "kind", b.Kind), Scopes: f.scopes(b.Scopes), Profiles: f.profiles(b.Profiles),
	}
	switch c.Kind {
	case authority.Broker, authority.Standalone:
	case authority.Owner:
		f.check(len(c.Scopes) == 0 && len(c.Profiles) == 0, "an owner has no scopes or profiles: nothing limits it")
	default:
		f.check(false, "kind must be broker, standalone or owner")
	}
	if f.err != nil {
		return nil, f.err
	}
	c, secret, err := o.control.Enroll(r.Context(), p, c)
	if err != nil {
		return nil, err
	}
	out := clientJSON(c)
	out["secret"] = secret
	return &reply{http.StatusCreated, out}, nil
}

func (o operations) revokeClient(r *http.Request, p authority.Principal) (any, error) {
	c, err := o.control.RevokeClient(r.Context(), p, r.PathValue("client_id"))
	if err != nil {
		return nil, err
	}
	return clientJSON(c), nil
}

func (o operations) putDuty(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		ProfileID *string  `json:"profile_id"`
		Cadence   *float64 `json:"cadence_seconds"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, id := &fields{}, r.PathValue("duty_id")
	f.check(profile.ValidSlug(id), "duty_id must be a lowercase slug")
	seconds := given(f, "cadence_seconds", b.Cadence)
	f.check(seconds >= 1 && seconds <= 31_536_000, "cadence_seconds must be 1 to 31536000")
	d := config.Duty{
		ID: id, ProfileID: f.slug("profile_id", b.ProfileID),
		Cadence: time.Duration(math.Round(seconds*1000)) * time.Millisecond,
	}
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.PutDuty(r.Context(), p, d); err != nil {
		return nil, err
	}
	stored, err := o.journal.Duties(r.Context())
	if err != nil {
		return nil, err
	}
	for _, d := range stored {
		if d.ID == id {
			return dutyJSON(d, o.source.Live().NowMS), nil
		}
	}
	return nil, journal.ErrNotFound
}

func (o operations) deleteDuty(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.RetireDuty(r.Context(), p, r.PathValue("duty_id")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

func (o operations) putRetention(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Spectra      *int64 `json:"spectra_seconds"`
		Observations *int64 `json:"observations_seconds"`
		Events       *int64 `json:"events_seconds"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	const century = 3_153_600_000
	keep := config.Retention{
		Spectra:      time.Duration(f.integer("spectra_seconds", b.Spectra, 1, century)) * time.Second,
		Observations: time.Duration(f.integer("observations_seconds", b.Observations, 1, century)) * time.Second,
		Events:       time.Duration(f.integer("events_seconds", b.Events, 1, century)) * time.Second,
	}
	f.check(keep.Spectra <= keep.Observations, "spectra_seconds must not be longer than observations_seconds")
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.SetRetention(r.Context(), p, keep); err != nil {
		return nil, err
	}
	return o.retention(r)
}

func (o operations) hold(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.Hold(r.Context(), p); err != nil {
		return nil, err
	}
	return o.station(r)
}

func (o operations) release(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.Release(r.Context(), p); err != nil {
		return nil, err
	}
	return o.station(r)
}
