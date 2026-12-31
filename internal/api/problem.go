package api

import (
	"errors"
	"net/http"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/journal"
	"github.com/lithix-src/aetherrf/internal/logs"
)

// problem is an RFC 9457 error with a stable code.
type problem struct {
	Type         string `json:"type"`
	Title        string `json:"title"`
	Status       int    `json:"status"`
	Code         string `json:"code"`
	Detail       string `json:"detail,omitempty"`
	Reason       string `json:"reason,omitempty"`
	OldestCursor string `json:"oldest_cursor,omitempty"`
	MissedEvents int64  `json:"missed_events,omitempty"`
}

func (p *problem) Error() string { return p.Code + ": " + p.Detail }

// refusalStatus maps the codes that a decision can carry to a status.
var refusalStatus = map[string]int{
	"invalid_parameter": http.StatusBadRequest,
	"forbidden":         http.StatusForbidden,
	"root_needed":       http.StatusForbidden,
	"too_many_attempts": http.StatusTooManyRequests,
	"invalid_state":     http.StatusConflict,
	"too_many_reports":  http.StatusTooManyRequests,
	"shutting_down":     http.StatusServiceUnavailable,
}

// known are errors that always mean the same thing to a client.
var known = []struct {
	err    error
	status int
	code   string
}{
	{journal.ErrUnauthenticated, http.StatusUnauthorized, "unauthenticated"},
	{journal.ErrNotFound, http.StatusNotFound, "not_found"},
	{journal.ErrNameTaken, http.StatusConflict, "invalid_state"},
	{journal.ErrKeyReused, http.StatusConflict, "idempotency_conflict"},
	{journal.ErrSpectrumExpired, http.StatusGone, "spectrum_expired"},
	{journal.ErrAudioExpired, http.StatusGone, "audio_expired"},
	{journal.ErrVideoExpired, http.StatusGone, "video_expired"},
	{journal.ErrAudioDeleted, http.StatusGone, "audio_deleted"},
	{journal.ErrVideoDeleted, http.StatusGone, "video_deleted"},
	{journal.ErrCodeUsed, http.StatusGone, "code_used"},
	{journal.ErrCodeExpired, http.StatusGone, "code_expired"},
	{journal.ErrBudget, http.StatusTooManyRequests, "budget_exhausted"},
}

// explain turns an error into what the client is told, or nil if it is the station's
// own failure.
func explain(err error) *problem {
	var p *problem
	if errors.As(err, &p) {
		return p
	}
	var r *authority.Refusal
	if errors.As(err, &r) && refusalStatus[r.Code] != 0 {
		return &problem{Status: refusalStatus[r.Code], Code: r.Code, Reason: r.Reason, Detail: r.Detail}
	}
	for _, k := range known {
		if errors.Is(err, k.err) {
			return &problem{Status: k.status, Code: k.code, Detail: k.err.Error()}
		}
	}
	return nil
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	p := explain(err)
	if p == nil {
		if r.Context().Err() == nil {
			s.log.Write(logs.RequestFailed, logs.Fields{Path: r.Pattern, Err: err})
		}
		p = &problem{Status: http.StatusInternalServerError, Code: "internal"}
	}
	if p.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if p.Code == "too_many_reports" {
		w.Header().Set("Retry-After", "5")
	}
	out := *p
	out.Type, out.Title = "about:blank", http.StatusText(p.Status)
	s.send(w, r, p.Status, "application/problem+json", out)
}
