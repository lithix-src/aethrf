package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
)

const keyModels = "chosen_models"

// storedModel is like storedRetention: an edit of the config is newer than an older choice.
type storedModel struct{ Configured, Model string }

func chosenModels(ctx context.Context, q interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
},
) (map[string]storedModel, error) {
	out := map[string]storedModel{}
	var raw string
	err := q.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = ?`, keyModels).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal([]byte(raw), &out)
}

// ChooseModel remembers which model a connection uses instead of the configured one.
func (j *Journal) ChooseModel(ctx context.Context, now time.Time, by authority.Attribution, connection, configured, model string) error {
	return j.write(ctx, now, func(w writer) error {
		all, err := chosenModels(ctx, w.tx)
		if err != nil {
			return err
		}
		all[connection] = storedModel{configured, model}
		err = w.exec(`INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value`, keyModels, marshal(all))
		if err != nil {
			return err
		}
		// Every observer sees events, and only some see the connections. So the model is left out.
		return w.event("connection.changed", ref{who: by}, map[string]any{"connection": connection})
	})
}

// ChosenModels returns the choices that are newer than the configuration, by connection.
func (r *Reader) ChosenModels(ctx context.Context, configured []config.Connection) (map[string]string, error) {
	all, err := chosenModels(ctx, r.db)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, c := range configured {
		if one, ok := all[c.Name]; ok && one.Configured == c.Model {
			out[c.Name] = one.Model
		}
	}
	return out, nil
}
