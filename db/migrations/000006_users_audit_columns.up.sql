ALTER TABLE master.users
    ADD COLUMN IF NOT EXISTS created_by BIGINT REFERENCES master.users (id),
    ADD COLUMN IF NOT EXISTS updated_by BIGINT REFERENCES master.users (id),
    ADD COLUMN IF NOT EXISTS deleted_by BIGINT REFERENCES master.users (id);

CREATE INDEX IF NOT EXISTS idx_users_created_by
    ON master.users (created_by);

CREATE INDEX IF NOT EXISTS idx_users_updated_by
    ON master.users (updated_by);

CREATE INDEX IF NOT EXISTS idx_users_deleted_by
    ON master.users (deleted_by);
