-- Television: what a channel sent, and what was recorded of it.

-- As the API shows it. NULL means that nobody looked for television.
ALTER TABLE observations ADD COLUMN television TEXT;

CREATE TRIGGER IF NOT EXISTS observations_television_is_immutable
BEFORE UPDATE OF television ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;

CREATE TABLE IF NOT EXISTS videos (
    seq            INTEGER PRIMARY KEY,
    id             TEXT NOT NULL UNIQUE,
    observation_id TEXT NOT NULL REFERENCES observations (id) ON DELETE CASCADE,
    frequency_hz   INTEGER NOT NULL,
    program        INTEGER NOT NULL,
    started_at     INTEGER NOT NULL,
    duration_ms    INTEGER NOT NULL CHECK (duration_ms > 0),
    width          INTEGER NOT NULL,
    height         INTEGER NOT NULL,
    media_type     TEXT NOT NULL,
    bytes          INTEGER NOT NULL CHECK (bytes > 0),
    state          TEXT NOT NULL CHECK (state IN ('available', 'expired'))
) STRICT;
CREATE INDEX IF NOT EXISTS videos_by_observation ON videos (observation_id);
CREATE INDEX IF NOT EXISTS videos_kept ON videos (started_at, seq) WHERE state = 'available';

CREATE TRIGGER IF NOT EXISTS videos_are_immutable
BEFORE UPDATE OF seq, id, observation_id, frequency_hz, program, started_at, duration_ms, width, height, media_type, bytes ON videos
BEGIN SELECT RAISE(ABORT, 'videos are immutable'); END;

-- One MP4 file, in parts, so that a player can jump without reading it all.
CREATE TABLE IF NOT EXISTS video_parts (
    video_id TEXT NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    part     INTEGER NOT NULL,
    data     BLOB NOT NULL CHECK (length(data) > 0),
    PRIMARY KEY (video_id, part)
) STRICT;

CREATE TRIGGER IF NOT EXISTS video_parts_are_immutable
BEFORE UPDATE ON video_parts
BEGIN SELECT RAISE(ABORT, 'videos are immutable'); END;
