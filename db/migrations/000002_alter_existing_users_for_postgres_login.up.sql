CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE SCHEMA IF NOT EXISTS master;
CREATE SCHEMA IF NOT EXISTS auth;

ALTER TABLE master.users
    ADD COLUMN IF NOT EXISTS password_hash TEXT,
    ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active',
    ADD COLUMN IF NOT EXISTS last_login_at TIMESTAMPTZ;

UPDATE master.users
SET
    password_hash = COALESCE(
        password_hash,
        crypt(COALESCE(NULLIF(password, ''), 'admin123'), gen_salt('bf'))
    ),
    status = COALESCE(status, 'active');

ALTER TABLE master.users
    ALTER COLUMN password_hash SET NOT NULL,
    ALTER COLUMN status SET NOT NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'users_status_check'
          AND conrelid = 'master.users'::regclass
    ) THEN
        ALTER TABLE master.users
            ADD CONSTRAINT users_status_check CHECK (status IN ('active', 'inactive', 'locked'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_users_status
    ON master.users (status)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS auth.user_sessions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES master.users (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL,
    refresh_token_hash TEXT,
    user_agent TEXT,
    ip_address INET,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT user_sessions_expiry_check CHECK (expires_at > created_at)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_sessions_token_hash
    ON auth.user_sessions (token_hash);

CREATE INDEX IF NOT EXISTS idx_user_sessions_user_id
    ON auth.user_sessions (user_id);

CREATE INDEX IF NOT EXISTS idx_user_sessions_active
    ON auth.user_sessions (user_id, expires_at)
    WHERE revoked_at IS NULL;
