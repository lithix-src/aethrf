package station

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
	"github.com/lithix-src/aetherrf/internal/radios"
	"github.com/lithix-src/aetherrf/internal/toolservers"
)

func (s *Station) openTools(ctx context.Context) (err error) {
	var all []toolservers.Server
	if err := s.journal.Reader().ToolServers(ctx, &all); err != nil {
		return err
	}
	at := filepath.Dir(journal.Path(s.opts.Config.DataDir, s.opts.Config.Mode))
	if s.tools, err = toolservers.Open(all, at, s.opts.Outside); err != nil {
		// The station works without the tokens, and each server then says that one is missing.
		s.log.Write(logs.ToolServerFailed, logs.Fields{Reason: "tokens_unreadable", Err: err})
	}
	return nil
}

// ToolServers implements api.Source.
func (s *Station) ToolServers() []toolservers.Server { return s.tools.All() }

// UsableTools implements api.Source.
func (s *Station) UsableTools(p authority.Principal) (out []toolservers.Offer) {
	for _, one := range s.tools.On() {
		if one.Server.Everyone || p.Kind == authority.Owner {
			out = append(out, one)
		}
	}
	return out
}

// edit changes the list in the station's loop. f returns the new list and what the event says.
func (s *Station) edit(ctx context.Context, p authority.Principal, name string, f func(all []toolservers.Server, i int) ([]toolservers.Server, string, error)) (toolservers.Server, error) {
	err := s.do(ctx, p, func(disk context.Context, now time.Time) error {
		all := s.tools.All()
		next, what, err := f(all, slices.IndexFunc(all, func(x toolservers.Server) bool { return x.Name == name }))
		if err != nil {
			return err
		}
		if err := s.journal.SetToolServers(disk, now, p.Attribution, next, name, what); err != nil {
			return err
		}
		s.tools.Put(next)
		return nil
	})
	one, _ := s.tools.Get(name)
	return one, err
}

// PutToolServer implements api.Control.
func (s *Station) PutToolServer(ctx context.Context, p authority.Principal, one toolservers.Server, token *config.Secret) (toolservers.Server, error) {
	return s.edit(ctx, p, one.Name, func(all []toolservers.Server, i int) ([]toolservers.Server, string, error) {
		if i < 0 {
			if len(all) >= toolservers.MostServers {
				return nil, "", authority.WrongState("there are 10 tool servers already. Forget one first")
			}
			i, all = len(all), append(all, toolservers.Server{Name: one.Name})
		}
		if old := all[i]; old.URL == one.URL && old.Kind == one.Kind {
			one.Tools, one.LookedAt, one.Problem, one.LeftOut = old.Tools, old.LookedAt, old.Problem, old.LeftOut
		} else if token == nil {
			none := config.Secret("")
			token = &none
		}
		if one.Kind == toolservers.HTTP {
			one = one.Adopt(one.Asked())
		}
		if token != nil {
			if err := s.tools.SetToken(one, *token); err != nil {
				return nil, "", err
			}
		}
		all[i] = one
		slices.SortFunc(all, func(a, b toolservers.Server) int { return strings.Compare(a.Name, b.Name) })
		return all, "registered", nil
	})
}

// RemoveToolServer implements api.Control.
func (s *Station) RemoveToolServer(ctx context.Context, p authority.Principal, name string) error {
	_, err := s.edit(ctx, p, name, func(all []toolservers.Server, i int) ([]toolservers.Server, string, error) {
		if i < 0 {
			return nil, "", journal.ErrNotFound
		}
		if err := s.tools.SetToken(all[i], ""); err != nil {
			return nil, "", err
		}
		return slices.Delete(all, i, i+1), "removed", nil
	})
	return err
}

// LookAtToolServer implements api.Control. It connects outside of the station's loop.
func (s *Station) LookAtToolServer(ctx context.Context, p authority.Principal, name string) (toolservers.Server, error) {
	one, ok := s.tools.Get(name)
	if !ok {
		return one, journal.ErrNotFound
	}
	now, leftOut, problem := s.tools.Look(ctx, one)
	if problem != nil {
		s.log.Write(logs.ToolServerFailed, logs.Fields{Connection: name, Reason: problem.Reason})
	}
	return s.edit(ctx, p, name, func(all []toolservers.Server, i int) ([]toolservers.Server, string, error) {
		if i < 0 || all[i].URL != one.URL || all[i].Kind != one.Kind {
			return nil, "", authority.WrongState("the server was changed meanwhile. Look again")
		}
		all[i].LookedAt, all[i].Problem = journal.Stamp(s.wall().UnixMilli()), problem
		if problem == nil {
			all[i].LeftOut = leftOut
			all[i] = all[i].Adopt(now)
		}
		return all, "", nil
	})
}

// ChooseTools implements api.Control. uses are by the name of the tool.
func (s *Station) ChooseTools(ctx context.Context, p authority.Principal, name string, uses map[string]string) (toolservers.Server, error) {
	return s.edit(ctx, p, name, func(all []toolservers.Server, i int) ([]toolservers.Server, string, error) {
		if i < 0 {
			return nil, "", journal.ErrNotFound
		}
		tools := slices.Clone(all[i].Tools)
		found := 0
		for k := range tools {
			use, given := uses[tools[k].Name]
			if !given {
				use = toolservers.Off
			} else {
				found++
			}
			tools[k].Use, tools[k].Changed = use, false
		}
		if found < len(uses) {
			return nil, "", authority.Invalid("tools names one that this server does not have. Look at the server first")
		}
		all[i].Tools = tools
		on := 0
		for _, one := range all {
			for _, t := range one.Tools {
				if t.Use != toolservers.Off {
					on++
				}
			}
		}
		if on > toolservers.MostOn {
			return nil, "", authority.WrongState("more than 16 tools would be on. A model gets confused by so many. Turn others off first")
		}
		return all, "tools", nil
	})
}

// secrets are names and numbers that say whose station this is.
func (s *Station) secrets() []string {
	out := []string{s.opts.Config.StationID}
	for _, r := range s.Live().Radios {
		out = append(out, r.Serial, r.Receiver.Serial, r.Expected, r.Found)
		if r.Kind.Remote() {
			out = append(out, radios.Host(r.Serial))
		}
	}
	return out
}

// MayCall says why a call must not leave the station, or nothing.
func (t talks) MayCall(o toolservers.Offer, arguments json.RawMessage) string {
	return o.Server.May(arguments, append(t.secrets(), t.tools.Tokens()...))
}

// CallTool uses a tool once. If it is not what the owner saw any more, it is off from now on.
func (t talks) CallTool(ctx context.Context, o toolservers.Offer, arguments json.RawMessage) toolservers.Outcome {
	out := t.tools.Call(ctx, o, arguments)
	if out.Reason != "" {
		t.log.Write(logs.ToolServerFailed, logs.Fields{Connection: o.Server.Name, Reason: out.Reason})
	}
	if out.Changed != nil {
		_, _ = t.edit(context.WithoutCancel(ctx), authority.SocketOwner(), o.Server.Name, func(all []toolservers.Server, i int) ([]toolservers.Server, string, error) {
			if i < 0 || all[i].URL != o.Server.URL {
				return nil, "", journal.ErrNotFound
			}
			all[i] = all[i].Adopt(out.Changed)
			return all, "", nil
		})
	}
	return out
}
