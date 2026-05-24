DROP INDEX IF EXISTS master.idx_users_role_name;
DROP INDEX IF EXISTS master.idx_users_email_active;
DROP INDEX IF EXISTS master.idx_users_username_active;

ALTER TABLE master.users
    DROP COLUMN IF EXISTS profile_image_url,
    DROP COLUMN IF EXISTS position_name,
    DROP COLUMN IF EXISTS role_name,
    DROP COLUMN IF EXISTS mobile_phone_number,
    DROP COLUMN IF EXISTS phone_number,
    DROP COLUMN IF EXISTS username,
    DROP COLUMN IF EXISTS last_name,
    DROP COLUMN IF EXISTS first_name;
