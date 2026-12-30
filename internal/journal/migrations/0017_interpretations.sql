-- What people and agents made of a record. It is no evidence: no other table refers to it, and it
-- goes when its record goes. The origin tells whether the same was kept before.
CREATE TABLE IF NOT EXISTS interpretations (
    id              TEXT PRIMARY KEY,
    observation_id  TEXT NOT NULL REFERENCES observations (id) ON DELETE CASCADE,
    origin          TEXT NOT NULL,
    author          TEXT NOT NULL,
    created_at      INTEGER NOT NULL,
    body_json       TEXT NOT NULL,
    follow_ups_json TEXT NOT NULL,
    client_id       TEXT NOT NULL,
    grant_id        TEXT,
    agent_id        TEXT,
    team_id         TEXT,
    run_id          TEXT,
    UNIQUE (observation_id, origin)
) STRICT;
-- What recommended a job, and how many jobs in a row led to it.
ALTER TABLE jobs ADD COLUMN interpretation_id TEXT;
ALTER TABLE jobs ADD COLUMN follow_up_depth INTEGER NOT NULL DEFAULT 0;
UPDATE jobs SET follow_up_depth = 1 WHERE parent_job_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS jobs_interpretation ON jobs (interpretation_id) WHERE interpretation_id IS NOT NULL;
