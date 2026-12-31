package journal

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/root"
)

const keyRoot = "root"

// Root is how root is proven, as it was last written.
func (r *Reader) Root(ctx context.Context) (on bool, keys []root.Key, recovery [][]byte, err error) {
	set, err := text(ctx, r.db, keyRoot)
	if err != nil {
		return false, nil, nil, err
	}
	keys, _, err = list(ctx, r.db, `SELECT id, client_id, name, kind, address, data, added_at FROM root_keys ORDER BY added_at, id LIMIT ?`, nil, 1_000_000,
		func(rows *sql.Rows) (k root.Key, err error) {
			return k, rows.Scan(&k.ID, &k.ClientID, &k.Name, &k.Kind, &k.Address, &k.Data, &k.AddedMS)
		})
	if err != nil {
		return false, nil, nil, err
	}
	recovery, _, err = list(ctx, r.db, `SELECT hash FROM root_recovery_codes LIMIT ?`, nil, 1_000_000,
		func(rows *sql.Rows) (h []byte, err error) { return h, rows.Scan(&h) })
	return set == "on", keys, recovery, err
}

func (w writer) rootChanged(by authority.Attribution, change string, more map[string]any) error {
	data := map[string]any{"change": change}
	for k, v := range more {
		data[k] = v
	}
	return w.event("root.changed", ref{who: by}, data)
}

// TurnRootOn makes owners prove root from now on.
func (j *Journal) TurnRootOn(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		return errors.Join(w.exec(setMetaSQL, keyRoot, "on"), w.rootChanged(by, "on", nil))
	})
}

// ResetRoot turns it off and forgets how it was proven.
func (j *Journal) ResetRoot(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		return errors.Join(w.exec(setMetaSQL, keyRoot, "off"), w.exec(`DELETE FROM root_keys`), w.exec(`DELETE FROM root_recovery_codes`),
			w.rootChanged(by, "off", nil))
	})
}

// AddRootKey keeps a key, and gives it its ID.
func (j *Journal) AddRootKey(ctx context.Context, now time.Time, by authority.Attribution, k root.Key) (root.Key, error) {
	k.ID, k.AddedMS = newID("rky"), now.UnixMilli()
	return k, j.write(ctx, now, func(w writer) error {
		return errors.Join(w.exec(`INSERT INTO root_keys (id, client_id, name, kind, address, data, added_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			k.ID, k.ClientID, k.Name, k.Kind, k.Address, k.Data, w.now), w.rootChanged(by, "key_added", map[string]any{"key_id": k.ID}))
	})
}

// RemoveRootKey forgets one.
func (j *Journal) RemoveRootKey(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		return errors.Join(w.exec(`DELETE FROM root_keys WHERE id = ?`, id), w.rootChanged(by, "key_removed", map[string]any{"key_id": id}))
	})
}

// SetRecoveryCodes replaces them. It gets their hashes.
func (j *Journal) SetRecoveryCodes(ctx context.Context, now time.Time, by authority.Attribution, hashes [][]byte) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(`DELETE FROM root_recovery_codes`); err != nil {
			return err
		}
		for _, h := range hashes {
			if err := w.exec(`INSERT INTO root_recovery_codes (hash) VALUES (?)`, h); err != nil {
				return err
			}
		}
		return w.rootChanged(by, "codes_made", nil)
	})
}

// RootUnlocked notes that a login proved root, and uses up the recovery code with this hash, if it was one.
func (j *Journal) RootUnlocked(ctx context.Context, now, until time.Time, by authority.Attribution, way root.Way, recovery []byte) error {
	return j.write(ctx, now, func(w writer) error {
		if recovery != nil {
			if err := w.exec(`DELETE FROM root_recovery_codes WHERE hash = ?`, recovery); err != nil {
				return err
			}
		}
		return w.event("root.unlocked", ref{who: by}, map[string]any{"way": way, "until": Stamp(until.UnixMilli())})
	})
}

// RootLocked notes that a session ended before its time.
func (j *Journal) RootLocked(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error { return w.event("root.locked", ref{who: by}, map[string]any{}) })
}

// RootRefused notes that this many proofs in a row were wrong.
func (j *Journal) RootRefused(ctx context.Context, now time.Time, by authority.Attribution, attempts int) error {
	return j.write(ctx, now, func(w writer) error {
		return w.event("root.refused", ref{who: by}, map[string]any{"attempts": attempts})
	})
}
