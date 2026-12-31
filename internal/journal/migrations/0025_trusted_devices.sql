-- The logins whose device answers without a tap, as far as its own person allows that. It ends with the login.
CREATE TABLE IF NOT EXISTS trusted_devices (
  client_id TEXT PRIMARY KEY REFERENCES clients (id),
  trusted_at INTEGER NOT NULL
) STRICT;
