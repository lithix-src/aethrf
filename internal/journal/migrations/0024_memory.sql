-- What a person asked the local agent to remember, in their words. It is no evidence: nothing
-- refers to it, no event names it, and it stays until they delete it. The holder is a login, or
-- 'owner' for all of those that belong to owners.
CREATE TABLE IF NOT EXISTS notes (
    id         TEXT PRIMARY KEY,
    holder     TEXT NOT NULL,
    text       TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    changed_at INTEGER NOT NULL
) STRICT;
CREATE INDEX IF NOT EXISTS notes_by_holder ON notes (holder, changed_at);
-- For what happened lately, which every question to the local agent begins with.
CREATE INDEX IF NOT EXISTS events_by_type ON events (type, occurred_at);
