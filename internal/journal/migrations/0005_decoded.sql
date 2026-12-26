-- What decoders read, such as which aircraft sent messages.

-- NULL unless the observation was made to read messages. Zero means that none came.
ALTER TABLE observations ADD COLUMN decoded_kind TEXT CHECK (decoded_kind IN ('aircraft'));
ALTER TABLE observations ADD COLUMN decoded_messages INTEGER;
ALTER TABLE observations ADD COLUMN decoded_count INTEGER;
ALTER TABLE observations ADD COLUMN decoded_once INTEGER;
CREATE INDEX observations_decoded ON observations (decoded_kind, started_at, seq) WHERE decoded_kind IS NOT NULL;

CREATE TRIGGER observations_decoded_is_immutable
BEFORE UPDATE OF decoded_kind, decoded_messages, decoded_count, decoded_once ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;

-- One row for each sender, in the form in which the API shows it. The mode is that of its
-- observation, which a trigger holds to the journal's.
CREATE TABLE decoded_items (
    observation_seq INTEGER NOT NULL REFERENCES observations (seq) ON DELETE CASCADE,
    place           INTEGER NOT NULL,
    data            TEXT NOT NULL CHECK (json_valid(data)),
    PRIMARY KEY (observation_seq, place)
) STRICT, WITHOUT ROWID;

CREATE TRIGGER decoded_items_are_immutable
BEFORE UPDATE ON decoded_items
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;
