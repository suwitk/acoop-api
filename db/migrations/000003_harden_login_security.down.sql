ALTER TABLE auth.user_sessions
    DROP COLUMN IF EXISTS last_used_at,
    DROP COLUMN IF EXISTS revoked_reason;

DROP INDEX IF EXISTS master.idx_users_locked_until;

ALTER TABLE master.users
    DROP CONSTRAINT IF EXISTS users_failed_login_attempts_check,
    DROP COLUMN IF EXISTS password_changed_at,
    DROP COLUMN IF EXISTS locked_until,
    DROP COLUMN IF EXISTS failed_login_attempts;
