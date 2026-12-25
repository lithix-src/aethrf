-- Sound, live sessions, and the signals in each spectrum.

-- live is a session that ran until someone ended it.
ALTER TABLE observations ADD COLUMN capture TEXT NOT NULL DEFAULT 'scan' CHECK (capture IN ('scan', 'live'));
ALTER TABLE observations ADD COLUMN averaged_sweeps INTEGER;
-- NULL means that the receiver could not tell.
ALTER TABLE observations ADD COLUMN dropouts INTEGER;
-- 1 once the spectrum was searched for signals. A spectrum that expired first stays 0.
ALTER TABLE observations ADD COLUMN examined INTEGER NOT NULL DEFAULT 0;
CREATE INDEX observations_unexamined ON observations (seq) WHERE examined = 0 AND spectrum_state = 'available';

CREATE TRIGGER observations_capture_is_immutable
BEFORE UPDATE OF capture, averaged_sweeps, dropouts ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;

-- What was measured. What it probably is follows from the frequency, and is not stored.
CREATE TABLE signals (
    observation_seq INTEGER NOT NULL REFERENCES observations (seq) ON DELETE CASCADE,
    hz              INTEGER NOT NULL,
    level_db        REAL NOT NULL,
    above_db        REAL NOT NULL,
    PRIMARY KEY (observation_seq, hz)
) STRICT, WITHOUT ROWID;

-- Sound from public broadcasts. The mode is that of its observation, which a trigger holds
-- to the journal's.
CREATE TABLE recordings (
    seq            INTEGER PRIMARY KEY,
    id             TEXT NOT NULL UNIQUE,
    observation_id TEXT NOT NULL REFERENCES observations (id) ON DELETE CASCADE,
    frequency_hz   INTEGER NOT NULL,
    started_at     INTEGER NOT NULL,
    rate_hz        INTEGER NOT NULL CHECK (rate_hz > 0),
    bytes          INTEGER NOT NULL CHECK (bytes > 0),
    heard          INTEGER NOT NULL,
    snr_db         REAL NOT NULL,
    stereo_pilot   INTEGER NOT NULL,
    state          TEXT NOT NULL CHECK (state IN ('available', 'expired'))
) STRICT;
CREATE INDEX recordings_by_observation ON recordings (observation_id);
CREATE INDEX recordings_kept ON recordings (started_at, seq) WHERE state = 'available';

CREATE TRIGGER recordings_are_immutable
BEFORE UPDATE OF seq, id, observation_id, frequency_hz, started_at, rate_hz, bytes, heard, snr_db, stereo_pilot ON recordings
BEGIN SELECT RAISE(ABORT, 'recordings are immutable'); END;

-- 16-bit little-endian mono, in parts, so that a player can jump without reading it all.
CREATE TABLE recording_audio (
    recording_id TEXT NOT NULL REFERENCES recordings (id) ON DELETE CASCADE,
    part         INTEGER NOT NULL,
    data         BLOB NOT NULL CHECK (length(data) > 0),
    PRIMARY KEY (recording_id, part)
) STRICT;

CREATE TRIGGER recording_audio_is_immutable
BEFORE UPDATE ON recording_audio
BEGIN SELECT RAISE(ABORT, 'recordings are immutable'); END;
