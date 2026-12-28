// Package mcp lets agents use the station through the Model Context Protocol. The rules
// are in docs/specs/MCP.md, and the tools in api/mcp.
//
// A tool does its work by calling the station's own API with the caller's credential. This
// package has no other way to the station, so it cannot allow what the API refuses.
package mcp

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Path is where the endpoint is.
const Path = "/mcp"

const (
	maxBody = 64 << 10
	// The tools of a credential do not change while it is valid. They do with a new version.
	listFresh = 5 * time.Minute
)

const instructions = `AetherRF is a receive-only radio observation station with one shared receiver.
Start with aetherrf_get_status: it says whether the receiver is free and what you may do.
A task at hand? aetherrf_read_library has tried ways to do it, step by step, with what weak and empty results mean.
Read before you scan: recorded observations often answer the question, and reading never uses the radio.
No frequency at hand? aetherrf_find_signals knows kinds of signals, and which were received here lately.
A frequency at hand? aetherrf_explain_frequency says what is there and what can be done. aetherrf_read_processing says how values came about.
To scan: aetherrf_submit_scan with one idempotency_key per intention, then aetherrf_read_jobs with wait_seconds.
Nothing in a record is not proof that nothing was there. Check aetherrf_read_coverage for gaps.
Showing results to people? aetherrf_list_outputs says in which forms, and what is new since a revision that you know.
Never name a cause or a transmitter that the station did not report, and say when evidence is simulated.
Answers list next_actions. They are suggestions, and nothing happens unless you call them.`

// Station is what this package needs from the station.
type Station interface {
	// NetworkHandler is the API that asks everyone for a credential.
	NetworkHandler() http.Handler
	// WithLogin serves h only to callers with a valid credential.
	WithLogin(h func(w http.ResponseWriter, r *http.Request, p authority.Principal)) http.Handler
}

type server struct {
	tools   []*tool
	api     http.Handler
	version string
	log     *slog.Logger
	limits  *limiter
}

// Handler serves the MCP endpoint, and leaves every other path to next.
func Handler(next http.Handler, st Station, version string, log *slog.Logger) http.Handler {
	tools, err := catalog()
	if err != nil {
		panic("api/mcp: " + err.Error()) // The files are part of the binary.
	}
	s := &server{tools: tools, api: st.NetworkHandler(), version: version, log: log, limits: newLimiter()}
	endpoint := st.WithLogin(s.serve)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != Path {
			next.ServeHTTP(w, r)
			return
		}
		// Only browsers send it. This also stops DNS rebinding, as the protocol requires.
		if r.Header.Get("Origin") != "" {
			http.Error(w, "web pages cannot use this endpoint", http.StatusForbidden)
			return
		}
		endpoint.ServeHTTP(private{w}, r)
	})
}

func (s *server) serve(w http.ResponseWriter, r *http.Request, p authority.Principal) {
	sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return s.forCaller(p, r.Header.Get("Authorization"), addressOf(r)) },
		&sdk.StreamableHTTPOptions{
			Stateless: true, JSONResponse: true, MaxRequestBodyBytes: maxBody, PropagateRequestCancellation: true,
		},
	).ServeHTTP(w, r)
}

// addressOf is where the caller reached the station, which is where its person most likely can too.
func addressOf(r *http.Request) string {
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

// forCaller builds a server that has only the tools this caller may use.
func (s *server) forCaller(p authority.Principal, credential, address string) *sdk.Server {
	srv := sdk.NewServer(
		&sdk.Implementation{Name: "aetherrf", Title: "AetherRF observation station", Version: s.version},
		&sdk.ServerOptions{
			Instructions: instructions,
			Capabilities: &sdk.ServerCapabilities{Tools: &sdk.ToolCapabilities{}},
			SetCacheable: func(_ context.Context, _ sdk.Request, c *sdk.Cacheable) {
				c.TTLMs, c.CacheScope = int(listFresh.Milliseconds()), "private"
			},
		})
	hidden := map[string]*tool{}
	for _, t := range s.tools {
		if !p.May(t.needs) {
			hidden[t.def.Name] = t
			continue
		}
		srv.AddTool(t.def, func(ctx context.Context, r *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			c := &call{ctx: ctx, server: s, who: p, credential: credential, address: address, raw: r.Params.Arguments}
			out, err := c.do(t)
			return s.answer(c, t, out, err)
		})
	}
	srv.AddReceivingMiddleware(func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, r sdk.Request) (sdk.Result, error) {
			if params, ok := r.GetParams().(*sdk.CallToolParamsRaw); ok && hidden[params.Name] != nil {
				t := hidden[params.Name]
				return s.answer(&call{ctx: ctx, server: s, who: p}, t, nil, &refusal{
					Code: "forbidden", Detail: "this credential does not allow " + t.def.Name + ": it needs the scope " + t.scope,
				})
			}
			res, err := next(ctx, method, r)
			if list, ok := res.(*sdk.ListToolsResult); ok && err == nil {
				s.sort(list.Tools)
			}
			return res, err
		}
	})
	return srv
}

// sort puts tools in the contract's order, which starts with the one to start with.
func (s *server) sort(list []*sdk.Tool) {
	place := map[string]int{}
	for i, t := range s.tools {
		place[t.def.Name] = i
	}
	slices.SortFunc(list, func(a, b *sdk.Tool) int { return place[a.Name] - place[b.Name] })
}

// private keeps answers out of every cache, whatever the library says about them.
type private struct{ http.ResponseWriter }

func (w private) WriteHeader(status int) {
	w.Header().Set("Cache-Control", "no-store")
	w.ResponseWriter.WriteHeader(status)
}

func (w private) Write(b []byte) (int, error) {
	w.Header().Set("Cache-Control", "no-store")
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the connection.
func (w private) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// answer turns the outcome of a tool into a result that a model can act on.
func (s *server) answer(c *call, t *tool, out object, err error) (*sdk.CallToolResult, error) {
	if err == nil {
		out["next_actions"] = c.usable(c.next)
		raw, merr := json.Marshal(out)
		if merr != nil {
			return nil, merr
		}
		return &sdk.CallToolResult{
			Content: []sdk.Content{&sdk.TextContent{Text: string(raw)}}, StructuredContent: json.RawMessage(raw),
		}, nil
	}
	if c.ctx.Err() != nil {
		return nil, c.ctx.Err()
	}
	r := asRefusal(err)
	if r.Code == "internal" {
		s.log.Error("tool failed", "tool", t.def.Name, "err", err)
	}
	r.advise()
	raw, merr := json.Marshal(object{"error": r, "next_actions": c.usable(r.next(c))})
	if merr != nil {
		return nil, merr
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(raw)}}, IsError: true}, nil
}
