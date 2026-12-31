package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/finder"
	"github.com/lithix-src/aetherrf/internal/profile"
	"github.com/lithix-src/aetherrf/internal/radios"
)

// Radio is one that was registered beside the first one.
type Radio struct {
	ID      string
	Kind    radios.Kind
	Serial  string // Where it is, if it is on another computer.
	Name    string
	Antenna Antenna
	Added   int64
	// Protected and NewKey are only for the event. The key itself is in no journal.
	Protected, NewKey bool
}

// which names it for a message, without its address.
func (r Radio) which() string {
	if r.Kind.Remote() {
		return "a radio at another address"
	}
	return "the radio " + r.Serial
}

const radioColumns = `id, kind, serial, name, antenna_json, added_at`

func scanRadio(row interface{ Scan(...any) error }) (Radio, error) {
	var r Radio
	var antenna string
	err := row.Scan(&r.ID, &r.Kind, &r.Serial, &r.Name, &antenna, &r.Added)
	if err == nil {
		err = json.Unmarshal([]byte(antenna), &r.Antenna)
	}
	return r, err
}

// Radios lists the registered ones in the order in which they were added.
func (r *Reader) Radios(ctx context.Context) ([]Radio, error) {
	out, _, err := list(ctx, r.db, `SELECT `+radioColumns+` FROM receivers WHERE removed_at IS NULL ORDER BY seq LIMIT ?`, nil, math.MaxInt32,
		func(rows *sql.Rows) (Radio, error) { return scanRadio(rows) })
	return out, err
}

// mostRadios bounds how many can be registered beside main.
const mostRadios = 7

// PutRadio registers a radio, or changes the name and the antenna of one. Without an antenna
// it keeps the one that it has. An ID never passes to another radio.
func (j *Journal) PutRadio(ctx context.Context, now time.Time, by authority.Attribution, next Radio, antenna *finder.Antenna) error {
	return j.write(ctx, now, func(w writer) error {
		about := ref{who: by, radio: next.ID}
		var used bool
		old, err := scanRadio(w.tx.QueryRowContext(ctx, `SELECT `+radioColumns+` FROM receivers WHERE id = ? ORDER BY seq DESC LIMIT 1`, next.ID))
		known := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if known && (old.Kind != next.Kind || old.Serial != next.Serial) {
			return authority.WrongState(fmt.Sprintf("the ID %s belongs to %s for good, so that its records stay true; choose another ID", old.ID, old.which()))
		}
		var other string
		err = w.tx.QueryRowContext(ctx, `SELECT id FROM receivers WHERE kind = ? AND serial = ? AND id <> ? AND removed_at IS NULL`, next.Kind, next.Serial, next.ID).Scan(&other)
		if err == nil {
			return authority.WrongState("this radio is already registered as " + other)
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		count := 0
		if err := w.tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MAX(id = ?), 0) FROM receivers WHERE removed_at IS NULL`, next.ID).Scan(&count, &used); err != nil {
			return err
		}
		if !used && count >= mostRadios {
			return authority.WrongState(fmt.Sprintf("a station can have %d radios", mostRadios+1))
		}
		next.Antenna = Antenna{Antenna: finder.UsualAntenna}
		if known {
			next.Antenna = old.Antenna
		}
		changed := false
		if antenna != nil {
			next.Antenna, changed = next.Antenna.replace(*antenna, w.now)
		}
		if used {
			err = w.exec(`UPDATE receivers SET name = ?, antenna_json = ? WHERE id = ? AND removed_at IS NULL`, next.Name, marshal(next.Antenna), next.ID)
		} else {
			err = w.exec(`INSERT INTO receivers (id, kind, serial, name, antenna_json, added_at) VALUES (?, ?, ?, ?, ?, ?)`,
				next.ID, next.Kind, next.Serial, next.Name, marshal(next.Antenna), w.now)
		}
		if err != nil {
			return err
		}
		if !used || old.Name != next.Name || next.NewKey {
			data := map[string]any{"kind": next.Kind, "name": next.Name}
			if next.Kind.Remote() {
				data["protected"] = next.Protected
			} else {
				data["serial"] = next.Serial
			}
			if err := w.event("receiver.registered", about, data); err != nil {
				return err
			}
		}
		if changed {
			return w.event("antenna.changed", about, next.Antenna.about())
		}
		return nil
	})
}

// RemoveRadio ends a registration, and a fault that the radio still has. Its records stay.
func (j *Journal) RemoveRadio(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`UPDATE receivers SET removed_at = MAX(added_at, ?) WHERE id = ? AND removed_at IS NULL`, w.now, id)
		if err == nil && n == 0 {
			err = ErrNotFound
		}
		if err != nil {
			return err
		}
		if _, err := w.closeFaultOf(id, w.now); err != nil {
			return err
		}
		return w.event("receiver.removed", ref{who: by, radio: id}, map[string]any{})
	})
}

// usedBy is like jobRef, with the radio that a job used.
func (w writer) usedBy(job string) (ref, error) {
	about, err := w.jobRef(job)
	if err == nil {
		err = w.tx.QueryRowContext(w.ctx, `SELECT COALESCE(receiver_id, 'main') FROM jobs WHERE id = ?`, job).Scan(&about.radio)
	}
	return about, err
}

// period is a time in which a radio was part of the station.
type period struct{ from, to int64 }

func periods(ctx context.Context, q querier, id string) ([]period, error) {
	if id == radios.Main {
		return []period{{math.MinInt64, math.MaxInt64}}, nil
	}
	out, _, err := list(ctx, q, `SELECT added_at, COALESCE(removed_at, ?) FROM receivers WHERE id = ? ORDER BY seq LIMIT ?`,
		[]any{math.MaxInt64, id}, math.MaxInt32, func(rows *sql.Rows) (p period, err error) { return p, rows.Scan(&p.from, &p.to) })
	return out, err
}

// Since is from when on the records of a radio count. Without a radio, it is about all of them, also
// about those that were removed.
type Since struct {
	ReceiverID string
	MS         int64
}

// counts keeps the records that any of these allows. The earliest time comes first and by itself,
// because SQLite looks nothing up by what stands in an OR, and would read the whole journal.
func counts(all []Since) (cond string, args []any) {
	first := int64(math.MaxInt64)
	for _, s := range all {
		first = min(first, s.MS)
	}
	parts := []string{}
	args = []any{first}
	for _, s := range all {
		parts = append(parts, "(? IN ('', receiver_id) AND started_at >= ?)")
		args = append(args, s.ReceiverID, s.MS)
	}
	return "started_at >= ? AND (" + strings.Join(append(parts, "FALSE"), " OR ") + ")", args
}

// tunerGain is nil for a radio with the gains of a HackRF.
func tunerGain(g profile.Gains) any {
	if g.Tuner {
		return g.TunerTenthsDB
	}
	return nil
}

// scanTuner reads what tunerGain wrote.
type scanTuner struct{ g *profile.Gains }

func (s scanTuner) Scan(v any) error {
	n, ok := v.(int64)
	s.g.Tuner, s.g.TunerTenthsDB = ok, int(n)
	return nil
}

// RestartedRadio notes that someone restarted a radio.
func (j *Journal) RestartedRadio(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		return w.event("receiver.restarted", ref{who: by, radio: id}, map[string]any{})
	})
}
