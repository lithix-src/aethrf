-- What the first page showed, from when, and who changed it. It is no evidence: nothing else refers
-- to it, and it goes with the events of its time. Rows are only added. The last one says what is
-- shown, and NULL there is the usual page.
CREATE TABLE IF NOT EXISTS dashboard_changes (
    seq       INTEGER PRIMARY KEY AUTOINCREMENT,
    id        TEXT    NOT NULL UNIQUE,
    at        INTEGER NOT NULL,
    action    TEXT    NOT NULL CHECK (action IN ('set', 'back', 'reset')),
    by_whom   TEXT    NOT NULL CHECK (by_whom IN ('owner', 'login', 'agent', 'local_agent')),
    view_id   TEXT,
    -- Only with 'set': what was asked for, and the view to which a step back leads.
    request   TEXT    CHECK ((request IS NOT NULL) = (action = 'set')),
    below     TEXT,
    client_id TEXT,
    grant_id  TEXT,
    agent_id  TEXT,
    team_id   TEXT,
    run_id    TEXT
) STRICT;
CREATE UNIQUE INDEX IF NOT EXISTS dashboard_views ON dashboard_changes (view_id) WHERE action = 'set';
CREATE INDEX IF NOT EXISTS dashboard_at ON dashboard_changes (at);
