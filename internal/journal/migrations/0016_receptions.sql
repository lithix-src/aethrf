-- Several broadcasts that one radio received at once have the same reception. Everything else has none.
ALTER TABLE jobs ADD COLUMN reception_id TEXT;
ALTER TABLE observations ADD COLUMN reception_id TEXT;
CREATE INDEX IF NOT EXISTS observations_reception ON observations (reception_id) WHERE reception_id IS NOT NULL;
