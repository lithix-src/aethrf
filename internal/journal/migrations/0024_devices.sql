-- What a login says about the device that it is on, and what the station asks of it. Neither is evidence.
CREATE TABLE IF NOT EXISTS login_devices (
  client_id TEXT PRIMARY KEY REFERENCES clients (id),
  said TEXT,
  said_at INTEGER,
  asked TEXT,
  asked_at INTEGER
) STRICT;
