package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/lithix-src/aetherrf/internal/config"
	"github.com/lithix-src/aetherrf/internal/evidence"
)

// ErrAudioExpired means retention removed the sound but kept the record of it.
var ErrAudioExpired = errors.New("the sound was removed by retention")

// ErrAudioDeleted means that an owner deleted the sound. The record of it is kept.
var ErrAudioDeleted = errors.New("an owner deleted the sound")

// partSize is how much sound or video one row holds.
const partSize = 1 << 20

// Recording is stored sound, without the sound itself.
type Recording struct {
	ID          string
	FrequencyHz int64
	StartedAt   int64
	RateHz      int
	Bytes       int64
	Reception   evidence.Reception
	Expired     bool // Its sound is gone.
	Deleted     bool // An owner did it, and not retention.
}

func (w writer) recording(observationID string, r evidence.Recording) error {
	id := newID("rec")
	err := w.exec(`INSERT INTO recordings (id, observation_id, frequency_hz, started_at, rate_hz, bytes, heard, snr_db, stereo_pilot, state)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'available')`,
		id, observationID, r.FrequencyHz, r.StartedAt.UnixMilli(), r.RateHz, len(r.PCM), r.Reception.Heard, r.Reception.SNRDB, r.Reception.StereoPilot)
	if err != nil {
		return err
	}
	return w.store(soundTables, id, r.PCM)
}

func (w writer) store(of medium, id string, data []byte) error {
	for part := 0; part*partSize < len(data); part++ {
		err := w.exec(`INSERT INTO `+of.parts+` (`+of.key+`, part, data) VALUES (?, ?, ?)`, id, part, data[part*partSize:min(len(data), (part+1)*partSize)])
		if err != nil {
			return err
		}
	}
	return nil
}

const recordingColumns = `id, frequency_hz, started_at, rate_hz, bytes, heard, snr_db, stereo_pilot, state = 'expired', deleted_at IS NOT NULL`

func (r *Recording) scan(row interface{ Scan(...any) error }, first ...any) error {
	return row.Scan(append(first, &r.ID, &r.FrequencyHz, &r.StartedAt, &r.RateHz, &r.Bytes,
		&r.Reception.Heard, &r.Reception.SNRDB, &r.Reception.StereoPilot, &r.Expired, &r.Deleted)...)
}

// Sound opens a recording. The reader is valid while ctx is.
func (r *Reader) Sound(ctx context.Context, id string) (Recording, io.ReadSeeker, error) {
	var rec Recording
	if err := rec.scan(r.db.QueryRowContext(ctx, `SELECT `+recordingColumns+` FROM recordings WHERE id = ?`, id)); err != nil {
		return rec, nil, missing(err)
	}
	if rec.Deleted {
		return rec, nil, ErrAudioDeleted
	}
	if rec.Expired {
		return rec, nil, ErrAudioExpired
	}
	return rec, io.NewSectionReader(&stored{r: r, ctx: ctx, id: id, of: soundTables, part: -1}, 0, rec.Bytes), nil
}

// stored reads parts as they are needed, and remembers the last one.
type stored struct {
	r    *Reader
	ctx  context.Context
	id   string
	of   medium
	part int64
	data []byte
}

// ReadAt implements io.ReaderAt, for one reader at a time.
func (s *stored) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		at := off + int64(n)
		if part := at / partSize; part != s.part {
			var data []byte
			err := s.r.db.QueryRowContext(s.ctx, `SELECT data FROM `+s.of.parts+` WHERE `+s.of.key+` = ? AND part = ?`, s.id, part).Scan(&data)
			if errors.Is(err, sql.ErrNoRows) {
				return n, io.EOF // Or retention was faster than the listener.
			} else if err != nil {
				return n, err
			}
			s.part, s.data = part, data
		}
		got := copy(p[n:], s.data[min(at%partSize, int64(len(s.data))):])
		if got == 0 {
			return n, io.EOF
		}
		n += got
	}
	return n, nil
}

// attachRecordings adds what was recorded to a page of observations.
func (r *Reader) attachRecordings(ctx context.Context, byID map[string]*Observation, ids []string) error {
	rows, err := r.db.QueryContext(ctx, `SELECT observation_id, `+recordingColumns+` FROM recordings
		WHERE observation_id IN (SELECT value FROM json_each(?)) ORDER BY seq`, marshal(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var rec Recording
		if err := rec.scan(rows, &id); err != nil {
			return err
		}
		byID[id].Recordings = append(byID[id].Recordings, rec)
	}
	return rows.Err()
}

// PruneMedia removes sound and video that are too old, and then the oldest until the rest fits.
func (j *Journal) PruneMedia(ctx context.Context, now time.Time, keep config.Retention) error {
	removed := map[string]any{}
	if err := j.pruneMedia(ctx, now, keep, removed); err != nil || len(removed) == 0 {
		return err
	}
	return j.pruned(ctx, now, removed)
}

// medium is a kind of recording, and the tables that hold it.
type medium struct{ table, parts, key string }

var (
	soundTables = medium{"recordings", "recording_audio", "recording_id"}
	videoTables = medium{"videos", "video_parts", "video_id"}
)

func (j *Journal) pruneMedia(ctx context.Context, now time.Time, keep config.Retention, removed map[string]any) error {
	for _, one := range []struct {
		medium
		age   time.Duration
		bytes int64
	}{{soundTables, keep.Audio, keep.AudioMaxBytes}, {videoTables, keep.Video, keep.VideoMaxBytes}} {
		n, err := j.pruneMedium(ctx, now, one.medium, one.age, one.bytes)
		if err != nil {
			return fmt.Errorf("remove %s: %w", one.table, err)
		}
		if n > 0 {
			removed[one.table] = n
		}
	}
	return nil
}

func (j *Journal) pruneMedium(ctx context.Context, now time.Time, of medium, age time.Duration, most int64) (total int64, err error) {
	err = j.write(ctx, now, func(w writer) error {
		// A running total from the newest one back says which ones still fit.
		ids, _, err := list(ctx, w.tx, `SELECT id FROM (SELECT id, started_at, SUM(bytes) OVER (ORDER BY started_at DESC, seq DESC) AS upto
				FROM `+of.table+` WHERE state = 'available')
			WHERE upto > ? OR started_at < ? LIMIT ?`,
			[]any{most, now.Add(-age).UnixMilli()}, 1_000_000,
			func(rows *sql.Rows) (id string, err error) { return id, rows.Scan(&id) })
		if err != nil || len(ids) == 0 {
			return err
		}
		raw, err := json.Marshal(ids)
		if err != nil {
			return err
		}
		if err := w.exec(`DELETE FROM `+of.parts+` WHERE `+of.key+` IN (SELECT value FROM json_each(?))`, string(raw)); err != nil {
			return err
		}
		total, err = w.changed(`UPDATE `+of.table+` SET state = 'expired' WHERE id IN (SELECT value FROM json_each(?))`, string(raw))
		return err
	})
	return total, err
}

// pruned records what retention removed and gives the space back.
func (j *Journal) pruned(ctx context.Context, now time.Time, removed map[string]any) error {
	if err := j.write(ctx, now, func(w writer) error { return w.event("retention.pruned", ref{}, removed) }); err != nil {
		return err
	}
	_, err := j.db.ExecContext(ctx, `PRAGMA incremental_vacuum`)
	return err
}
