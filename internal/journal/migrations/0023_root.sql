-- How root is proven over the network. No secret is here: a key is its public half, and a code its hash.
CREATE TABLE IF NOT EXISTS root_keys (
  id TEXT PRIMARY KEY,
  client_id TEXT NOT NULL REFERENCES clients (id),
  name TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('passkey', 'device_key')),
  address TEXT NOT NULL,
  data BLOB NOT NULL,
  added_at INTEGER NOT NULL
) STRICT;
-- A code is gone once somebody used it.
CREATE TABLE IF NOT EXISTS root_recovery_codes (hash BLOB PRIMARY KEY) STRICT;
