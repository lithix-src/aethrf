-- Highlights that someone looked at. The highlights themselves are worked out when they are
-- read, so a review says what it was about in a way that is recognized in other records too.
-- It is apart from the evidence, and goes when its record goes.
CREATE TABLE IF NOT EXISTS reviews (
    observation_id TEXT NOT NULL REFERENCES observations (id) ON DELETE CASCADE,
    highlight_id   TEXT NOT NULL,
    kind           TEXT NOT NULL,
    subject        TEXT NOT NULL,
    frequency_hz   INTEGER NOT NULL, -- 0 if it is not about a frequency.
    note           TEXT NOT NULL,
    reviewed_at    INTEGER NOT NULL,
    PRIMARY KEY (observation_id, highlight_id)
) STRICT;
