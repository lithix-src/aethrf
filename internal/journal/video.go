package journal

import (
	"context"
	"errors"
	"io"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// ErrVideoExpired means retention removed the video but kept the record of it.
var ErrVideoExpired = errors.New("the video was removed by retention")

// ErrVideoDeleted means that an owner deleted the video. The record of it is kept.
var ErrVideoDeleted = errors.New("an owner deleted the video")

// Video is stored television, without the video itself.
type Video struct {
	ID            string
	FrequencyHz   int64
	Program       int
	StartedAt     int64
	DurationMS    int64
	Width, Height int
	MediaType     string
	Bytes         int64
	Expired       bool // The video is gone.
	Deleted       bool // An owner did it, and not retention.
}

const videoColumns = `id, frequency_hz, program, started_at, duration_ms, width, height, media_type, bytes, state = 'expired', deleted_at IS NOT NULL`

func (v *Video) scan(row interface{ Scan(...any) error }, first ...any) error {
	return row.Scan(append(first, &v.ID, &v.FrequencyHz, &v.Program, &v.StartedAt, &v.DurationMS, &v.Width, &v.Height, &v.MediaType, &v.Bytes, &v.Expired, &v.Deleted)...)
}

func (w writer) video(observationID string, v evidence.Video) error {
	id := newID("vid")
	err := w.exec(`INSERT INTO videos (id, observation_id, frequency_hz, program, started_at, duration_ms, width, height, media_type, bytes, state)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'available')`,
		id, observationID, v.FrequencyHz, v.Program, v.StartedAt.UnixMilli(), int64(v.Seconds*1000), v.Width, v.Height, v.MediaType, len(v.Data))
	if err != nil {
		return err
	}
	return w.store(videoTables, id, v.Data)
}

// Video opens a recording of television. The reader is valid while ctx is.
func (r *Reader) Video(ctx context.Context, id string) (Video, io.ReadSeeker, error) {
	var v Video
	if err := v.scan(r.db.QueryRowContext(ctx, `SELECT `+videoColumns+` FROM videos WHERE id = ?`, id)); err != nil {
		return v, nil, missing(err)
	}
	if v.Deleted {
		return v, nil, ErrVideoDeleted
	}
	if v.Expired {
		return v, nil, ErrVideoExpired
	}
	return v, io.NewSectionReader(&stored{r: r, ctx: ctx, id: id, of: videoTables, part: -1}, 0, v.Bytes), nil
}

// attachVideos adds what was recorded to a page of observations.
func (r *Reader) attachVideos(ctx context.Context, byID map[string]*Observation, ids []string) error {
	rows, err := r.db.QueryContext(ctx, `SELECT observation_id, `+videoColumns+` FROM videos
		WHERE observation_id IN (SELECT value FROM json_each(?)) ORDER BY seq`, marshal(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var v Video
		if err := v.scan(rows, &id); err != nil {
			return err
		}
		byID[id].Videos = append(byID[id].Videos, v)
	}
	return rows.Err()
}
