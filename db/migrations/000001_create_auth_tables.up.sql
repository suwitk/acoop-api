CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE SCHEMA IF NOT EXISTS master;
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE master.users (
    id BIGSERIAL PRIMARY KEY,
    name TEXT,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password TEXT,
    password_hash TEXT NOT NULL,
    display_name VARCHAR(150),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT users_username_min_length CHECK (char_length(username) >= 3),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email)),
    CONSTRAINT users_status_check CHECK (status IN ('active', 'inactive', 'locked'))
);

CREATE UNIQUE INDEX users_username_unique_idx
    ON master.users (lower(username))
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX users_email_unique_idx
    ON master.users (email)
    WHERE deleted_at IS NULL;

CREATE INDEX users_status_idx
    ON master.users (status)
    WHERE deleted_at IS NULL;

CREATE TABLE auth.user_sessions (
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

CREATE UNIQUE INDEX user_sessions_token_hash_unique_idx
    ON auth.user_sessions (token_hash);

CREATE INDEX user_sessions_user_id_idx
    ON auth.user_sessions (user_id);

CREATE INDEX user_sessions_active_idx
    ON auth.user_sessions (user_id, expires_at)
    WHERE revoked_at IS NULL;
