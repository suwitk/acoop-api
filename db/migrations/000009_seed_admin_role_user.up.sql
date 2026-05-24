WITH admin_role AS (
    INSERT INTO master.role (name, description, color, status, created_at, updated_at)
    SELECT 'admin', 'ผู้ดูแลระบบที่มีสิทธิ์ใช้งานครบทุกเมนู', '#4f46e5', 'active', NOW(), NOW()
    WHERE NOT EXISTS (
        SELECT 1
        FROM master.role
        WHERE lower(name) = 'admin'
          AND deleted_at IS NULL
    )
    RETURNING id
),
resolved_role AS (
    SELECT id
    FROM admin_role
    UNION ALL
    SELECT id
    FROM master.role
    WHERE lower(name) = 'admin'
      AND deleted_at IS NULL
    LIMIT 1
)
INSERT INTO master.role_menus (
    role_id,
    menu_id,
    can_view,
    can_create,
    can_update,
    can_delete,
    can_export,
    can_approve,
    created_at,
    updated_at
)
SELECT
    resolved_role.id,
    menu.id,
    TRUE,
    TRUE,
    TRUE,
    TRUE,
    TRUE,
    TRUE,
    NOW(),
    NOW()
FROM resolved_role
JOIN master.menu menu
    ON menu.deleted_at IS NULL
ON CONFLICT (role_id, menu_id) DO UPDATE
SET
    can_view = TRUE,
    can_create = TRUE,
    can_update = TRUE,
    can_delete = TRUE,
    can_export = TRUE,
    can_approve = TRUE,
    updated_at = NOW();

INSERT INTO master.users (
    first_name,
    last_name,
    username,
    email,
    phone_number,
    mobile_phone_number,
    role_name,
    position_name,
    profile_image_url,
    password_hash,
    status,
    created_at,
    updated_at,
    failed_login_attempts,
    password_changed_at
)
SELECT
    'User',
    'Test',
    'usertest',
    'usertest@example.com',
    '0000000000',
    '0000000000',
    'admin',
    'admin',
    '',
    crypt('coop123', gen_salt('bf')),
    'active',
    NOW(),
    NOW(),
    0,
    NOW()
WHERE NOT EXISTS (
    SELECT 1
    FROM master.users
    WHERE username = 'usertest'
      AND deleted_at IS NULL
);
