// Package api serves the station's HTTP contract (api/openapi.yaml).
//
// It reads the journal and a snapshot of live state. It has no reference to a receiver
// and must not get one: tests/arch checks its imports.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// Live is a snapshot of what the station is doing.
type Live struct {
	NowMS         int64
	SessionID     string
	StartedMS     int64
	HeartbeatMS   int64
	Receiver      Receiver
	JournalDetail string // Empty while the journal is healthy.
	Classes       []profile.Class
}

// Receiver is the receiver's part of Live.
type Receiver struct {
	State       string
	Reason      string
	Detail      string
	SinceMS     int64
	Serial      string
	ActiveJobID string
}

// Source provides live state. Asking for it never touches hardware.
type Source interface{ Live() Live }

// Server handles requests.
type Server struct {
	cfg     config.Config
	version string
	journal *journal.Reader
	source  Source
	log     *slog.Logger
}

// New returns a handler for the whole contract.
func New(cfg config.Config, version string, r *journal.Reader, src Source, log *slog.Logger) http.Handler {
	s := &Server{cfg: cfg, version: version, journal: r, source: src, log: log}
	routes := map[string]map[string]handler{
		"/v1/health":                        {"GET": s.health},
		"/v1/station":                       {"GET": s.station},
		"/v1/capabilities":                  {"GET": s.capabilities},
		"/v1/profiles":                      {"GET": s.profiles},
		"/v1/duties":                        {"GET": s.duties},
		"/v1/coverage":                      {"GET": s.coverage},
		"/v1/observations":                  {"GET": s.observations},
		"/v1/observations/{observation_id}": {"GET": s.observation},
		"/v1/observations/{observation_id}/spectrum": {"GET": s.spectrum},
		"/v1/observations/{observation_id}/diff":     {"GET": later("WP3")},
		"/v1/events":                                 {"GET": s.events},
		"/v1/jobs":                                   {"GET": s.jobs, "POST": later("WP2")},
		"/v1/jobs/{job_id}":                          {"GET": s.job},
		"/v1/jobs/{job_id}/cancel":                   {"POST": later("WP2")},
		"/v1/grants":                                 {"POST": later("WP2")},
		"/v1/grants/{grant_id}":                      {"GET": later("WP2")},
		"/v1/grants/{grant_id}/revoke":               {"POST": later("WP2")},
		"/v1/admin/duties/{duty_id}":                 {"PUT": later("WP2"), "DELETE": later("WP2")},
		"/v1/admin/profiles/{profile_id}":            {"PUT": later("WP4")},
		"/v1/admin/retention":                        {"GET": s.retention, "PUT": later("WP2")},
		"/v1/admin/clients":                          {"GET": later("WP2"), "POST": later("WP2")},
		"/v1/admin/clients/{client_id}/revoke":       {"POST": later("WP2")},
		"/v1/admin/hardware-defaults":                {"PUT": later("WP3")},
		"/v1/admin/emergency-stop":                   {"POST": later("WP2"), "DELETE": later("WP2")},
	}
	mux := http.NewServeMux()
	for path, methods := range routes {
		mux.Handle(path, s.dispatch(methods))
	}
	mux.Handle("/", s.dispatch(nil))
	return mux
}

// handler returns the value to send, or an error. A *problem says exactly what to
// answer; anything else is a 500.
type handler func(r *http.Request) (any, error)

func later(pkg string) handler {
	return func(*http.Request) (any, error) {
		return nil, &problem{Status: http.StatusNotImplemented, Code: "not_implemented", Detail: "arrives with work package " + pkg}
	}
}

func (s *Server) dispatch(methods map[string]handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		if method == http.MethodHead {
			method = http.MethodGet
		}
		h, ok := methods[method]
		if !ok {
			if methods == nil {
				s.fail(w, r, &problem{Status: http.StatusNotFound, Code: "not_found", Detail: "no such path"})
				return
			}
			var allow []string
			for m := range methods {
				allow = append(allow, m)
			}
			w.Header().Set("Allow", strings.Join(allow, ", "))
			s.fail(w, r, &problem{Status: http.StatusMethodNotAllowed, Code: "method_not_allowed"})
			return
		}
		out, err := h(r)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		s.send(w, r, http.StatusOK, "application/json", out)
	}
}

func (s *Server) send(w http.ResponseWriter, r *http.Request, status int, contentType string, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		s.log.Error("encode response", "path", r.URL.Path, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		s.log.Debug("client went away", "path", r.URL.Path, "err", err)
	}
}

// problem is an RFC 9457 error with a stable code.
type problem struct {
	Type         string `json:"type"`
	Title        string `json:"title"`
	Status       int    `json:"status"`
	Code         string `json:"code"`
	Detail       string `json:"detail,omitempty"`
	OldestCursor string `json:"oldest_cursor,omitempty"`
	MissedEvents int64  `json:"missed_events,omitempty"`
}

func (p *problem) Error() string { return p.Code + ": " + p.Detail }

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var p *problem
	switch {
	case errors.As(err, &p):
	case errors.Is(err, journal.ErrNotFound):
		p = &problem{Status: http.StatusNotFound, Code: "not_found"}
	case errors.Is(err, journal.ErrSpectrumExpired):
		p = &problem{Status: http.StatusGone, Code: "spectrum_expired", Detail: err.Error()}
	default:
		if r.Context().Err() == nil {
			s.log.Error("request failed", "path", r.URL.Path, "err", err)
		}
		p = &problem{Status: http.StatusInternalServerError, Code: "internal"}
	}
	out := *p
	out.Type, out.Title = "about:blank", http.StatusText(p.Status)
	s.send(w, r, p.Status, "application/problem+json", out)
}
