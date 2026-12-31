-- A login can begin with a code that works once. secret_hash is that of the code until the device has set its own.
ALTER TABLE clients ADD COLUMN code_hash BLOB;
ALTER TABLE clients ADD COLUMN code_until INTEGER;
