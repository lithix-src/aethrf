package journal

import (
	"context"
	"encoding/json"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
	"github.com/lithix-src/aetherrf/internal/limits"
)

const keyLimits = "limits"

// storedLimits is like storedRetention: an edit of the config is newer than an older change.
type storedLimits struct{ Configured, Setting limits.Settings }

// SetLimits replaces the configured limits.
func (j *Journal) SetLimits(ctx context.Context, now time.Time, by authority.Attribution, configured, setting limits.Settings) error {
	return j.write(ctx, now, func(w writer) error {
		if err := w.exec(setMetaSQL, keyLimits, marshal(storedLimits{configured, setting})); err != nil {
			return err
		}
		data := map[string]any{"size": setting.Size}
		if len(setting.Own) > 0 {
			data["own"] = setting.Own
		}
		return w.event("limits.changed", ref{who: by}, data)
	})
}

// Limits returns the limits in force, given the configured ones.
func (r *Reader) Limits(ctx context.Context, configured limits.Settings) (limits.Settings, error) {
	raw, err := text(ctx, r.db, keyLimits)
	if err != nil || raw == "" {
		return configured, err
	}
	var s storedLimits
	if err := json.Unmarshal([]byte(raw), &s); err != nil || !s.Configured.Equal(configured) {
		return configured, err
	}
	return s.Setting, nil
}
