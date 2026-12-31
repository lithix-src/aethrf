package journal

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// Why a one-time code gives nobody a login any more.
var (
	ErrCodeUsed    = errors.New("somebody used this code already. If it was not this device, revoke the login")
	ErrCodeExpired = errors.New("this code is over. Make a new one")
)

// UseCode gives a client that began with a one-time code the secret with this hash. The same again answers the same
// for as long as the login lasts, for a reply that was lost.
func (j *Journal) UseCode(ctx context.Context, now time.Time, id string, hash []byte) (Client, error) {
	var c Client
	err := j.write(ctx, now, func(w writer) error {
		var secret, code []byte
		var until int64
		var revoked, taken bool
		err := w.tx.QueryRowContext(ctx, `SELECT secret_hash, code_hash, code_until, revoked_at IS NOT NULL,
			EXISTS (SELECT 1 FROM clients WHERE secret_hash = ?2) FROM clients WHERE id = ?1`, id, hash).Scan(&secret, &code, &until, &revoked, &taken)
		switch {
		case err != nil:
			return missing(err)
		case bytes.Equal(hash, code):
			return authority.Invalid("the secret must be another one than the code")
		case bytes.Equal(secret, hash) && !revoked:
		case !bytes.Equal(secret, code):
			return ErrCodeUsed
		case revoked || until <= w.now:
			return ErrCodeExpired
		case taken:
			return authority.Invalid("the device has to make a secret of its own")
		default:
			if err := w.exec(`UPDATE clients SET secret_hash = ? WHERE id = ?`, hash, id); err != nil {
				return err
			}
		}
		c, err = scanClient(w.tx.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM clients WHERE id = ?`, id))
		return err
	})
	return c, err
}

// EndUnusedCodes revokes the clients whose code nobody used in time.
func (j *Journal) EndUnusedCodes(ctx context.Context, now time.Time) error {
	ids, err := j.Reader().unusedCodes(ctx, now.UnixMilli())
	for _, id := range ids {
		_, one := j.RevokeClient(ctx, now, id)
		err = errors.Join(err, one)
	}
	return err
}

func (r *Reader) unusedCodes(ctx context.Context, now int64) (ids []string, err error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id FROM clients WHERE revoked_at IS NULL AND secret_hash = code_hash AND code_until <= ?`, now)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
