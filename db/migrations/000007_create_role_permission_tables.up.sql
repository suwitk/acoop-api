CREATE TABLE IF NOT EXISTS master.menu (
    id BIGSERIAL PRIMARY KEY,
    parent_id BIGINT REFERENCES master.menu (id),
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    path TEXT,
    icon TEXT,
    menu_type TEXT NOT NULL DEFAULT 'menu',
    permission_key TEXT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT menu_code_not_blank CHECK (btrim(code) <> ''),
    CONSTRAINT menu_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT menu_type_check CHECK (menu_type IN ('menu', 'group', 'permission'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_menu_code_active
    ON master.menu (lower(code))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_menu_parent_id
    ON master.menu (parent_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_menu_sort_order
    ON master.menu (sort_order)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS master.role (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    color TEXT,
    status TEXT NOT NULL DEFAULT 'active',
    created_by BIGINT REFERENCES master.users (id),
    updated_by BIGINT REFERENCES master.users (id),
    deleted_by BIGINT REFERENCES master.users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT role_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT role_status_check CHECK (status IN ('active', 'inactive'))
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_role_name_active
    ON master.role (lower(name))
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_role_status
    ON master.role (status)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS master.role_menus (
    id BIGSERIAL PRIMARY KEY,
    role_id BIGINT NOT NULL REFERENCES master.role (id) ON DELETE CASCADE,
    menu_id BIGINT NOT NULL REFERENCES master.menu (id),
    can_view BOOLEAN NOT NULL DEFAULT TRUE,
    can_create BOOLEAN NOT NULL DEFAULT FALSE,
    can_update BOOLEAN NOT NULL DEFAULT FALSE,
    can_delete BOOLEAN NOT NULL DEFAULT FALSE,
    can_export BOOLEAN NOT NULL DEFAULT FALSE,
    can_approve BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_role_menus_role_menu
    ON master.role_menus (role_id, menu_id);

CREATE INDEX IF NOT EXISTS idx_role_menus_menu_id
    ON master.role_menus (menu_id);
