DROP INDEX IF EXISTS master.idx_users_deleted_by;
DROP INDEX IF EXISTS master.idx_users_updated_by;
DROP INDEX IF EXISTS master.idx_users_created_by;

ALTER TABLE master.users
    DROP COLUMN IF EXISTS deleted_by,
    DROP COLUMN IF EXISTS updated_by,
    DROP COLUMN IF EXISTS created_by;
