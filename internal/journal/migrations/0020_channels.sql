-- The broadcasts that someone wants in the list of channels, whether they arrive or not. They are no
-- evidence, and retention does not remove them.
CREATE TABLE IF NOT EXISTS kept_channels (
    frequency_hz INTEGER PRIMARY KEY,
    name         TEXT    NOT NULL,
    kept_at      INTEGER NOT NULL
) STRICT;
