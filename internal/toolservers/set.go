package toolservers

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/models"
)

// What became of a call.
const (
	Waiting = "waiting"
	Sending = "sending"
	Done    = "done"
	Failed  = "failed"
	Unknown = "unknown"
)

// Outcome is what became of a call that was sent, or that should have been.
type Outcome struct {
	State, Detail string
	// Reason is set if the way to the server failed, for the log.
	Reason string
	// Text is what the server answered. Strangers may have written it.
	Text string
	// Changed are the tools of the server now, if the one that was asked for is another one.
	Changed []Tool
}

func notSent(f *models.Failure, _ bool) Outcome {
	return Outcome{State: Failed, Reason: f.Reason, Detail: f.Detail + " Nothing was sent."}
}

func maybeSent(f *models.Failure, sent bool) Outcome {
	if !sent {
		return notSent(f, sent)
	}
	return Outcome{State: Unknown, Reason: f.Reason, Detail: f.Detail + " So it is not known whether it was carried out."}
}

// Offer is one tool that is turned on.
type Offer struct {
	Server Server
	Tool   Tool
}

// Set has the servers and their tokens. It connects only in Look and Call.
type Set struct {
	network models.Network
	keys    *keys

	mu  sync.Mutex
	all []Server // By name. An element is replaced and never changed.
}

// Open reads the tokens from dir, which only the station can read.
func Open(all []Server, dir string, n models.Network) (*Set, error) {
	k, err := openKeys(dir)
	return &Set{network: n, keys: k, all: all}, err
}

// All lists the servers.
func (s *Set) All() []Server {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.all)
	for i := range out {
		out[i].HasToken = s.keys.of(out[i]) != ""
	}
	return out
}

// Get returns one server.
func (s *Set) Get(name string) (Server, bool) {
	all := s.All()
	i := slices.IndexFunc(all, func(x Server) bool { return x.Name == name })
	if i < 0 {
		return Server{}, false
	}
	return all[i], true
}

// Put replaces all servers.
func (s *Set) Put(all []Server) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.all = all
}

// SetToken keeps a token for the address of a server, or forgets it.
func (s *Set) SetToken(one Server, token config.Secret) error { return s.keys.set(one, token) }

// Tokens are for making sure that none leaves by itself.
func (s *Set) Tokens() []string { return s.keys.all() }

// On lists the tools that are turned on.
func (s *Set) On() (out []Offer) {
	for _, one := range s.All() {
		for _, t := range one.Tools {
			if t.Use != Off {
				out = append(out, Offer{one, t})
			}
		}
	}
	return out
}

func (s *Set) reach(one Server) (*models.Reach, error) {
	return models.NewReach(models.Way{URL: one.URL, Key: s.keys.of(one), Header: one.TokenHeader, AllowPublic: one.AllowPublic}, s.network, CallTime+reserve)
}

// Look asks a server for its tools and uses none.
func (s *Set) Look(ctx context.Context, one Server) (now []Tool, leftOut int, problem *Problem) {
	ctx, cancel := context.WithTimeout(ctx, CallTime)
	defer cancel()
	way, err := s.reach(one)
	if err == nil && one.Kind == HTTP {
		if err = one.knock(ctx, way); err == nil {
			return one.Asked(), 0, nil
		}
	} else if err == nil {
		session, failed := one.connect(ctx, way)
		if err = failed; err == nil {
			defer func() { go func() { _ = session.Close() }() }()
			if now, leftOut, err = offered(ctx, session); err == nil {
				return now, leftOut, nil
			}
		}
	}
	f := (*models.Failure)(nil)
	if way != nil {
		f, _ = way.Failure(ctx, err, "it does not answer like an MCP server")
	} else if !errors.As(err, &f) {
		f = &models.Failure{Reason: "not_an_api", Detail: "The address cannot be used."}
	}
	return nil, 0, &Problem{f.Reason, f.Detail, advice[f.Reason]}
}

// Call uses a tool once. The caller has checked the arguments.
func (s *Set) Call(ctx context.Context, o Offer, arguments json.RawMessage) Outcome {
	ctx, cancel := context.WithTimeout(ctx, CallTime)
	defer cancel()
	way, err := s.reach(o.Server)
	if err != nil {
		return Outcome{State: Failed, Reason: "not_an_api", Detail: "The address cannot be used. Nothing was sent."}
	}
	if o.Server.Kind == HTTP {
		return o.Server.callWeb(ctx, way, o.Tool, arguments)
	}
	return o.Server.callMCP(ctx, way, o.Tool, arguments)
}

// Tidy is what is shown and sent: the same bytes for both.
func Tidy(arguments json.RawMessage) json.RawMessage { return tidy(arguments) }

// advice is about tool servers. That of package models is about models.
var advice = map[string]string{
	"refused":         "Start the program. If it runs, let it listen on the network and not only on its own computer (often a setting named host, 0.0.0.0), and check the port. From Docker, localhost is the container: use host.docker.internal.",
	"no_such_host":    "Check the name, or use the address in numbers.",
	"key_refused":     "Type its token again. If the program wants it in a header of its own, name that header.",
	"public_address":  "Allow the internet for this server if it is meant to be there. Then what the local agent sends leaves your network.",
	"not_encrypted":   "Use its https address.",
	"bad_certificate": "The station trusts only valid certificates. At home, http works too.",
	"no_answer":       "Try again. If it stays like this, look at what the program says.",
	"not_an_api":      "Check the whole address: MCP servers mostly have a path such as /mcp or /mcp/, and older ones /sse, which need the kind “MCP, older form”.",
	"server_error":    "Look at what the program says.",
}
