package journal

import (
	"context"
	"database/sql"
	"slices"

	"github.com/lithix-src/aetherrf/internal/evidence"
)

// Picture is a stored picture, without the picture itself.
type Picture struct {
	ID            string
	Number        int
	FrequencyHz   int64
	Mode          string
	Width, Height int
	StartedAt     int64
	DurationMS    int64
	Received      int // Lines.
	StartMissed   bool
	Bytes         int64
}

const pictureColumns = `id, number, frequency_hz, mode, width, height, started_at, duration_ms, lines_received, start_missed, length(data)`

func (p *Picture) scan(row interface{ Scan(...any) error }, first []any, last ...any) error {
	return row.Scan(slices.Concat(first, []any{&p.ID, &p.Number, &p.FrequencyHz, &p.Mode, &p.Width, &p.Height, &p.StartedAt, &p.DurationMS, &p.Received, &p.StartMissed, &p.Bytes}, last)...)
}

func (w writer) picture(observationID string, p evidence.Picture) error {
	return w.exec(`INSERT INTO pictures (id, observation_id, number, frequency_hz, mode, width, height, started_at, duration_ms, lines_received, start_missed, data)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newID("pic"), observationID, p.Number, p.FrequencyHz, p.Mode, p.Width, p.Height, p.StartedAt.UnixMilli(), int64(p.Seconds*1000), p.Received, p.StartMissed, p.PNG)
}

// Picture returns one with its PNG file.
func (r *Reader) Picture(ctx context.Context, id string) (p Picture, file []byte, err error) {
	err = p.scan(r.db.QueryRowContext(ctx, `SELECT `+pictureColumns+`, data FROM pictures WHERE id = ?`, id), nil, &file)
	return p, file, missing(err)
}

// attachPictures adds those that came to a page of observations.
func (r *Reader) attachPictures(ctx context.Context, byID map[string]*Observation, ids []string) error {
	rows, err := r.db.QueryContext(ctx, `SELECT observation_id, `+pictureColumns+` FROM pictures
		WHERE observation_id IN (SELECT value FROM json_each(?)) ORDER BY seq`, marshal(ids))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var p Picture
		if err := p.scan(rows, []any{&id}); err != nil {
			return err
		}
		byID[id].Pictures = append(byID[id].Pictures, p)
	}
	return rows.Err()
}

// PictureLooks returns the newest record among those that count in which someone looked for
// pictures on a frequency, and the newest one that has any. Either is empty if there is none.
func (r *Reader) PictureLooks(ctx context.Context, frequencyHz int64, since []Since) (newest, full Reading, err error) {
	which, args := counts(since)
	for _, q := range []struct {
		least int
		into  *Reading
	}{{0, &newest}, {1, &full}} {
		found, _, err := list(ctx, r.db, `SELECT id, ended_at, n FROM (SELECT *, (SELECT COUNT(*) FROM pictures WHERE observation_id = observations.id) AS n FROM observations
				WHERE json_extract(profile_json, '$.iss_sstv.frequency_hz') = ? AND `+which+`)
			WHERE n >= ? ORDER BY started_at DESC, seq DESC LIMIT ?`,
			slices.Concat([]any{frequencyHz}, args, []any{q.least}), 1, func(rows *sql.Rows) (one Reading, err error) {
				return one, rows.Scan(&one.ObservationID, &one.At, &one.Count)
			})
		if err != nil {
			return newest, full, err
		}
		if len(found) > 0 {
			*q.into = found[0]
		}
	}
	return newest, full, nil
}
