package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/coverage"
)

// Coverage explains every moment of [from, to). If dutyID is set, only that duty's
// evidence counts as observed. If receiverID is set, it is the timeline of that radio. Now
// bounds whatever is still going on.
func (r *Reader) Coverage(ctx context.Context, from, to, now int64, dutyID, receiverID string) ([]coverage.Span, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	first, err := mark(ctx, tx, "first_started_at", math.MaxInt64)
	if err != nil {
		return nil, err
	}
	pruned, err := mark(ctx, tx, "records_pruned_before", math.MinInt64)
	if err != nil {
		return nil, err
	}

	var spans []coverage.Span
	collect := func(query string, args ...any) error {
		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var s coverage.Span
			if err := rows.Scan(&s.State, &s.Reason, &s.Detail, &s.ObservationID, &s.ReceiverID, &s.From, &s.To); err != nil {
				return err
			}
			// Some rows outlive the cut, but the picture before it is no longer complete.
			s.From = max(s.From, pruned)
			spans = append(spans, s)
		}
		return rows.Err()
	}
	err = collect(`SELECT state, COALESCE(reason, ''), COALESCE(detail, ''), COALESCE(observation_id, ''), COALESCE(receiver_id, ''), started_at, COALESCE(ended_at, ?1)
		FROM coverage_intervals
		WHERE started_at < ?3 AND (ended_at > ?2 OR ended_at IS NULL)
		  AND (?4 = '' OR observation_id IS NULL OR duty_id = ?4)
		  AND (?5 = '' OR receiver_id IS NULL OR receiver_id = ?5)
		ORDER BY started_at, id`, now, from, to, dutyID, receiverID)
	if err != nil {
		return nil, err
	}
	facts := len(spans)
	err = collect(`SELECT 'idle', '', '', '', '', started_at, COALESCE(ended_at, ?1) FROM station_sessions
		WHERE started_at < ?3 AND (ended_at > ?2 OR ended_at IS NULL) ORDER BY started_at, id`, now, from, to)
	if err != nil {
		return nil, err
	}
	if receiverID != "" {
		mine, err := periods(ctx, tx, receiverID)
		if err != nil {
			return nil, err
		}
		spans = append(spans[:facts:facts], during(spans[facts:], mine)...)
		spans = append(spans, coverage.Span{State: coverage.NoRecord, Reason: "receiver_not_registered", From: max(first, pruned), To: now})
	}
	known := max(first, pruned)
	spans = append(spans,
		coverage.Span{State: coverage.NoRecord, Reason: "future", From: now, To: math.MaxInt64},
		coverage.Span{State: coverage.NoRecord, Reason: "before_first_start", From: math.MinInt64, To: first},
	)
	if pruned > first {
		spans = append(spans, coverage.Span{State: coverage.NoRecord, Reason: "retention_expired", From: first, To: known})
	}
	return coverage.Tile(from, to, spans), nil
}

// during cuts spans down to the time in which a radio was part of the station.
func during(spans []coverage.Span, mine []period) []coverage.Span {
	var out []coverage.Span
	for _, s := range spans {
		for _, p := range mine {
			part := s
			part.From, part.To = max(s.From, p.from), min(s.To, p.to)
			if part.From < part.To {
				out = append(out, part)
			}
		}
	}
	return out
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func mark(ctx context.Context, q rowQuerier, key string, absent int64) (int64, error) {
	var v int64
	err := q.QueryRowContext(ctx, `SELECT CAST(value AS INTEGER) FROM station_meta WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return absent, nil
	}
	return v, err
}

// Event is one durable event.
type Event struct {
	Cursor        string
	Type          string
	OccurredAt    int64
	JobID         string
	ObservationID string
	DutyID        string
	Data          json.RawMessage
	Who           authority.Attribution
}

// ErrBadCursor means a cursor is not one that any station issued.
var ErrBadCursor = errors.New("malformed cursor")

// CursorGapError means events after the cursor cannot all be replayed.
type CursorGapError struct {
	// Foreign is true if the cursor belongs to another journal. Otherwise retention
	// removed Missed events after it.
	Foreign bool
	Missed  int64
	// Oldest is the cursor to resume from.
	Oldest string
}

func (e *CursorGapError) Error() string {
	if e.Foreign {
		return "cursor belongs to a different journal"
	}
	return fmt.Sprintf("%d events after this cursor were removed by retention", e.Missed)
}

func (r *Reader) cursor(seq int64) string { return "evt_" + r.id + "_" + itoa(seq) }

func parseCursor(s string) (journal string, seq int64, err error) {
	parts := strings.Split(s, "_")
	if len(parts) != 3 || parts[0] != "evt" || parts[1] == "" {
		return "", 0, ErrBadCursor
	}
	seq, err = strconv.ParseInt(parts[2], 10, 64)
	if err != nil || seq < 0 {
		return "", 0, ErrBadCursor
	}
	return parts[1], seq, nil
}

// Events returns the events a caller may see after a cursor, oldest first, the cursor to continue from,
// and whether there are more. An empty cursor means from the oldest retained event.
func (r *Reader) Events(ctx context.Context, caller authority.Principal, after string, limit int) ([]Event, string, bool, error) {
	// One transaction, so that retention cannot run between the check and the read.
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, "", false, err
	}
	defer func() { _ = tx.Rollback() }()
	pruned, err := mark(ctx, tx, "events_pruned_through", 0)
	if err != nil {
		return nil, "", false, err
	}
	seq := pruned
	if after != "" {
		var from string
		if from, seq, err = parseCursor(after); err != nil {
			return nil, "", false, err
		}
		var newest int64
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT seq FROM sqlite_sequence WHERE name = 'events'), 0)`).Scan(&newest); err != nil {
			return nil, "", false, err
		}
		switch {
		case from != r.id || seq > newest: // Ahead of us: the journal was restored from a backup.
			return nil, "", false, &CursorGapError{Foreign: true, Oldest: r.cursor(pruned)}
		case seq < pruned:
			return nil, "", false, &CursorGapError{Missed: pruned - seq, Oldest: r.cursor(pruned)}
		}
	}
	// Evidence and station events are for every observer. What other callers do is not.
	seen, args := seenBy(caller)
	// That someone shared where we are is only for who may know the place.
	places := caller.Has(authority.Locate) || caller.SeesAll()
	events, more, err := list(ctx, tx, `SELECT seq, type, occurred_at, COALESCE(job_id, ''), COALESCE(observation_id, ''), COALESCE(duty_id, ''), data, `+whoColumns+`
		FROM events WHERE seq > ? AND (substr(type, 1, instr(type, '.')) NOT IN ('job.', 'grant.', 'client.', 'root.') OR `+seen+`) AND (? OR (type NOT LIKE 'place.%' AND type NOT LIKE 'people.%'))
		ORDER BY seq LIMIT ?`, append(append([]any{seq}, args...), places), limit, func(rows *sql.Rows) (Event, error) {
		var e Event
		var data string
		var n int64
		err := rows.Scan(&n, &e.Type, &e.OccurredAt, &e.JobID, &e.ObservationID, &e.DutyID, &data,
			&e.Who.ClientID, &e.Who.GrantID, &e.Who.AgentID, &e.Who.TeamID, &e.Who.RunID)
		if !caller.Sees(e.Who) {
			e.Who = authority.Attribution{}
		}
		e.Cursor, e.Data = r.cursor(n), json.RawMessage(data)
		return e, err
	})
	if err != nil {
		return nil, "", false, err
	}
	next := r.cursor(seq)
	if len(events) > 0 {
		next = events[len(events)-1].Cursor
	}
	return events, next, more, nil
}
