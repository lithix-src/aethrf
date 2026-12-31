package main

import (
	"cmp"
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
	here, err := localPage(cfg)
	if err != nil {
		return err
	}
	link, name, id, err := newLogin(cfg.Socket, "browser", cmp.Or(base, here), false)
	if err != nil {
		return err
	}
	if link, err = withRoot(cfg.Socket, link, "day"); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, signInText, link, name, id)
	return err
}

// localPage is the address of the page on this computer.
func localPage(cfg config.Config) (string, error) {
	if cfg.Network.Listen == "" {
		return "", errors.New("the web page needs the network port, which is closed: see docs/UI.md")
	}
	_, port, err := net.SplitHostPort(cfg.Network.Listen)
	if err != nil {
		return "", err
	}
	scheme := "http"
	if cfg.Network.TLSCert != "" {
		scheme = "https"
	}
	return scheme + "://" + net.JoinHostPort("127.0.0.1", port), nil
}

// newLogin creates an owner's login, which only the local socket can do. If it is for one time, whoever opens the
// link first gets a secret of their own, and the link is worth nothing afterwards.
func newLogin(socket, prefix, base string, oneTime bool) (link, name, id string, err error) {
	return enrolled(socket, prefix, base, map[string]any{"kind": "owner", "one_time": oneTime})
}

// enrolled makes a login that may do what the fields say, and a link with it.
func enrolled(socket, prefix, base string, login map[string]any) (link, name, id string, err error) {
	name = prefix + "-" + time.Now().UTC().Format("20060102-150405")
	login["name"] = name
	body, err := call(socket, request{http.MethodPost, "/v1/admin/clients", login})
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
