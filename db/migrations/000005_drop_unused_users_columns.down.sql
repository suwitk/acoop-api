ALTER TABLE master.users
    ADD COLUMN IF NOT EXISTS name TEXT,
    ADD COLUMN IF NOT EXISTS password TEXT;

UPDATE master.users
SET name = COALESCE(NULLIF(name, ''), username)
WHERE deleted_at IS NULL;
