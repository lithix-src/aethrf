-- What was read can also come from ships, and from sensors and remotes later. A check cannot
-- be changed, so the column is made anew with what it held.

DROP TRIGGER observations_decoded_is_immutable;
DROP INDEX observations_decoded;
ALTER TABLE observations ADD COLUMN decoded_from TEXT CHECK (decoded_from IN ('aircraft', 'ships', 'sensors', 'remotes'));
UPDATE observations SET decoded_from = decoded_kind WHERE decoded_kind IS NOT NULL;
ALTER TABLE observations DROP COLUMN decoded_kind;
ALTER TABLE observations RENAME COLUMN decoded_from TO decoded_kind;

CREATE INDEX observations_decoded ON observations (decoded_kind, started_at, seq) WHERE decoded_kind IS NOT NULL;

CREATE TRIGGER observations_decoded_is_immutable
BEFORE UPDATE OF decoded_kind, decoded_messages, decoded_count, decoded_once ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;
