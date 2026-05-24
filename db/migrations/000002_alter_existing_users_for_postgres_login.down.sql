DROP TABLE IF EXISTS auth.user_sessions;

DROP INDEX IF EXISTS master.idx_users_status;

ALTER TABLE master.users
    DROP CONSTRAINT IF EXISTS users_status_check,
    DROP COLUMN IF EXISTS last_login_at,
    DROP COLUMN IF EXISTS status,
    DROP COLUMN IF EXISTS password_hash;
