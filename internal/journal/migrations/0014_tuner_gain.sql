-- An RTL-SDR has one gain, in tenths of a dB. NULL for radios that have the other gains, which are
-- then 0 in its records and never shown.
ALTER TABLE observations ADD COLUMN tuner_gain_tenths INTEGER;
CREATE TRIGGER IF NOT EXISTS observations_tuner_gain_is_immutable
BEFORE UPDATE OF tuner_gain_tenths ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;
