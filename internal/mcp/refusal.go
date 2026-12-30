package mcp

import (
	"errors"
	"fmt"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/logs"
)

// refusal is why a call did not do what was asked. Its first fields are those of the API's
// errors.
type refusal struct {
	Code         string `json:"code"`
	Reason       string `json:"reason,omitempty"`
	Detail       string `json:"detail,omitempty"`
	OldestCursor string `json:"oldest_cursor,omitempty"`
	MissedEvents int64  `json:"missed_events,omitempty"`
	Advice       string `json:"advice"`
	Retry        string `json:"retry"`
}

func (r *refusal) Error() string { return r.Code + ": " + r.Detail }

func badArgument(format string, a ...any) error {
	return &refusal{Code: "invalid_parameter", Detail: fmt.Sprintf(format, a...)}
}

func asRefusal(err error) *refusal {
	var r *refusal
	if errors.As(err, &r) {
		return r
	}
	return &refusal{Code: "internal"}
}

// note logs that a tool did not do what was asked. What was asked is not logged.
func (s *server) note(who authority.Principal, t *tool, r *refusal, err error) {
	f := logs.Fields{Tool: t.def.Name, ClientID: who.ClientID, Reason: r.Code}
	if r.Code != "internal" {
		s.log.Write(logs.ToolRefused, f)
		return
	}
	f.Err = err
	s.log.Write(logs.ToolFailed, f)
}

// What to do after a refusal.
const (
	no    = "no"
	fix   = "fix_arguments"
	same  = "same_arguments"
	later = "later"
)

var advice = map[string]struct{ retry, text string }{
	"invalid_parameter":      {fix, "Correct the arguments. The tool's description and schema say what it accepts."},
	"window_too_large":       {fix, "Ask for 7 days or less at a time."},
	"not_found":              {fix, "Check the ID. It may be wrong, removed by retention, or belong to someone whose work you may not see."},
	"forbidden":              {no, "Your access does not include this. Tell whoever gave you access what you need, and why."},
	"unauthenticated":        {no, "Your access has ended. Ask whoever gave it to you."},
	"budget_exhausted":       {no, "No scans are left. Ask whoever gave you access for a new grant, or use the observations there are."},
	"idempotency_conflict":   {no, "This key was used for a different request. Use a new key only if you really want another scan."},
	"invalid_state":          {no, "The present state does not allow this. Read it again before you decide."},
	"cursor_expired":         {fix, "Record that you missed these events. Then go on from oldest_cursor."},
	"cursor_unknown_journal": {fix, "The station has another journal than before. Record the gap, then go on from oldest_cursor."},
	"spectrum_expired":       {no, "Retention removed the spectrum. The rest of the record is kept."},
	"video_expired":          {no, "Retention removed the video. The rest of the record is kept."},
	"audio_expired":          {no, "Retention removed the sound. The rest of the record is kept."},
	"video_deleted":          {no, "An owner deleted the video. The rest of the record is kept."},
	"audio_deleted":          {no, "An owner deleted the sound. The rest of the record is kept."},
	"shutting_down":          {same, "The station is restarting and did nothing. Repeat the same call in a moment."},
	"station_unreachable":    {later, "That station cannot be asked now, so nobody knows what it received. Say so. The reason tells whether its owner has to do something."},
	"rate_limited":           {later, "Wait some seconds. Use wait_seconds instead of asking repeatedly."},
	"internal":               {same, "The station failed. Repeat the same call once, then tell the owner."},
}

var declined = map[string]struct{ retry, text string }{
	"receiver_busy":       {later, "Something else has the receiver. Allow more time with start_within_seconds, and use a new idempotency_key."},
	"queue_full":          {later, "Too many scans are waiting. Wait for some of them, then use a new idempotency_key."},
	"emergency_stop":      {no, "The owner stopped the receiver. Only the owner can release it. Do not keep asking."},
	"adapter_unavailable": {no, "This station cannot run profiles of this class. Choose another one."},
}

func (r *refusal) advise() {
	a, known := advice[r.Code]
	if r.Code == "declined" {
		a, known = declined[r.Reason]
	}
	if !known {
		a.retry, a.text = no, "See the detail."
	}
	r.Retry, r.Advice = a.retry, a.text
}

// next suggests a way on, if there is one.
func (r *refusal) next(c *call) []action {
	switch r.Code {
	case "cursor_expired", "cursor_unknown_journal":
		if r.OldestCursor != "" {
			c.suggest("aetherrf_read_events", object{"after": r.OldestCursor}, "Go on from the oldest event that is left.")
		}
	case "declined", "invalid_state":
		c.suggest("aetherrf_get_status", nil, "See who holds the receiver and what is waiting.")
	case "budget_exhausted":
		c.suggest("aetherrf_read_observations", nil, "Recorded observations may already answer the question.")
	case "internal":
		c.suggest("aetherrf_read_logs", nil, "See what the station noticed when it failed.")
	}
	return c.next
}
