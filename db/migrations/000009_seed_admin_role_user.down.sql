DELETE FROM auth.user_sessions
WHERE user_id IN (
    SELECT id
    FROM master.users
    WHERE username = 'usertest'
);

UPDATE master.users
SET deleted_at = NOW(), updated_at = NOW()
WHERE username = 'usertest'
  AND deleted_at IS NULL;

DELETE FROM master.role_menus
WHERE role_id IN (
    SELECT id
    FROM master.role
    WHERE lower(name) = 'admin'
      AND deleted_at IS NULL
);

UPDATE master.role
SET deleted_at = NOW(), updated_at = NOW()
WHERE lower(name) = 'admin'
  AND deleted_at IS NULL;
