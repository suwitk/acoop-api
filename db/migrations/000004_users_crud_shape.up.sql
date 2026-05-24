ALTER TABLE master.users
    ADD COLUMN IF NOT EXISTS first_name TEXT,
    ADD COLUMN IF NOT EXISTS last_name TEXT,
    ADD COLUMN IF NOT EXISTS username TEXT,
    ADD COLUMN IF NOT EXISTS phone_number TEXT,
    ADD COLUMN IF NOT EXISTS mobile_phone_number TEXT,
    ADD COLUMN IF NOT EXISTS role_name TEXT,
    ADD COLUMN IF NOT EXISTS position_name TEXT,
    ADD COLUMN IF NOT EXISTS profile_image_url TEXT;

UPDATE master.users
SET
    username = COALESCE(NULLIF(username, ''), NULLIF(name, ''), email),
    first_name = COALESCE(NULLIF(first_name, ''), NULLIF(name, ''), email),
    role_name = COALESCE(NULLIF(role_name, ''), 'user'),
    position_name = COALESCE(NULLIF(position_name, ''), ''),
    updated_at = NOW()
WHERE deleted_at IS NULL;

ALTER TABLE master.users
    ALTER COLUMN username SET NOT NULL,
    ALTER COLUMN email SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username_active
    ON master.users (lower(username))
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_active
    ON master.users (lower(email))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_users_role_name
    ON master.users (role_name)
    WHERE deleted_at IS NULL;
