package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/bands"
	"github.com/lithix-src/aetherrf/internal/radios"
)

const (
	keyRefresh = "refresh"
	keyMoved   = "moved_at"
)

// storedRefresh is like storedAccess.
type storedRefresh struct{ Configured, Setting time.Duration }

// SetRefresh chooses how often the station refreshes by itself, whatever the config says. 0 is never.
func (j *Journal) SetRefresh(ctx context.Context, now time.Time, by authority.Attribution, configured, setting time.Duration) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, keyRefresh, marshal(storedRefresh{configured, setting})); err != nil {
			return err
		}
		return w.event("refresh.changed", ref{who: by}, map[string]any{"every_seconds": int64(setting / time.Second)})
	})
}

// RefreshEvery returns how often the station refreshes by itself, given what the config says.
func (r *Reader) RefreshEvery(ctx context.Context, configured time.Duration) (time.Duration, error) {
	raw, err := text(ctx, r.db, keyRefresh)
	if err != nil || raw == "" {
		return configured, err
	}
	var s storedRefresh
	if err := json.Unmarshal([]byte(raw), &s); err != nil || s.Configured != configured {
		return configured, err
	}
	return s.Setting, nil
}

// Moved notes that the station is at another place since a moment. Which one is said to nobody.
func (j *Journal) Moved(ctx context.Context, now time.Time, by authority.Attribution, since time.Time) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, keyMoved, strconv.FormatInt(since.UnixMilli(), 10)); err != nil {
			return err
		}
		return w.event("station.moved", ref{who: by}, map[string]any{"since": Stamp(since.UnixMilli())})
	})
}

// MovedAt returns since when the station is where it is, or 0 if nobody ever said that it moved.
func (r *Reader) MovedAt(ctx context.Context) (int64, error) {
	raw, err := text(ctx, r.db, keyMoved)
	if err != nil || raw == "" {
		return 0, err
	}
	return strconv.ParseInt(raw, 10, 64)
}

// NewestBy returns the newest record of each of these recipes, among the records that count.
func (r *Reader) NewestBy(ctx context.Context, since []Since, recipes []string) (map[string]Look, error) {
	out := map[string]Look{}
	for _, id := range recipes {
		found, err := r.looksBy(ctx, since, id, 1)
		if err != nil {
			return nil, err
		}
		if len(found) > 0 {
			out[id] = Look{ObservationID: found[0].ObservationID, At: found[0].At, ProfileID: id}
		}
	}
	return out, nil
}

// Count is what one look found.
type Count struct {
	ObservationID, ReceiverID string
	At                        int64
	Senders                   int                // Aircraft, ships or devices that were read.
	Signals                   map[bands.Type]int // Those that stood out, without lines of the radio's own.
	LowHz, HighHz             map[bands.Type]int64
	seq                       int64
}

func (r *Reader) looksBy(ctx context.Context, since []Since, recipe string, limit int) ([]Count, error) {
	which, args := counts(since)
	found, _, err := list(ctx, r.db, `SELECT seq, id, receiver_id, ended_at, COALESCE(decoded_count, 0) FROM observations
		WHERE profile_id = ? AND `+which+` AND capture = 'scan' AND examined = 1 ORDER BY started_at DESC, seq DESC LIMIT ?`,
		append([]any{recipe}, args...), limit, func(rows *sql.Rows) (c Count, err error) {
			return c, rows.Scan(&c.seq, &c.ObservationID, &c.ReceiverID, &c.At, &c.Senders)
		})
	return found, err
}

// Counts returns what the newest looks with a recipe found, the newest first, among the records that
// count. Only those of the radio that did the newest one can be compared with it.
func (r *Reader) Counts(ctx context.Context, since []Since, recipe string, limit int, signals bool) ([]Count, error) {
	found, err := r.looksBy(ctx, since, recipe, limit)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	out, at, seqs := []Count{}, map[int64]int{}, []any{}
	for _, c := range found {
		if c.ReceiverID == found[0].ReceiverID {
			c.Signals, c.LowHz, c.HighHz = map[bands.Type]int{}, map[bands.Type]int64{}, map[bands.Type]int64{}
			at[c.seq], seqs = len(out), append(seqs, c.seq)
			out = append(out, c)
		}
	}
	if !signals {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT observation_seq, hz FROM signals WHERE observation_seq IN (?`+strings.Repeat(", ?", len(seqs)-1)+`) AND NOT `+ownLine, seqs...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var seq, hz int64
		if err := rows.Scan(&seq, &hz); err != nil {
			return nil, err
		}
		c, t := out[at[seq]], bands.At(hz).Type
		c.Signals[t]++
		if low, ok := c.LowHz[t]; !ok || hz < low {
			c.LowHz[t] = hz
		}
		c.HighHz[t] = max(c.HighHz[t], hz)
	}
	return out, rows.Err()
}

// Here returns from when on the records of each radio say what arrives here: at most some days back, not
// from before it had its antenna, and not from another place. A radio on another computer did not move.
func (r *Reader) Here(ctx context.Context, now int64, days int) ([]Since, error) {
	first, err := r.Antenna(ctx)
	if err != nil {
		return nil, err
	}
	more, err := r.Radios(ctx)
	if err != nil {
		return nil, err
	}
	moved, err := r.MovedAt(ctx)
	oldest := now - int64(days)*24*time.Hour.Milliseconds()
	out := []Since{{ReceiverID: radios.Main, MS: max(first.SinceMS, oldest, moved)}}
	for _, m := range more {
		one := Since{ReceiverID: m.ID, MS: max(m.Antenna.SinceMS, oldest)}
		if !m.Kind.Remote() {
			one.MS = max(one.MS, moved)
		}
		out = append(out, one)
	}
	return out, err
}
