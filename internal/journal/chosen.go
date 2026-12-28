package journal

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
)

const (
	keyModels    = "chosen_models"
	keyAddresses = "chosen_addresses"
)

// storedModel is like storedRetention: an edit of the config is newer than an older choice.
type storedModel struct{ Configured, Model string }

// ChooseModel remembers which model a connection uses instead of the configured one.
func (j *Journal) ChooseModel(ctx context.Context, now time.Time, by authority.Attribution, connection, configured, model string) error {
	return j.write(ctx, now, func(w writer) error {
		all, err := readMeta[storedModel](ctx, w.tx, keyModels)
		if err != nil {
			return err
		}
		all[connection] = storedModel{configured, model}
		err = w.putMeta(keyModels, all)
		if err != nil {
			return err
		}
		// Every observer sees events, and only some see the connections. So the model is left out.
		return w.event("connection.changed", ref{who: by}, map[string]any{"connection": connection})
	})
}

// ChosenModels returns the choices that are newer than the configuration, by connection.
func (r *Reader) ChosenModels(ctx context.Context, configured []config.Connection) (map[string]string, error) {
	all, err := readMeta[storedModel](ctx, r.db, keyModels)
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
