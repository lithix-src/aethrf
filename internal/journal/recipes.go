package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/profile"
)

const keyUI = "ui_settings"

// Recipes lists the custom recipes, in order of their IDs.
func (r *Reader) Recipes(ctx context.Context) ([]profile.Profile, error) {
	out, _, err := list(ctx, r.db, `SELECT profile_json FROM recipes ORDER BY id LIMIT ?`, nil, math.MaxInt32,
		func(rows *sql.Rows) (p profile.Profile, err error) {
			var raw string
			if err := rows.Scan(&raw); err != nil {
				return p, err
			}
			return p, json.Unmarshal([]byte(raw), &p)
		})
	return out, err
}

// SaveRecipe creates or replaces a custom recipe.
func (j *Journal) SaveRecipe(ctx context.Context, now time.Time, by authority.Attribution, p profile.Profile) error {
	return j.write(ctx, now, func(w writer) error {
		err := w.exec(`INSERT INTO recipes (id, profile_json, saved_at) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET profile_json = excluded.profile_json, saved_at = excluded.saved_at`, p.ID, marshal(p), w.now)
		if err != nil {
			return err
		}
		return w.event("recipe.saved", ref{who: by}, map[string]any{"profile_id": p.ID})
	})
}

// RemoveRecipe forgets a custom recipe. Observations made with it stay.
func (j *Journal) RemoveRecipe(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM recipes WHERE id = ?`, id)
		if err != nil || n == 0 {
			return err
		}
		return w.event("recipe.removed", ref{who: by}, map[string]any{"profile_id": id})
	})
}

// storedUI is like storedRetention: an edit of the config is newer than an older change.
type storedUI struct{ Configured, Setting config.UI }

// SetUI replaces the configured UI settings.
func (j *Journal) SetUI(ctx context.Context, now time.Time, by authority.Attribution, configured, setting config.UI) error {
	return j.write(ctx, now, func(w writer) error {
		err := w.exec(`INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value`,
			keyUI, marshal(storedUI{configured, setting}))
		if err != nil {
			return err
		}
		data := map[string]any{"advanced_rf_controls": setting.AdvancedRFControls, "agent_looks_live": !setting.AgentStaysOff, "agent_name": setting.Agent()}
		if v := setting.AgentVoice; v.Voice != "" {
			data["agent_voice"] = map[string]any{"voice": v.Voice, "speed": v.Speed, "pitch": v.Pitch}
		}
		return w.event("ui.changed", ref{who: by}, data)
	})
}

// UI returns the UI settings in force, given the configured ones.
func (r *Reader) UI(ctx context.Context, configured config.UI) (config.UI, error) {
	var raw string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = ?`, keyUI).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return configured, nil
	}
	var s storedUI
	if err == nil {
		err = json.Unmarshal([]byte(raw), &s)
	}
	if err != nil || s.Configured != configured {
		return configured, err
	}
	return s.Setting, nil
}
