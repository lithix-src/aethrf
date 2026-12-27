-- What was read can also come from wireless sensors and remotes, together, because one
-- receiver hears both at once. A check cannot be changed, so the column is made anew.

DROP TRIGGER observations_decoded_is_immutable;
DROP INDEX observations_decoded;
ALTER TABLE observations ADD COLUMN decoded_from TEXT CHECK (decoded_from IN ('aircraft', 'ships', 'devices'));
UPDATE observations SET decoded_from = decoded_kind WHERE decoded_kind IS NOT NULL;
ALTER TABLE observations DROP COLUMN decoded_kind;
ALTER TABLE observations RENAME COLUMN decoded_from TO decoded_kind;

CREATE INDEX observations_decoded ON observations (decoded_kind, started_at, seq) WHERE decoded_kind IS NOT NULL;

CREATE TRIGGER observations_decoded_is_immutable
BEFORE UPDATE OF decoded_kind, decoded_messages, decoded_count, decoded_once ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;

-- Remotes that an owner registered as their own. This is the only place where a code is kept.
CREATE TABLE IF NOT EXISTS registered_devices (
    id            TEXT PRIMARY KEY,
    name          TEXT NOT NULL,
    kind          TEXT NOT NULL,
    model         TEXT NOT NULL,
    code_type     TEXT NOT NULL CHECK (code_type IN ('fixed', 'rolling', 'unknown')),
    code_key      TEXT NOT NULL UNIQUE, -- What the remote is recognized by.
    code          TEXT CHECK (json_valid(code)), -- NULL for a code that changes with every press.
    registered_at INTEGER NOT NULL
) STRICT;
