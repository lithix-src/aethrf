package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/mesh"
)

// LoginDevice is what is known about the device behind a login. The times are 0 for what never was.
type LoginDevice struct {
	Said    mesh.Said
	SaidAt  int64
	Asked   mesh.Asked
	AskedAt int64
}

const deviceColumns = `client_id, COALESCE(said, '{}'), COALESCE(said_at, 0), COALESCE(asked, '{"off":[]}'), COALESCE(asked_at, 0)`

func scanDevice(row interface{ Scan(...any) error }) (id string, d LoginDevice, err error) {
	var said, asked string
	if err := row.Scan(&id, &said, &d.SaidAt, &asked, &d.AskedAt); err != nil {
		return id, d, err
	}
	return id, d, errors.Join(json.Unmarshal([]byte(said), &d.Said), json.Unmarshal([]byte(asked), &d.Asked))
}

// LoginDevices returns them by the ID of their login.
func (r *Reader) LoginDevices(ctx context.Context) (map[string]LoginDevice, error) {
	out := map[string]LoginDevice{}
	_, _, err := list(ctx, r.db, `SELECT `+deviceColumns+` FROM login_devices LIMIT ?`, nil, 1_000_000, func(rows *sql.Rows) (string, error) {
		id, d, err := scanDevice(rows)
		out[id] = d
		return id, err
	})
	return out, err
}

func (w writer) device(id string) (LoginDevice, error) {
	_, d, err := scanDevice(w.tx.QueryRowContext(w.ctx, `SELECT `+deviceColumns+` FROM login_devices WHERE client_id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return LoginDevice{Asked: mesh.Asked{Off: []string{}}}, nil
	}
	return d, err
}

// DeviceSaid keeps what a device said about itself, and returns what is asked of it. It is no event: a device says it often.
func (j *Journal) DeviceSaid(ctx context.Context, now time.Time, id string, said mesh.Said) (asked mesh.Asked, err error) {
	err = j.write(ctx, now, func(w writer) error {
		d, err := w.device(id)
		asked = d.Asked
		return errors.Join(err, w.exec(`INSERT INTO login_devices (client_id, said, said_at) VALUES (?1, ?2, ?3)
			ON CONFLICT (client_id) DO UPDATE SET said = ?2, said_at = ?3`, id, marshal(said), w.now))
	})
	return asked, err
}

// AskDevice keeps what is asked of a device. The same again changes nothing.
func (j *Journal) AskDevice(ctx context.Context, now time.Time, by authority.Attribution, id string, asked mesh.Asked) error {
	return j.write(ctx, now, func(w writer) error {
		before, err := w.device(id)
		if err != nil || marshal(before.Asked) == marshal(asked) {
			return err
		}
		if err := w.exec(`INSERT INTO login_devices (client_id, asked, asked_at) VALUES (?1, ?2, ?3)
			ON CONFLICT (client_id) DO UPDATE SET asked = ?2, asked_at = ?3`, id, marshal(asked), w.now); err != nil {
			return err
		}
		data := map[string]any{"asked_client_id": id, "paused": asked.Paused, "off": asked.Off}
		if asked.PaceSeconds != nil {
			data["pace_seconds"] = *asked.PaceSeconds
		}
		return w.event("client.asked", ref{who: by}, data)
	})
}
