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

// partSize is how much sound one row holds.
const partSize = 1 << 20

// Recording is stored sound, without the sound itself.
type Recording struct {
	ID          string
	FrequencyHz int64
	StartedAt   int64
	RateHz      int
	Bytes       int64
	Reception   evidence.Reception
	Expired     bool
}

func (w writer) recording(observationID string, r evidence.Recording) error {
	id := newID("rec")
	err := w.exec(`INSERT INTO recordings (id, observation_id, frequency_hz, started_at, rate_hz, bytes, heard, snr_db, stereo_pilot, state)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'available')`,
		id, observationID, r.FrequencyHz, r.StartedAt.UnixMilli(), r.RateHz, len(r.PCM), r.Reception.Heard, r.Reception.SNRDB, r.Reception.StereoPilot)
	for part := 0; err == nil && part*partSize < len(r.PCM); part++ {
		err = w.exec(`INSERT INTO recording_audio (recording_id, part, data) VALUES (?, ?, ?)`,
			id, part, r.PCM[part*partSize:min(len(r.PCM), (part+1)*partSize)])
	}
	return err
}

const recordingColumns = `id, frequency_hz, started_at, rate_hz, bytes, heard, snr_db, stereo_pilot, state = 'expired'`

func (r *Recording) scan(row interface{ Scan(...any) error }, first ...any) error {
	return row.Scan(append(first, &r.ID, &r.FrequencyHz, &r.StartedAt, &r.RateHz, &r.Bytes,
		&r.Reception.Heard, &r.Reception.SNRDB, &r.Reception.StereoPilot, &r.Expired)...)
}

// Sound opens a recording. The reader is valid while ctx is.
func (r *Reader) Sound(ctx context.Context, id string) (Recording, io.ReadSeeker, error) {
	var rec Recording
	if err := rec.scan(r.db.QueryRowContext(ctx, `SELECT `+recordingColumns+` FROM recordings WHERE id = ?`, id)); err != nil {
		return rec, nil, missing(err)
	}
	if rec.Expired {
		return rec, nil, ErrAudioExpired
	}
	return rec, io.NewSectionReader(&sound{r: r, ctx: ctx, id: id, part: -1}, 0, rec.Bytes), nil
}

// sound reads parts as they are needed, and remembers the last one.
type sound struct {
	r    *Reader
	ctx  context.Context
	id   string
	part int64
	data []byte
}

// ReadAt implements io.ReaderAt, for one reader at a time.
func (s *sound) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		at := off + int64(n)
		if part := at / partSize; part != s.part {
			var data []byte
			err := s.r.db.QueryRowContext(s.ctx, `SELECT data FROM recording_audio WHERE recording_id = ? AND part = ?`, s.id, part).Scan(&data)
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

// PruneAudio removes sound that is too old, and then the oldest until the rest fits.
func (j *Journal) PruneAudio(ctx context.Context, now time.Time, keep config.Retention) error {
	n, err := j.pruneAudio(ctx, now, keep)
	if err != nil || n == 0 {
		return err
	}
	return j.pruned(ctx, now, map[string]any{"recordings": n})
}

func (j *Journal) pruneAudio(ctx context.Context, now time.Time, keep config.Retention) (int64, error) {
	var total int64
	err := j.write(ctx, now, func(w writer) error {
		// A running total from the newest one back says which ones still fit.
		ids, _, err := list(ctx, w.tx, `SELECT id FROM (SELECT id, started_at, SUM(bytes) OVER (ORDER BY started_at DESC, seq DESC) AS upto
				FROM recordings WHERE state = 'available')
			WHERE upto > ? OR started_at < ? LIMIT ?`,
			[]any{keep.AudioMaxBytes, now.Add(-keep.Audio).UnixMilli()}, 1_000_000,
			func(rows *sql.Rows) (id string, err error) { return id, rows.Scan(&id) })
		if err != nil || len(ids) == 0 {
			return err
		}
		raw, err := json.Marshal(ids)
		if err != nil {
			return err
		}
		if err := w.exec(`DELETE FROM recording_audio WHERE recording_id IN (SELECT value FROM json_each(?))`, string(raw)); err != nil {
			return err
		}
		total, err = w.changed(`UPDATE recordings SET state = 'expired' WHERE id IN (SELECT value FROM json_each(?))`, string(raw))
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("remove sound: %w", err)
	}
	return total, nil
}

// pruned records what retention removed and gives the space back.
func (j *Journal) pruned(ctx context.Context, now time.Time, removed map[string]any) error {
	if err := j.write(ctx, now, func(w writer) error { return w.event("retention.pruned", ref{}, removed) }); err != nil {
		return err
	}
	_, err := j.db.ExecContext(ctx, `PRAGMA incremental_vacuum`)
	return err
}
