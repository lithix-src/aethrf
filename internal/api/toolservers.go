package api

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/toolservers"
)

func toolServerJSON(s toolservers.Server) toolservers.Server {
	if s.Tools == nil {
		s.Tools = []toolservers.Tool{}
	}
	return s
}

func (s *Server) toolServers(r *http.Request) (any, error) {
	if q := query(r); q.err != nil {
		return nil, q.err
	}
	all := []toolservers.Server{}
	for _, one := range s.source.ToolServers() {
		all = append(all, toolServerJSON(one))
	}
	return object{"tool_servers": all}, nil
}

func (s *Server) toolServerNames(p authority.Principal) (out []string) {
	for _, one := range s.source.UsableTools(p) {
		if !slices.Contains(out, one.Server.Title) {
			out = append(out, one.Server.Title)
		}
	}
	return out
}

func (o operations) putToolServer(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Title       *string                 `json:"title"`
		Kind        *string                 `json:"kind"`
		URL         *string                 `json:"url"`
		Token       *string                 `json:"token"`
		TokenHeader string                  `json:"token_header"`
		AllowPublic bool                    `json:"allow_public"`
		Shares      *string                 `json:"shares"`
		Everyone    bool                    `json:"everyone"`
		Operations  []toolservers.Operation `json:"operations"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, one := &fields{}, toolservers.Server{Name: r.PathValue("tool_server"), TokenHeader: b.TokenHeader, AllowPublic: b.AllowPublic, Shares: toolservers.Words, Everyone: b.Everyone, Operations: b.Operations}
	f.check(profile.ValidSlug(one.Name) && len(one.Name) <= 32, "the name must be a lowercase slug of at most 32 characters")
	one.Title, one.Kind = one.Name, given(f, "kind", b.Kind)
	if b.Title != nil {
		one.Title = strings.TrimSpace(*b.Title)
	}
	if b.Shares != nil {
		one.Shares = *b.Shares
	}
	var err error
	one.URL, err = config.ToolAddress(given(f, "url", b.URL))
	f.check(err == nil, "%v", err)
	f.check(utf8.RuneCountInString(one.URL) <= 300, "url must have at most 300 characters")
	if one.Kind == toolservers.HTTP {
		one.URL = strings.TrimRight(one.URL, "/")
	}
	if err := one.Check(); err != nil {
		f.check(false, "%s", err)
	}
	var token *config.Secret
	if b.Token != nil {
		t := config.Secret(strings.TrimSpace(*b.Token))
		f.check(len(t) <= 4000 && !strings.ContainsAny(string(t), "\r\n"), "token must be one line of at most 4000 characters")
		token = &t
	}
	if f.err != nil {
		return nil, f.err
	}
	return shownToolServer(o.control.PutToolServer(r.Context(), p, one, token))
}

func shownToolServer(s toolservers.Server, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return toolServerJSON(s), nil
}

func (o operations) deleteToolServer(r *http.Request, p authority.Principal) (any, error) {
	return &reply{status: http.StatusNoContent}, o.control.RemoveToolServer(r.Context(), p, r.PathValue("tool_server"))
}

func (o operations) lookAtToolServer(r *http.Request, p authority.Principal) (any, error) {
	return shownToolServer(o.control.LookAtToolServer(r.Context(), p, r.PathValue("tool_server")))
}

func (o operations) putToolServerTools(r *http.Request, p authority.Principal) (any, error) {
	var b struct {
		Tools *[]struct {
			Name *string `json:"name"`
			Use  *string `json:"use"`
		} `json:"tools"`
	}
	if err := decode(r, &b); err != nil {
		return nil, err
	}
	f, uses := &fields{}, map[string]string{}
	for _, t := range given(f, "tools", b.Tools) {
		name, use := given(f, "name", t.Name), given(f, "use", t.Use)
		f.check(use == toolservers.Off || use == toolservers.Ask || use == toolservers.Itself, "use must be off, ask or itself")
		f.check(uses[name] == "", "the tool %q is there twice", name)
		uses[name] = use
	}
	if f.err != nil {
		return nil, f.err
	}
	return shownToolServer(o.control.ChooseTools(r.Context(), p, r.PathValue("tool_server"), uses))
}

func (o operations) approveCall(r *http.Request, p authority.Principal) (any, error) {
	n, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return nil, journal.ErrNotFound
	}
	return o.control.Discussions().Approve(r.Context(), p, r.PathValue("discussion_id"), n)
}
