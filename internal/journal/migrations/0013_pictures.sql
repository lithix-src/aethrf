-- Pictures that came by radio. They go with their record.
CREATE TABLE IF NOT EXISTS pictures (
    seq            INTEGER PRIMARY KEY,
    id             TEXT NOT NULL UNIQUE,
    observation_id TEXT NOT NULL REFERENCES observations (id) ON DELETE CASCADE,
    number         INTEGER NOT NULL,
    frequency_hz   INTEGER NOT NULL,
    mode           TEXT NOT NULL,
    width          INTEGER NOT NULL,
    height         INTEGER NOT NULL,
    started_at     INTEGER NOT NULL,
    duration_ms    INTEGER NOT NULL CHECK (duration_ms > 0),
    lines_received INTEGER NOT NULL,
    start_missed   INTEGER NOT NULL CHECK (start_missed IN (0, 1)),
    data           BLOB NOT NULL CHECK (length(data) > 0)
) STRICT;
CREATE INDEX IF NOT EXISTS pictures_by_observation ON pictures (observation_id);

CREATE TRIGGER IF NOT EXISTS pictures_are_immutable
BEFORE UPDATE ON pictures
BEGIN SELECT RAISE(ABORT, 'pictures are immutable'); END;
