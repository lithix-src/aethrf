package journal

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
)

const pruneBatch = 500

// Prune removes records older than the policy, in small transactions so that evidence
// is never kept waiting for long. It remembers how far it got, so that pruned time
// reads as "no record" rather than "idle", and pruned events as a gap.
func (j *Journal) Prune(ctx context.Context, now time.Time, keep config.Retention) error {
	removed := map[string]any{}
	batches := func(name string, f func(w writer) (int64, error)) error {
		total := int64(0)
		for {
			var n int64
			err := j.write(ctx, now, func(w writer) (err error) { n, err = f(w); return err })
			if err != nil {
				return err
			}
			if total += n; n < pruneBatch {
				break
			}
		}
		if total > 0 {
			removed[name] = total
		}
		return nil
	}

	cut := now.Add(-keep.Spectra).UnixMilli()
	err := batches("spectra", func(w writer) (int64, error) {
		if err := w.exec(`DELETE FROM observation_spectra WHERE observation_id IN
			(SELECT id FROM observations WHERE spectrum_state = 'available' AND ended_at < ? ORDER BY ended_at, seq LIMIT ?)`, cut, pruneBatch); err != nil {
			return 0, err
		}
		return w.changed(`UPDATE observations SET spectrum_state = 'expired' WHERE seq IN
			(SELECT seq FROM observations WHERE spectrum_state = 'available' AND ended_at < ? ORDER BY ended_at, seq LIMIT ?)`, cut, pruneBatch)
	})
	if err != nil {
		return err
	}

	if err := j.pruneMedia(ctx, now, keep, removed); err != nil {
		return err
	}

	cut = now.Add(-keep.Discussions).UnixMilli()
	err = batches("discussions", func(w writer) (int64, error) {
		return w.changed(`DELETE FROM discussions WHERE id IN
			(SELECT id FROM discussions WHERE updated_at < ? AND state != 'answering' LIMIT ?)`, cut, pruneBatch)
	})
	if err != nil {
		return err
	}

	cut = now.Add(-keep.Observations).UnixMilli()
	for _, t := range []struct{ name, key string }{
		{"observations", "seq"}, {"coverage_intervals", "id"}, {"jobs", "seq"}, {"station_sessions", "id"},
	} {
		err := batches(t.name, func(w writer) (int64, error) {
			n, err := w.changed(`DELETE FROM `+t.name+` WHERE `+t.key+` IN
				(SELECT `+t.key+` FROM `+t.name+` WHERE ended_at < ? LIMIT ?)`, cut, pruneBatch)
			if err != nil || n == 0 {
				return n, err
			}
			return n, w.raise("records_pruned_before", cut)
		})
		if err != nil {
			return err
		}
	}

	// Permissions that ended, and then the keys that created things now gone.
	err = batches("grants", func(w writer) (int64, error) {
		return w.changed(`DELETE FROM grants WHERE id IN (SELECT id FROM grants AS g WHERE (revoked_at < ?1 OR expires_at < ?1)
			AND NOT EXISTS (SELECT 1 FROM jobs WHERE grant_id = g.id AND state IN ('queued', 'running', 'stopping')) LIMIT ?2)`, cut, pruneBatch)
	})
	if err != nil {
		return err
	}
	err = batches("idempotency_keys", func(w writer) (int64, error) {
		return w.changed(`DELETE FROM idempotency_keys WHERE rowid IN (SELECT rowid FROM idempotency_keys AS k WHERE created_at < ?
			AND NOT EXISTS (SELECT 1 FROM jobs WHERE id = k.resource_id)
			AND NOT EXISTS (SELECT 1 FROM discussions WHERE id = k.resource_id)
			AND NOT EXISTS (SELECT 1 FROM grants WHERE id = k.resource_id) LIMIT ?)`, cut, pruneBatch)
	})
	if err != nil {
		return err
	}

	// Events go strictly from the front, even if the clock once went back, so that one
	// number describes everything that is gone.
	cut = now.Add(-keep.Events).UnixMilli()
	err = batches("events", func(w writer) (int64, error) {
		var last int64
		err := w.tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq), 0) FROM (SELECT seq FROM events
			WHERE seq < COALESCE((SELECT MIN(seq) FROM events WHERE occurred_at >= ?), 9223372036854775807) ORDER BY seq LIMIT ?)`, cut, pruneBatch).Scan(&last)
		if err != nil || last == 0 {
			return 0, err
		}
		n, err := w.changed(`DELETE FROM events WHERE seq <= ?`, last)
		if err != nil {
			return 0, err
		}
		return n, w.raise("events_pruned_through", last)
	})
	if err != nil {
		return err
	}
	err = batches("dashboard_changes", func(w writer) (int64, error) { return w.pruneArranged(cut) })
	if err != nil || len(removed) == 0 {
		return err
	}
	return j.pruned(ctx, now, removed)
}

// raise stores a high-water mark that never goes down.
func (w writer) raise(key string, value int64) error {
	return w.exec(`INSERT INTO station_meta (key, value) VALUES (?, ?)
		ON CONFLICT DO UPDATE SET value = excluded.value WHERE CAST(excluded.value AS INTEGER) > CAST(value AS INTEGER)`, key, itoa(value))
}
