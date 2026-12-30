-- Warnings and tests that weather radio sent while someone listened. NULL means that nobody
-- listened for any, and an empty list that none was heard.
ALTER TABLE observations ADD COLUMN alerts TEXT CHECK (alerts IS NULL OR json_valid(alerts));

CREATE TRIGGER IF NOT EXISTS observations_alerts_is_immutable
BEFORE UPDATE OF alerts ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;
