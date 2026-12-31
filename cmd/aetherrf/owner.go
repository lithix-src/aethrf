package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// request is one call to the running station.
type request struct {
	method, path string
	body         any
}

// ownerCalls are the commands that ask the running station for something. Each may add
// flags, and then turns the remaining arguments into a request.
var ownerCalls = map[string]func(*flag.FlagSet) func(args []string) (request, error){
	"status":        plain(http.MethodGet, "/v1/station"),
	"problems":      plain(http.MethodGet, "/v1/logs/problems"),
	"health":        plain(http.MethodGet, "/v1/health"),
	"clients":       plain(http.MethodGet, "/v1/admin/clients"),
	"hold":          plain(http.MethodPost, "/v1/admin/emergency-stop"),
	"release":       plain(http.MethodDelete, "/v1/admin/emergency-stop"),
	"enroll":        enroll,
	"revoke-client": revokeClient,
	"voice":         voice,
	"root":          plain(http.MethodGet, "/v1/admin/root"),
	"root-reset":    plain(http.MethodDelete, "/v1/admin/root"),
}

func plain(method, path string) func(*flag.FlagSet) func([]string) (request, error) {
	return func(*flag.FlagSet) func([]string) (request, error) {
		return func(args []string) (request, error) {
			if len(args) > 0 {
				return request{}, fmt.Errorf("unexpected argument %q", args[0])
			}
			return request{method: method, path: path}, nil
		}
	}
}

func enroll(flags *flag.FlagSet) func([]string) (request, error) {
	name := flags.String("name", "", "a lowercase name for the client")
	kind := flags.String("kind", "", "broker, standalone or owner")
	level := flags.String("level", "", "read, operate, manage or full")
	scopes := flags.String("scopes", "", "instead of a level, comma-separated: observe, submit, cancel, override_rf_params, live, arrange, locate, report, discuss, audit, manage")
	profiles := flags.String("profiles", "", "comma-separated profile IDs; with --level the default is all of them")
	return func(args []string) (request, error) {
		if len(args) > 0 {
			return request{}, fmt.Errorf("unexpected argument %q", args[0])
		}
		if *name == "" || *kind == "" {
			return request{}, errors.New("enroll needs --name and --kind")
		}
		body := map[string]any{"name": *name, "kind": *kind}
		if *level != "" {
			body["level"] = *level
		}
		if *scopes != "" || *level == "" {
			body["scopes"] = split(*scopes)
		}
		if *profiles != "" || *level == "" {
			body["profiles"] = split(*profiles)
		}
		return request{http.MethodPost, "/v1/admin/clients", body}, nil
	}
}

// voice asks how speech is, or turns it on or off.
func voice(*flag.FlagSet) func([]string) (request, error) {
	return func(args []string) (request, error) {
		switch {
		case len(args) == 0:
			return request{method: http.MethodGet, path: "/v1/voice"}, nil
		case len(args) == 1 && (args[0] == "on" || args[0] == "off"):
			return request{http.MethodPut, "/v1/admin/voice", map[string]any{"on": args[0] == "on"}}, nil
		}
		return request{}, errors.New("voice needs on or off, or nothing to see how it is")
	}
}

func split(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' })
}

func revokeClient(*flag.FlagSet) func([]string) (request, error) {
	return func(args []string) (request, error) {
		if len(args) != 1 {
			return request{}, errors.New("revoke-client needs one client ID; see: aetherrf clients")
		}
		return request{method: http.MethodPost, path: "/v1/admin/clients/" + url.PathEscape(args[0]) + "/revoke"}, nil
	}
}

// ask sends one request to the running station and prints the answer.
func ask(socket string, r request, out io.Writer) error {
	body, err := call(socket, r)
	if err != nil {
		return err
	}
	if body == nil {
		_, err = fmt.Fprintln(out, "Done.")
		return err
	}
	pretty, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(pretty))
	return err
}

// call sends one request to the running station and returns the decoded answer.
func call(socket string, r request) (any, error) {
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", socket)
		},
	}}
	var payload io.Reader = http.NoBody
	if r.body != nil {
		raw, err := json.Marshal(r.body)
		if err != nil {
			return nil, err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(context.Background(), r.method, "http://localhost"+r.path, payload)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	var body any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	if resp.StatusCode >= http.StatusMultipleChoices {
		pretty, _ := json.MarshalIndent(body, "", "  ")
		return nil, fmt.Errorf("station answered %s: %s", resp.Status, pretty)
	}
	return body, nil
}
