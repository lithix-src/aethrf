package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
)

// mostAddresses is how many connections an owner can add without the configuration.
const mostAddresses = 5

// storedAddress is where a model server is. Configured is the address of the environment that
// it took the place of, if there was one: a newer one there ends it.
type storedAddress struct{ Configured, URL string }

func readMeta[T any](ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, key string,
) (map[string]T, error) {
	out := map[string]T{}
	var raw string
	err := q.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = ?`, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal([]byte(raw), &out)
}

func (w writer) putMeta(key string, all any) error {
	return w.exec(`INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value`, key, marshal(all))
}

// SetAddress remembers where the model server of a connection is, and its model, if one is
// chosen already. With an empty address it forgets both.
func (j *Journal) SetAddress(ctx context.Context, now time.Time, by authority.Attribution, connection, configured, address, model string) error {
	return j.write(ctx, now, func(w writer) error {
		all, err := readMeta[storedAddress](ctx, w.tx, keyAddresses)
		if err != nil {
			return err
		}
		chosen, err := readMeta[storedModel](ctx, w.tx, keyModels)
		if err != nil {
			return err
		}
		delete(all, connection)
		delete(chosen, connection)
		if address != "" {
			if len(all) >= mostAddresses {
				return authority.WrongState("there are 5 connections already. Forget one first")
			}
			all[connection] = storedAddress{configured, address}
		}
		if model != "" {
			chosen[connection] = storedModel{Model: model}
		}
		if err := errors.Join(w.putMeta(keyAddresses, all), w.putMeta(keyModels, chosen)); err != nil {
			return err
		}
		// Not the address, for the same reason as a model.
		return w.event("connection.changed", ref{who: by}, map[string]any{"connection": connection})
	})
}

// Addresses returns the connections that an owner set and that still hold. One of the file, and
// a newer address of the environment, count more.
func (r *Reader) Addresses(ctx context.Context, configured []config.Connection) ([]config.Connection, error) {
	all, err := readMeta[storedAddress](ctx, r.db, keyAddresses)
	if err != nil {
		return nil, err
	}
	for _, c := range configured {
		if one, ok := all[c.Name]; ok && (!c.Preset || one.Configured != c.URL) {
			delete(all, c.Name)
		}
	}
	var out []config.Connection
	for _, name := range slices.Sorted(maps.Keys(all)) {
		out = append(out, config.OnPage(name, all[name].URL))
	}
	return out, nil
}
