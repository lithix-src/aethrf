-- What an FM station said about itself in text while someone listened to it. NULL means that
-- nobody looked for any, and zero groups that none came.
ALTER TABLE observations ADD COLUMN station_text TEXT CHECK (station_text IS NULL OR json_valid(station_text));

CREATE TRIGGER IF NOT EXISTS observations_station_text_is_immutable
BEFORE UPDATE OF station_text ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;
