ALTER TABLE master.users
    ADD COLUMN IF NOT EXISTS failed_login_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS locked_until TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'users_failed_login_attempts_check'
          AND conrelid = 'master.users'::regclass
    ) THEN
        ALTER TABLE master.users
            ADD CONSTRAINT users_failed_login_attempts_check CHECK (failed_login_attempts >= 0);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_users_locked_until
    ON master.users (locked_until)
    WHERE locked_until IS NOT NULL;

ALTER TABLE auth.user_sessions
    ADD COLUMN IF NOT EXISTS revoked_reason TEXT,
    ADD COLUMN IF NOT EXISTS last_used_at TIMESTAMPTZ;
