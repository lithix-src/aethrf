-- When an owner deleted the sound or the video. Its state is then 'expired' too, and NULL means that
-- nobody deleted it: retention did, or it is still there.
ALTER TABLE recordings ADD COLUMN deleted_at INTEGER;
ALTER TABLE videos ADD COLUMN deleted_at INTEGER;
