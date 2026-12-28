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

const (
	keyHeldSince = "held_since"
	keyRetention = "retention"
)

// Hold records an emergency stop and marks the running job as stopping. It returns when
// the hold began, which is earlier than now if there already was one.
func (j *Journal) Hold(ctx context.Context, now time.Time, by authority.Attribution) (int64, error) {
	var since int64
	err := j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO NOTHING`, keyHeldSince, itoa(w.now))
		if err != nil {
			return err
		}
		if n > 0 {
			if err := w.event("station.held", ref{who: by}, map[string]any{}); err != nil {
				return err
			}
		}
		if since, err = mark(ctx, w.tx, keyHeldSince, 0); err != nil {
			return err
		}
		return w.withdraw("emergency_stop", `state = 'running'`)
	})
	return since, err
}

// Release ends an emergency stop.
func (j *Journal) Release(ctx context.Context, now time.Time, by authority.Attribution) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`DELETE FROM station_meta WHERE key = ?`, keyHeldSince)
		if err != nil || n == 0 {
			return err
		}
		return w.event("station.released", ref{who: by}, map[string]any{})
	})
}

// HeldSince returns when an emergency stop began, or 0 if there is none.
func (r *Reader) HeldSince(ctx context.Context) (int64, error) {
	return mark(ctx, r.db, keyHeldSince, 0)
}

// storedRetention remembers which configured policy the owner replaced. When the config
// no longer says that, the owner has edited it since, and the edit is the latest word.
type storedRetention struct{ Configured, Policy config.Retention }

// SetRetention replaces the configured retention policy.
func (j *Journal) SetRetention(ctx context.Context, now time.Time, by authority.Attribution, configured, policy config.Retention) error {
	return j.write(ctx, now, func(w writer) error {
		err := w.exec(`INSERT INTO station_meta (key, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value`,
			keyRetention, marshal(storedRetention{configured, policy}))
		if err != nil {
			return err
		}
		return w.event("retention.changed", ref{who: by}, map[string]any{
			"spectra_seconds": int64(policy.Spectra / time.Second), "observations_seconds": int64(policy.Observations / time.Second),
			"events_seconds": int64(policy.Events / time.Second),
			"audio_seconds":  int64(policy.Audio / time.Second), "audio_max_bytes": policy.AudioMaxBytes,
			"video_seconds": int64(policy.Video / time.Second), "video_max_bytes": policy.VideoMaxBytes,
			"discussions_seconds": int64(policy.Discussions / time.Second),
		})
	})
}

// Retention returns the policy in force, given the configured one.
func (r *Reader) Retention(ctx context.Context, configured config.Retention) (config.Retention, error) {
	var raw string
	err := r.db.QueryRowContext(ctx, `SELECT value FROM station_meta WHERE key = ?`, keyRetention).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return configured, nil
	}
	var s storedRetention
	if err == nil {
		err = json.Unmarshal([]byte(raw), &s)
	}
	if s.Configured.Audio == 0 {
		// It was stored before there was sound. What it does say still holds.
		for _, r := range []*config.Retention{&s.Configured, &s.Policy} {
			r.Audio, r.AudioMaxBytes = configured.Audio, configured.AudioMaxBytes
		}
	}
	if s.Configured.Video == 0 {
		// The same for television.
		for _, r := range []*config.Retention{&s.Configured, &s.Policy} {
			r.Video, r.VideoMaxBytes = configured.Video, configured.VideoMaxBytes
		}
	}
	if s.Configured.Discussions == 0 {
		// The same for discussions.
		s.Configured.Discussions, s.Policy.Discussions = configured.Discussions, configured.Discussions
	}
	if err != nil || s.Configured != configured {
		return configured, err
	}
	return s.Policy, nil
}

// PutDuty creates or replaces a duty that the API manages, and returns when it is due.
func (j *Journal) PutDuty(ctx context.Context, now time.Time, by authority.Attribution, d config.Duty) (time.Time, error) {
	var next int64
	err := j.write(ctx, now, func(w writer) (err error) { next, err = w.syncDuty(d, "api", by); return err })
	return time.UnixMilli(next), err
}

// RetireDuty ends a duty. Its history stays.
func (j *Journal) RetireDuty(ctx context.Context, now time.Time, by authority.Attribution, d config.Duty) error {
	return j.write(ctx, now, func(w writer) error {
		n, err := w.changed(`UPDATE duties SET state = 'retired' WHERE id = ? AND state = 'active'`, d.ID)
		if err != nil || n == 0 {
			return err
		}
		return w.dutyEvent("duty.retired", d, by)
	})
}
