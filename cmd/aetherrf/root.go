package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"rsc.io/qr"

	"github.com/lithix-src/aetherrf/internal/config"
)

const rootText = `Open this link in the browser in which you are signed in as the owner. It unlocks root there for 15 minutes,
and the page then leads through the rest:

  %s

It works once, and for 15 minutes. It signs nobody in, and does nothing without a login.
`

const rootPhoneText = `
Scan this code with the camera of your phone, and open the link in the browser that is signed in as the owner.

%s
Or type the link:

  %s

It unlocks root there for 15 minutes, works once and for 15 minutes, and does nothing without a login.
`

// rootIsOn asks the station whether owners have to unlock their rights.
func rootIsOn(socket string) (bool, error) {
	body, err := call(socket, request{method: http.MethodGet, path: "/v1/root"})
	if err != nil {
		return false, err
	}
	fields, _ := body.(map[string]any)
	on, _ := fields["on"].(bool)
	return on, nil
}

// setupCode makes a code that unlocks root on one login. lasts is usual or day.
func setupCode(socket, lasts string) (string, error) {
	body, err := call(socket, request{http.MethodPost, "/v1/admin/root/setup-code", map[string]any{"lasts": lasts}})
	if err != nil {
		return "", err
	}
	fields, _ := body.(map[string]any)
	code, _ := fields["code"].(string)
	if code == "" {
		return "", errors.New("the station did not return a code")
	}
	return code, nil
}

// withRoot adds to a sign-in link what unlocks root too, if the station asks for it. Whoever can run this has the
// station's socket, and so root, already.
func withRoot(socket, link, lasts string) (string, error) {
	on, err := rootIsOn(socket)
	if err != nil || !on {
		return link, err
	}
	code, err := setupCode(socket, lasts)
	return link + "&root=" + url.QueryEscape(code), err
}

// rootSetup prints a link that unlocks root in a browser that is signed in already.
func rootSetup(cfg config.Config, given string, phone bool, out io.Writer) error {
	base, err := given, error(nil)
	if phone {
		base, _, err = phoneAddress(cfg.Network, given)
	} else if base == "" {
		base, err = localPage(cfg)
	}
	if err != nil {
		return err
	}
	code, err := setupCode(cfg.Socket, "usual")
	if err != nil {
		return err
	}
	link := base + "/#root=" + url.QueryEscape(code)
	if !phone {
		_, err = fmt.Fprintf(out, rootText, link)
		return err
	}
	drawn, err := qr.Encode(link, qr.L)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, rootPhoneText, draw(drawn), link)
	return err
}
