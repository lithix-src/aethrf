package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/channels"
	"github.com/lithix-src/aetherrf/internal/evidence"
	"github.com/lithix-src/aetherrf/internal/profile"
)

// mostScans bounds how many scans of broadcasts are looked through, and mostPlayed how many
// receptions. A duty every minute makes 10,080 in a week, and only the newest count.
const (
	mostScans  = 2000
	mostPlayed = 200
	// leastTry is how long a reception must last to say that nothing arrived.
	leastTry = 10 * time.Second
)

// Scans returns the sweeps that went over any of these ranges and still have their spectrum, newest
// first, among the records that count. With recipes, only those that were made with one of them.
func (r *Reader) Scans(ctx context.Context, since []Since, ranges [][2]int64, recipes ...string) ([]channels.Scan, error) {
	which, args := counts(since)
	if len(recipes) > 0 {
		which += " AND profile_id IN (?" + strings.Repeat(", ?", len(recipes)-1) + ")"
		for _, id := range recipes {
			args = append(args, id)
		}
	}
	in := []string{}
	for _, one := range ranges {
		in = append(in, "(low < ? AND high > ?)")
		args = append(args, one[1], one[0])
	}
	found, _, err := list(ctx, r.db, `SELECT receiver_id, id, ended_at, json_extract(profile_json, '$.spectrum_sweep.start_hz') AS low,
		json_extract(profile_json, '$.spectrum_sweep.stop_hz') AS high, json_extract(profile_json, '$.spectrum_sweep.bin_width_hz')
		FROM observations WHERE `+which+` AND examined = 1 AND spectrum_state = 'available' AND low IS NOT NULL AND (`+strings.Join(in, " OR ")+`)
		ORDER BY started_at DESC, seq DESC LIMIT ?`, args, mostScans, func(rows *sql.Rows) (s channels.Scan, err error) {
		return s, rows.Scan(&s.ReceiverID, &s.ObservationID, &s.At, &s.StartHz, &s.StopHz, &s.BinHz)
	})
	return found, err
}

// Played returns what became of watching and listening to broadcasts, newest first, among the
// records that count. A try that was too short, or that the computer could not follow, says nothing.
func (r *Reader) Played(ctx context.Context, since []Since) ([]channels.Try, error) {
	which, args := counts(since)
	type played struct {
		channels.Try
		from        int64
		tv, said    sql.NullString
		heard       sql.NullBool
		profileJSON string
	}
	found, _, err := list(ctx, r.db, `SELECT receiver_id, id, started_at, ended_at, profile_json, television, station_text,
		(SELECT MAX(heard) FROM recordings WHERE observation_id = observations.id)
		FROM observations WHERE `+which+` AND (television IS NOT NULL OR json_extract(profile_json, '$.broadcast_audio.frequency_hz') IS NOT NULL)
		ORDER BY started_at DESC, seq DESC LIMIT ?`, args, mostPlayed, func(rows *sql.Rows) (p played, err error) {
		return p, rows.Scan(&p.ReceiverID, &p.ObservationID, &p.from, &p.At, &p.profileJSON, &p.tv, &p.said, &p.heard)
	})
	if err != nil {
		return nil, err
	}
	out := []channels.Try{}
	for _, p := range found {
		t, brief := p.Try, p.At-p.from < leastTry.Milliseconds()
		if p.tv.Valid {
			var tv evidence.Television
			if err := json.Unmarshal([]byte(p.tv.String), &tv); err != nil {
				return nil, err
			}
			if !tv.Received && (brief || tv.TooSlow) {
				continue
			}
			t.Hz, t.Arrived, t.There, t.Name = tv.FrequencyHz, tv.Received, tv.Received || tv.Missing == evidence.NotReadable, nameOf(tv)
			t.Programs = slices.DeleteFunc(tv.Programs, func(p evidence.TVProgram) bool { return p.Encrypted })
			out = append(out, t)
			continue
		}
		var recipe profile.Profile
		if err := json.Unmarshal([]byte(p.profileJSON), &recipe); err != nil {
			return nil, err
		}
		var text evidence.StationText
		if p.said.Valid {
			if err := json.Unmarshal([]byte(p.said.String), &text); err != nil {
				return nil, err
			}
		}
		// Without a recording, only what the station said about itself shows that it arrived.
		t.Hz, t.Name, t.Arrived = recipe.Audio.FrequencyHz, text.Name, p.heard.Bool || text.Groups > 0
		if t.There = t.Arrived; !t.Arrived && (brief || !p.heard.Valid) {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// nameOf is what a television shows for a channel: its first open program.
func nameOf(tv evidence.Television) string {
	for _, p := range tv.Programs {
		if !p.Encrypted {
			return strings.TrimSpace(p.Channel + " " + p.Name)
		}
	}
	return ""
}

// KeptChannels returns the broadcasts that someone wants in the list.
func (r *Reader) KeptChannels(ctx context.Context) ([]channels.Kept, error) {
	out, _, err := list(ctx, r.db, `SELECT frequency_hz, name FROM kept_channels ORDER BY frequency_hz LIMIT ?`, nil, math.MaxInt32,
		func(rows *sql.Rows) (k channels.Kept, err error) { return k, rows.Scan(&k.Hz, &k.Name) })
	return out, err
}

// KeepChannel keeps a broadcast in the list, or changes its name.
func (j *Journal) KeepChannel(ctx context.Context, now time.Time, by authority.Attribution, c channels.Kept) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`INSERT INTO kept_channels (frequency_hz, name, kept_at) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET name = excluded.name WHERE name <> excluded.name`, c.Hz, c.Name, w.now)
		if err != nil || n == 0 {
			return err
		}
		about := map[string]any{"frequency_hz": c.Hz}
		if c.Name != "" {
			about["name"] = c.Name
		}
		return w.event("channel.kept", ref{who: by}, about)
	})
}

// ForgetChannel takes a broadcast out again.
func (j *Journal) ForgetChannel(ctx context.Context, now time.Time, by authority.Attribution, hz int64) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM kept_channels WHERE frequency_hz = ?`, hz)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		if err != nil {
			return err
		}
		return w.event("channel.forgotten", ref{who: by}, map[string]any{"frequency_hz": hz})
	})
}
