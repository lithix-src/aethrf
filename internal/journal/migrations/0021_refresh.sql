-- A job that is a step of a refresh names it. Such a job gives way to every other one.
ALTER TABLE jobs ADD COLUMN refresh_id TEXT;
-- For the newest looks with one recipe, without reading everything between them.
CREATE INDEX IF NOT EXISTS observations_by_recipe ON observations (profile_id, started_at, seq);
