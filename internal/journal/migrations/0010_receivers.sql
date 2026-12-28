-- Several radios. main is the station's first one: it needs no row here, and everything from
-- before belongs to it.

-- One row for each time that a radio was part of the station. An ID stands for one kind and
-- serial for good, which the station checks before it writes.
CREATE TABLE IF NOT EXISTS receivers (
    seq          INTEGER PRIMARY KEY,
    id           TEXT NOT NULL CHECK (id <> 'main'),
    kind         TEXT NOT NULL,
    serial       TEXT NOT NULL,
    name         TEXT NOT NULL,
    antenna_json TEXT NOT NULL CHECK (json_valid(antenna_json)),
    added_at     INTEGER NOT NULL,
    removed_at   INTEGER
) STRICT;
CREATE UNIQUE INDEX IF NOT EXISTS receivers_in_use ON receivers (id) WHERE removed_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS receivers_once ON receivers (kind, serial) WHERE removed_at IS NULL;

-- NULL while any radio may do the job.
ALTER TABLE jobs ADD COLUMN receiver_id TEXT;
UPDATE jobs SET receiver_id = 'main' WHERE started_at IS NOT NULL AND receiver_id IS NULL;

-- NULL unless someone chose a radio.
ALTER TABLE duties ADD COLUMN receiver_id TEXT;

ALTER TABLE observations ADD COLUMN receiver_id TEXT NOT NULL DEFAULT 'main';
ALTER TABLE observations ADD COLUMN receiver_kind TEXT NOT NULL DEFAULT 'hackrf';
CREATE INDEX IF NOT EXISTS observations_by_receiver ON observations (receiver_id, started_at, seq);
CREATE TRIGGER IF NOT EXISTS observations_receiver_is_immutable
BEFORE UPDATE OF receiver_id, receiver_kind ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;

-- NULL if it is about the whole station.
ALTER TABLE coverage_intervals ADD COLUMN receiver_id TEXT;
UPDATE coverage_intervals SET receiver_id = 'main' WHERE state <> 'station_offline' AND receiver_id IS NULL;
