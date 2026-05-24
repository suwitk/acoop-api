ALTER TABLE master.users
    DROP COLUMN IF EXISTS name,
    DROP COLUMN IF EXISTS password;
