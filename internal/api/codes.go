package api

import (
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"

	"rsc.io/qr"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/devicecert"
)

// deviceLinks has the one-time code of a device, or what else name says, with each encrypted way into the station, as text and to scan. A
// certificate that the station made itself comes with its fingerprint, because nobody else vouches for it.
func (s *Server) deviceLinks(name, code string) ([]object, error) {
	out, n := []object{}, s.cfg.Network
	add := func(address, mark string) error {
		link := strings.TrimRight(address, "/") + "/#" + name + "=" + url.QueryEscape(code)
		o := object{}
		if mark != "" {
			link += "&cert=" + mark
			o["certificate_sha256"] = mark
		}
		drawn, err := qr.Encode(link, qr.L)
		if err != nil {
			return err
		}
		rows := make([]string, drawn.Size)
		for y := range rows {
			row := make([]byte, drawn.Size)
			for x := range row {
				row[x] = '0'
				if drawn.Black(x, y) {
					row[x] = '1'
				}
			}
			rows[y] = string(row)
		}
		o["url"], o["qr"] = link, rows
		out = append(out, o)
		return nil
	}
	for _, one := range n.Addresses {
		if err := add(one, ""); err != nil {
			return nil, err
		}
	}
	mark := devicecert.Fingerprint(s.cfg.DataDir)
	if mark == "" {
		return out, nil // The port is not open yet, and without the fingerprint a device could not know the station.
	}
	for _, one := range n.DirectAddresses() {
		if err := add(one, mark); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (o operations) useCode(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Hash *string `json:"secret_sha256"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f := &fields{}
	text := given(f, "secret_sha256", b.Hash)
	hash, err := hex.DecodeString(text)
	f.check(err == nil && len(hash) == 32 && strings.ToLower(text) == text, "secret_sha256 must be 64 lowercase hexadecimal digits")
	if f.err != nil {
		return nil, f.err
	}
	c, err := o.control.UseCode(r.Context(), p, hash)
	if err != nil {
		return nil, err
	}
	return clientJSON(c), nil
}

// endOwnLogin is for a device that leaves. Whoever stole a login could end it too, which harms nobody but them.
func (o operations) endOwnLogin(r *http.Request, p authority.Principal) (any, error) {
	c, err := o.control.RevokeClient(r.Context(), p, p.ClientID)
	if err != nil {
		return nil, err
	}
	return clientJSON(c), nil
}
