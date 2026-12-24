-- Times are Unix milliseconds, UTC. The mode in station_meta is written once, when the
-- journal is created, and the triggers below hold every row to it.

CREATE TABLE station_meta (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
) STRICT;

CREATE TRIGGER station_meta_identity_is_immutable
BEFORE UPDATE ON station_meta WHEN OLD.key IN ('mode', 'journal_id')
BEGIN SELECT RAISE(ABORT, 'journal identity is immutable'); END;

-- One row per run of the daemon. last_seen_at is the proof of life that survives a crash.
CREATE TABLE station_sessions (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    started_at   INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    ended_at     INTEGER,
    end_reason   TEXT,
    version      TEXT NOT NULL
) STRICT;

CREATE TABLE duties (
    id               TEXT PRIMARY KEY,
    profile_id       TEXT NOT NULL,
    cadence_ms       INTEGER NOT NULL CHECK (cadence_ms > 0),
    source           TEXT NOT NULL CHECK (source IN ('config', 'api')),
    state            TEXT NOT NULL CHECK (state IN ('active', 'retired')),
    next_due_at      INTEGER NOT NULL,
    last_observed_at INTEGER
) STRICT;

-- The states cover the whole contract. WP1 uses running, succeeded, failed, interrupted.
CREATE TABLE jobs (
    seq            INTEGER PRIMARY KEY,
    id             TEXT NOT NULL UNIQUE,
    kind           TEXT NOT NULL CHECK (kind IN ('standing_duty', 'commissioned')),
    state          TEXT NOT NULL CHECK (state IN ('queued', 'running', 'stopping', 'succeeded',
                       'failed', 'cancelled', 'expired', 'interrupted', 'declined')),
    duty_id        TEXT,
    profile_id     TEXT NOT NULL,
    requested_at   INTEGER NOT NULL,
    scheduled_for  INTEGER,
    started_at     INTEGER,
    ended_at       INTEGER,
    reason         TEXT,
    detail         TEXT,
    observation_id TEXT
) STRICT;
CREATE INDEX jobs_by_time ON jobs (requested_at, seq);
CREATE INDEX jobs_live ON jobs (state) WHERE state IN ('queued', 'running', 'stopping');

CREATE TABLE observations (
    seq              INTEGER PRIMARY KEY,
    id               TEXT NOT NULL UNIQUE,
    job_id           TEXT NOT NULL UNIQUE,
    duty_id          TEXT,
    station_id       TEXT NOT NULL,
    hardware_serial  TEXT NOT NULL CHECK (hardware_serial <> ''),
    mode             TEXT NOT NULL,
    profile_id       TEXT NOT NULL,
    profile_json     TEXT NOT NULL,
    lna_gain_db      INTEGER NOT NULL,
    vga_gain_db      INTEGER NOT NULL,
    amp_enabled      INTEGER NOT NULL,
    bias_tee_enabled INTEGER NOT NULL,
    config_source    TEXT NOT NULL CHECK (config_source IN ('profile_default', 'manual_override')),
    started_at       INTEGER NOT NULL,
    ended_at         INTEGER NOT NULL CHECK (ended_at >= started_at),
    recorded_at      INTEGER NOT NULL,
    peak_db          REAL,
    peak_hz          INTEGER,
    median_db        REAL,
    spectrum_state   TEXT NOT NULL CHECK (spectrum_state IN ('available', 'expired', 'none'))
) STRICT;
CREATE INDEX observations_by_time ON observations (started_at, seq);
CREATE INDEX observations_by_end ON observations (ended_at);

CREATE TRIGGER observations_match_the_journal_mode
BEFORE INSERT ON observations
WHEN NEW.mode <> (SELECT value FROM station_meta WHERE key = 'mode')
BEGIN SELECT RAISE(ABORT, 'observation mode differs from the journal mode'); END;

-- Only spectrum_state may change, when retention removes the spectrum.
CREATE TRIGGER observations_are_immutable
BEFORE UPDATE OF seq, id, job_id, duty_id, station_id, hardware_serial, mode, profile_id,
    profile_json, lna_gain_db, vga_gain_db, amp_enabled, bias_tee_enabled, config_source,
    started_at, ended_at, recorded_at, peak_db, peak_hz, median_db ON observations
BEGIN SELECT RAISE(ABORT, 'observations are immutable'); END;

CREATE TABLE observation_spectra (
    observation_id TEXT PRIMARY KEY REFERENCES observations (id) ON DELETE CASCADE,
    start_hz       INTEGER NOT NULL,
    bin_width_hz   REAL NOT NULL CHECK (bin_width_hz > 0),
    encoding       TEXT NOT NULL,
    offset_db      REAL NOT NULL,
    scale_db       REAL NOT NULL CHECK (scale_db > 0),
    data           BLOB NOT NULL CHECK (length(data) > 0)
) STRICT;

CREATE TRIGGER observation_spectra_are_immutable
BEFORE UPDATE ON observation_spectra
BEGIN SELECT RAISE(ABORT, 'spectra are immutable'); END;

-- What was observed or known to be missing. ended_at is NULL while it is still going on.
-- idle and no_record are derived from what is absent here, never stored.
CREATE TABLE coverage_intervals (
    id             INTEGER PRIMARY KEY,
    state          TEXT NOT NULL CHECK (state IN ('observed', 'simulation', 'hardware_fault',
                       'receiver_unavailable', 'station_offline')),
    reason         TEXT,
    detail         TEXT,
    duty_id        TEXT,
    observation_id TEXT,
    started_at     INTEGER NOT NULL,
    ended_at       INTEGER CHECK (ended_at IS NULL OR ended_at >= started_at)
) STRICT;
CREATE INDEX coverage_by_end ON coverage_intervals (ended_at, started_at);

CREATE TRIGGER coverage_matches_the_journal_mode
BEFORE INSERT ON coverage_intervals
WHEN NEW.state = CASE (SELECT value FROM station_meta WHERE key = 'mode')
    WHEN 'simulation' THEN 'observed' ELSE 'simulation' END
BEGIN SELECT RAISE(ABORT, 'coverage state differs from the journal mode'); END;

-- AUTOINCREMENT: a sequence number is never reused, so a cursor always means one event.
CREATE TABLE events (
    seq            INTEGER PRIMARY KEY AUTOINCREMENT,
    type           TEXT NOT NULL,
    occurred_at    INTEGER NOT NULL,
    job_id         TEXT,
    observation_id TEXT,
    duty_id        TEXT,
    data           TEXT NOT NULL
) STRICT;

CREATE TRIGGER events_are_immutable
BEFORE UPDATE ON events
BEGIN SELECT RAISE(ABORT, 'events are immutable'); END;
