package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"rsc.io/qr"

	"github.com/lithix-src/aetherrf/internal/config"
)

const phoneText = `
Scan this code with the camera of your phone, and open the link. It signs the phone in as the owner.

%s
Or type the link:

  %s

Whoever sees the code or the link controls the station, so clear this window afterwards. The login is
called %s. End it in the page under Settings, or with: aetherrf revoke-client %s
`

const warningText = `
The first time, the browser warns that it does not know the certificate, because your station made it
itself. Before you go on, open the details of the certificate and compare its SHA-256 fingerprint.
Go on only if it is this one:

  %s
`

// signInPhone prints a link for another device, as text and as a code to scan.
func signInPhone(cfg config.Config, given string, out io.Writer) error {
	base, isDirect, err := phoneAddress(cfg.Network, given)
	if err != nil {
		return err
	}
	mark := ""
	if isDirect {
		if mark, err = fingerprint(cfg.Socket); err != nil {
			return err
		}
	}
	link, name, id, err := newLogin(cfg.Socket, "phone", base)
	if err != nil {
		return err
	}
	code, err := qr.Encode(link, qr.L)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, phoneText, draw(code), link, name, id); err != nil {
		return err
	}
	if isDirect {
		_, err = fmt.Fprintf(out, warningText, mark)
	}
	return err
}

// phoneAddress picks the address for the link: the given one, or the first that is set up.
// The login must not cross a network in the clear, so it is always an encrypted one.
func phoneAddress(n config.Network, given string) (base string, isDirect bool, err error) {
	direct := n.DirectAddresses()
	all := slices.Concat(n.Addresses, direct)
	switch {
	case given != "":
		u, err := url.Parse(given)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return "", false, fmt.Errorf("%q must start with https://", given)
		}
		base = "https://" + u.Host
	case len(all) > 0:
		base = strings.TrimRight(all[0], "/")
	default:
		return "", false, errors.New("no way in for another device is set up: see docs/PHONE.md")
	}
	return base, slices.Contains(direct, base), nil
}

func fingerprint(socket string) (string, error) {
	body, err := call(socket, request{method: http.MethodGet, path: "/v1/admin/configuration"})
	if err != nil {
		return "", err
	}
	fields, _ := body.(map[string]any)
	network, _ := fields["network"].(map[string]any)
	direct, _ := network["direct"].(map[string]any)
	mark, _ := direct["certificate_sha256"].(string)
	if mark == "" {
		return "", errors.New("the direct port has no certificate yet: see the station's log")
	}
	var parts []string
	for pair := range slices.Chunk([]byte(strings.ToUpper(mark)), 2) {
		parts = append(parts, string(pair))
	}
	return strings.Join(parts[:16], " ") + "\n  " + strings.Join(parts[16:], " "), nil
}

// draw shows a code in a terminal, two rows in each line. It sets both colors itself, so
// that it can be scanned from a dark and from a light window.
func draw(code *qr.Code) string {
	const quiet = 4 // The free border that a camera needs.
	var out strings.Builder
	for y := -quiet; y < code.Size+quiet; y += 2 {
		out.WriteString("  \x1b[30;107m")
		for x := -quiet; x < code.Size+quiet; x++ {
			out.WriteString(map[[2]bool]string{
				{true, true}: "█", {true, false}: "▀", {false, true}: "▄", {false, false}: " ",
			}[[2]bool{code.Black(x, y), code.Black(x, y+1)}])
		}
		out.WriteString("\x1b[0m\n")
	}
	return out.String()
}
