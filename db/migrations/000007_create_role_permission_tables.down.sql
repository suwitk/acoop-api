DROP INDEX IF EXISTS master.idx_role_menus_menu_id;
DROP INDEX IF EXISTS master.idx_role_menus_role_menu;
DROP TABLE IF EXISTS master.role_menus;

DROP INDEX IF EXISTS master.idx_role_status;
DROP INDEX IF EXISTS master.idx_role_name_active;
DROP TABLE IF EXISTS master.role;

DROP INDEX IF EXISTS master.idx_menu_sort_order;
DROP INDEX IF EXISTS master.idx_menu_parent_id;
DROP INDEX IF EXISTS master.idx_menu_code_active;
DROP TABLE IF EXISTS master.menu;
