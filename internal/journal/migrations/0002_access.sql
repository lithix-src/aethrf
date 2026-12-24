-- Who may use the station, and on whose behalf work was done. Secrets are stored only
-- as SHA-256 hashes. Scopes and profiles are JSON arrays.

CREATE TABLE clients (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('broker', 'standalone', 'owner')),
    scopes      TEXT NOT NULL,
    profiles    TEXT NOT NULL,
    secret_hash BLOB NOT NULL UNIQUE CHECK (length(secret_hash) = 32),
    enrolled_at INTEGER NOT NULL,
    revoked_at  INTEGER
) STRICT;
CREATE UNIQUE INDEX clients_active_name ON clients (name) WHERE revoked_at IS NULL;

-- client_id is 'owner' for a grant that the owner minted through the local socket.
-- expires_at moves back with the station's clock, so a clock step never lengthens a grant.
CREATE TABLE grants (
    id         TEXT PRIMARY KEY,
    client_id  TEXT NOT NULL,
    agent_id   TEXT NOT NULL,
    team_id    TEXT NOT NULL,
    run_id     TEXT NOT NULL,
    scopes     TEXT NOT NULL,
    profiles   TEXT NOT NULL,
    max_jobs   INTEGER NOT NULL,
    jobs_used  INTEGER NOT NULL DEFAULT 0 CHECK (jobs_used <= max_jobs),
    token_hash BLOB NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    minted_at  INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    revoked_at INTEGER
) STRICT;
CREATE INDEX grants_by_client ON grants (client_id);

-- resource_id is the job or grant that the key created.
CREATE TABLE idempotency_keys (
    principal    TEXT NOT NULL,
    key          TEXT NOT NULL,
    request_hash BLOB NOT NULL,
    resource_id  TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (principal, key)
) STRICT;
CREATE INDEX idempotency_keys_by_time ON idempotency_keys (created_at);

ALTER TABLE jobs ADD COLUMN client_id TEXT;
ALTER TABLE jobs ADD COLUMN grant_id TEXT;
ALTER TABLE jobs ADD COLUMN agent_id TEXT;
ALTER TABLE jobs ADD COLUMN team_id TEXT;
ALTER TABLE jobs ADD COLUMN run_id TEXT;
ALTER TABLE jobs ADD COLUMN parent_job_id TEXT;
ALTER TABLE jobs ADD COLUMN overrides TEXT;
-- waiting_since and start_by order and bound the queue. Like expires_at, they move back
-- with the clock. requested_at does not: it is a record.
ALTER TABLE jobs ADD COLUMN waiting_since INTEGER;
ALTER TABLE jobs ADD COLUMN start_by INTEGER;

-- Copied from the job or grant, because an event may outlive both.
ALTER TABLE events ADD COLUMN client_id TEXT;
ALTER TABLE events ADD COLUMN grant_id TEXT;
ALTER TABLE events ADD COLUMN agent_id TEXT;
ALTER TABLE events ADD COLUMN team_id TEXT;
ALTER TABLE events ADD COLUMN run_id TEXT;
