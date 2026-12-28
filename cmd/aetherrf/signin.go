package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

const signInText = `Open this link in a browser on this computer. It signs you in as the owner.

  %s

Treat the link like a password: whoever has it controls the station. The login is called
%s. End it in the page under Settings, or with: aetherrf revoke-client %s
`

// signIn creates an owner's login for the web page and prints a link that contains it.
func signIn(cfg config.Config, base string, out io.Writer) error {
	if cfg.Network.Listen == "" {
		return errors.New("the web page needs the network port, which is closed: see docs/UI.md")
	}
	if base == "" {
		_, port, err := net.SplitHostPort(cfg.Network.Listen)
		if err != nil {
			return err
		}
		scheme := "http"
		if cfg.Network.TLSCert != "" {
			scheme = "https"
		}
		base = scheme + "://" + net.JoinHostPort("127.0.0.1", port)
	}
	link, name, id, err := newLogin(cfg.Socket, "browser", base)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, signInText, link, name, id)
	return err
}

// newLogin creates an owner's login, which only the local socket can do.
func newLogin(socket, prefix, base string) (link, name, id string, err error) {
	name = prefix + "-" + time.Now().UTC().Format("20060102-150405")
	body, err := call(socket, request{http.MethodPost, "/v1/admin/clients", map[string]string{"name": name, "kind": "owner"}})
	if err != nil {
		return "", "", "", err
	}
	fields, _ := body.(map[string]any)
	secret, _ := fields["secret"].(string)
	id, _ = fields["id"].(string)
	if secret == "" {
		return "", "", "", errors.New("the station did not return a login")
	}
	return base + "/#sign-in=" + url.QueryEscape(secret), name, id, nil
}

func defaultPage() string { return os.Getenv("AETHERRF_PAGE_URL") }
