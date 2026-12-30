package journal

import (
	"context"
	"time"

	"github.com/lithix-src/aetherrf/internal/authority"
)

// DeleteSound deletes recorded sound for good. Its record stays, and says so.
func (j *Journal) DeleteSound(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.deleteMedia(ctx, now, by, soundTables, "audio", id)
}

// DeleteVideo is DeleteSound for television.
func (j *Journal) DeleteVideo(ctx context.Context, now time.Time, by authority.Attribution, id string) error {
	return j.deleteMedia(ctx, now, by, videoTables, "video", id)
}

// deleteMedia does nothing if it is gone already, so that a repeated request does no harm and what
// retention removed is not put down to an owner.
func (j *Journal) deleteMedia(ctx context.Context, now time.Time, by authority.Attribution, of medium, kind, id string) error {
	removed := int64(0)
	err := j.write(ctx, now, func(w writer) error {
		var observation string
		if err := w.tx.QueryRowContext(ctx, `SELECT observation_id FROM `+of.table+` WHERE id = ?`, id).Scan(&observation); err != nil {
			return missing(err)
		}
		var err error
		removed, err = w.changed(`UPDATE `+of.table+` SET state = 'expired', deleted_at = ? WHERE id = ? AND state = 'available'`, w.now, id)
		if err != nil || removed == 0 {
			return err
		}
		if err := w.exec(`DELETE FROM `+of.parts+` WHERE `+of.key+` = ?`, id); err != nil {
			return err
		}
		return w.event("recording.deleted", ref{observation: observation, who: by}, map[string]any{"kind": kind, of.key: id})
	})
	if err != nil || removed == 0 {
		return err
	}
	_, err = j.db.ExecContext(ctx, `PRAGMA incremental_vacuum`)
	return err
}
