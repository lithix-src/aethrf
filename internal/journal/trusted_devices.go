package journal

import (
	"context"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// LoginDevice returns what is known about the device behind one login.
func (r *Reader) LoginDevice(ctx context.Context, id string) (LoginDevice, error) {
	all, err := r.LoginDevices(ctx)
	return all[id], err
}

// TrustDevice lets a device answer without a tap, or no longer. The same again changes nothing.
func (j *Journal) TrustDevice(ctx context.Context, now time.Time, by authority.Attribution, id string, trusted bool) error {
	return j.write(ctx, now, func(w writer) error {
		before, err := w.device(id)
		if err != nil || before.Trusted == trusted {
			return err
		}
		change := w.exec(`DELETE FROM trusted_devices WHERE client_id = ?`, id)
		if trusted {
			change = w.exec(`INSERT INTO trusted_devices (client_id, trusted_at) VALUES (?, ?)`, id, w.now)
		}
		return errors.Join(change, w.event("client.trusted", ref{who: by}, map[string]any{"trusted_client_id": id, "trusted": trusted}))
	})
}

// DeviceSearched notes that somebody began to look for a phone, or that it ended. It never says where the phone is.
func (j *Journal) DeviceSearched(ctx context.Context, now time.Time, by authority.Attribution, id string, began bool) error {
	change := "ended"
	if began {
		change = "began"
	}
	return j.write(ctx, now, func(w writer) error {
		return w.event("client.searched", ref{who: by}, map[string]any{"searched_client_id": id, "change": change})
	})
}

// NewRequestID names a request to a phone.
func NewRequestID() string { return newID("req") }
