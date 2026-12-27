package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/devices"
)

// Device is a remote that an owner registered as their own, in the form of the contract's
// RegisteredDevice schema. What it is recognized by is not part of that.
type Device struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Kind         string `json:"kind"`
	Model        string `json:"model"`
	CodeType     string `json:"code_type"`
	CodeKept     bool   `json:"code_kept"`
	Registered   string `json:"registered_at"`
	recognizedBy string
}

// Devices lists the registered remotes, newest first, without their codes.
func (r *Reader) Devices(ctx context.Context) ([]Device, error) {
	out, _, err := list(ctx, r.db, `SELECT id, name, kind, model, code_type, code IS NOT NULL, registered_at, code_key FROM registered_devices
		ORDER BY registered_at DESC, id LIMIT ?`, nil, math.MaxInt32, func(rows *sql.Rows) (d Device, err error) {
		var at int64
		err = rows.Scan(&d.ID, &d.Name, &d.Kind, &d.Model, &d.CodeType, &d.CodeKept, &at, &d.recognizedBy)
		d.Registered = Stamp(at)
		return d, err
	})
	return out, err
}

// Recognized returns what a decoder needs to recognize the registered remotes.
func (r *Reader) Recognized(ctx context.Context) ([]devices.Registered, error) {
	all, err := r.Devices(ctx)
	var out []devices.Registered
	for _, d := range all {
		out = append(out, devices.Registered{ID: d.ID, Name: d.Name, Key: d.recognizedBy})
	}
	return out, err
}

// DeviceCode returns the code of a registered remote, or nothing if it changes.
func (r *Reader) DeviceCode(ctx context.Context, id string) (d Device, code []devices.Part, err error) {
	var raw sql.NullString
	err = r.db.QueryRowContext(ctx, `SELECT id, code_type, code FROM registered_devices WHERE id = ?`, id).Scan(&d.ID, &d.CodeType, &raw)
	if err != nil {
		return d, nil, missing(err)
	}
	if raw.Valid {
		err = json.Unmarshal([]byte(raw.String), &code)
	}
	return d, code, err
}

// RegisterDevice keeps the remote that an owner confirmed as theirs. The event about it does
// not hold the code.
func (j *Journal) RegisterDevice(ctx context.Context, now time.Time, by authority.Attribution, name string, c devices.Candidate) (Device, error) {
	d := Device{
		ID: newID("dev"), Name: name, Kind: c.Device.Kind, Model: c.Device.Model, CodeType: c.Device.CodeType,
		CodeKept: len(c.Secret.Code) > 0, Registered: Stamp(now.UnixMilli()),
	}
	var code any
	if d.CodeKept {
		code = marshal(c.Secret.Code)
	}
	return d, j.write(ctx, now, func(w writer) error {
		err := w.exec(`INSERT INTO registered_devices (id, name, kind, model, code_type, code_key, code, registered_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			d.ID, d.Name, d.Kind, d.Model, d.CodeType, c.Secret.Key, code, w.now)
		if err != nil {
			return err
		}
		return w.event("device.registered", ref{who: by}, map[string]any{"device_id": d.ID, "name": d.Name})
	})
}

// RemoveDevice forgets a registered remote and its code. Records keep the name.
func (j *Journal) RemoveDevice(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM registered_devices WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return w.event("device.removed", ref{who: by}, map[string]any{"device_id": id})
	})
}
