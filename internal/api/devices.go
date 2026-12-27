package api

import (
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Discovery is the search for an owner's own remote, in the form of the contract's schema.
type Discovery struct {
	ID            string     `json:"id,omitempty"`
	State         string     `json:"state"`
	Presses       int        `json:"presses"`
	Needed        int        `json:"presses_needed"`
	WithinSeconds int        `json:"within_seconds"`
	FrequencyHz   int64      `json:"frequency_hz,omitempty"`
	JobID         string     `json:"job_id,omitempty"`
	EndsAt        string     `json:"ends_at,omitempty"`
	Candidate     *Candidate `json:"candidate,omitempty"`
}

// Candidate is the remote that was found. Its code is not in it.
type Candidate struct {
	Kind         string  `json:"kind"`
	Model        string  `json:"model"`
	CodeType     string  `json:"code_type"`
	Button       string  `json:"button,omitempty"`
	Checked      bool    `json:"checked"`
	LevelDB      float64 `json:"level_db"`
	RegisteredAs string  `json:"registered_as,omitempty"`
	ExpiresAt    string  `json:"expires_at"`
}

func (s *Server) devices(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	all, err := s.journal.Devices(r.Context())
	if err != nil {
		return nil, err
	}
	out := []any{}
	for _, d := range all {
		out = append(out, d)
	}
	return object{"devices": out}, nil
}

func (s *Server) deviceCode(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	d, code, err := s.journal.DeviceCode(r.Context(), r.PathValue("device_id"))
	if err != nil {
		return nil, err
	}
	if len(code) == 0 {
		return nil, authority.WrongState("its code changes with every press, so none was kept")
	}
	return object{"device_id": d.ID, "code_type": d.CodeType, "parts": code}, nil
}

func (o operations) registerDevice(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		DiscoveryID *string `json:"discovery_id"`
		Name        *string `json:"name"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	id, name := f.label("discovery_id", b.DiscoveryID), f.label("name", b.Name)
	f.check(len(name) <= 60, "name must be 1 to 60 bytes")
	if f.err != nil {
		return nil, f.err
	}
	d, err := o.control.RegisterDevice(r.Context(), p, id, name)
	if err != nil {
		return nil, err
	}
	return &reply{http.StatusCreated, d}, nil
}

func (o operations) removeDevice(r *http.Request, p authority.Principal) (any, error) {
	if err := o.control.RemoveDevice(r.Context(), p, r.PathValue("device_id")); err != nil {
		return nil, err
	}
	return &reply{status: http.StatusNoContent}, nil
}

func (o operations) discovery(r *http.Request, p authority.Principal) (any, error) {
	return o.control.Discovery(r.Context(), p)
}

func (o operations) stopDiscovery(r *http.Request, p authority.Principal) (any, error) {
	return o.control.StopDiscovery(r.Context(), p)
}

func (o operations) startDiscovery(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		FrequencyHz *int64 `json:"frequency_hz"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	hz := given(f, "frequency_hz", b.FrequencyHz)
	if f.err != nil {
		return nil, f.err
	}
	d, declined, err := o.control.StartDiscovery(r.Context(), p, hz)
	switch {
	case err != nil:
		return nil, err
	case declined != "":
		return nil, &problem{Status: http.StatusUnprocessableEntity, Code: "declined", Reason: declined, Detail: "the station will not listen now; see reason"}
	}
	return &reply{http.StatusAccepted, d}, nil
}
