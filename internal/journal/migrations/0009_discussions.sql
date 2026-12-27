-- What people asked their model, and what it said. This is no evidence: nothing refers to it,
-- and it goes by itself after a while or on request. The body holds the questions, the
-- answers and what the station gave the model.
CREATE TABLE IF NOT EXISTS discussions (
    id             TEXT PRIMARY KEY,
    client_id      TEXT NOT NULL,
    connection     TEXT NOT NULL,
    observation_id TEXT NOT NULL, -- Empty if it did not begin with a record.
    first_question TEXT NOT NULL,
    questions      INTEGER NOT NULL,
    state          TEXT NOT NULL,
    created_at     INTEGER NOT NULL,
    updated_at     INTEGER NOT NULL,
    body_json      TEXT NOT NULL
) STRICT;
CREATE INDEX IF NOT EXISTS discussions_updated ON discussions (updated_at);
