package api

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/lithix-src/aetherrf/internal/authority"
)

var hackrfSerial = regexp.MustCompile(`^[0-9a-f]{32}$`)

func (o operations) putReceiver(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Serial *string `json:"expected_serial"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	serial := given(f, "expected_serial", b.Serial)
	f.check(hackrfSerial.MatchString(serial), "expected_serial must be the 32 hexadecimal digits that hackrf_info prints")
	if f.err != nil {
		return nil, f.err
	}
	if err := o.control.ExpectReceiver(r.Context(), p, serial); err != nil {
		return nil, err
	}
	return object{"expected_serial": serial}, nil
}

func (s *Server) hardwareDefaults(r *http.Request) (any, error) {
	if p := query(r); p.err != nil {
		return nil, p.err
	}
	return s.journal.HardwareDefaults(r.Context())
}

func (o operations) putHardwareDefaults(r *http.Request, p authority.Principal) (any, error) {
	var b gainsBody
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	g := f.gains(&b)
	if f.err != nil {
		return nil, f.err
	}
	if err := errors.Join(g.Validate()...); err != nil {
		return nil, invalid("%v", err)
	}
	if g.AmpEnabled || g.BiasTeeEnabled {
		return nil, invalid("the amplifier and the bias-tee are off by default; turn them on for one profile or one scan")
	}
	if err := o.control.SetHardwareDefaults(r.Context(), p, *g); err != nil {
		return nil, err
	}
	return *g, nil
}
