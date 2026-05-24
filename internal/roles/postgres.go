package roles

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) ListMenus(ctx context.Context) ([]Menu, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT
  id::text,
  COALESCE(parent_id::text, ''),
  code,
  name,
  COALESCE(path, ''),
  COALESCE(icon, ''),
  menu_type,
  COALESCE(permission_key, ''),
  sort_order,
  is_active,
  created_at,
  updated_at
FROM master.menu
WHERE deleted_at IS NULL
ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	menus := make([]Menu, 0)
	for rows.Next() {
		var menu Menu
		if err := rows.Scan(
			&menu.ID,
			&menu.ParentID,
			&menu.Code,
			&menu.Name,
			&menu.Path,
			&menu.Icon,
			&menu.MenuType,
			&menu.PermissionKey,
			&menu.SortOrder,
			&menu.IsActive,
			&menu.CreatedAt,
			&menu.UpdatedAt,
		); err != nil {
			return nil, err
		}
		menus = append(menus, menu)
	}
	return menus, rows.Err()
}

func (r *PostgresRepository) ListRoles(ctx context.Context) ([]Role, error) {
	rows, err := r.db.QueryContext(ctx, roleSelectQuery()+`
WHERE r.deleted_at IS NULL
ORDER BY r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := make([]Role, 0)
	for rows.Next() {
		role, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return r.attachRolePermissions(ctx, roles)
}

func (r *PostgresRepository) GetRole(ctx context.Context, id string) (Role, error) {
	role, err := scanRole(r.db.QueryRowContext(ctx, roleSelectQuery()+`
WHERE r.deleted_at IS NULL AND r.id = $1`, id))
	if err != nil {
		return Role{}, err
	}
	roles, err := r.attachRolePermissions(ctx, []Role{role})
	if err != nil {
		return Role{}, err
	}
	return roles[0], nil
}

func (r *PostgresRepository) CreateRole(ctx context.Context, req WriteRequest, actorUserID string) (Role, error) {
	req.Normalize()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Role{}, err
	}
	defer tx.Rollback()

	var roleID string
	err = tx.QueryRowContext(ctx, `
INSERT INTO master.role (name, description, color, status, created_by, updated_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, NULLIF($5, '')::bigint, NULLIF($5, '')::bigint, NOW(), NOW())
RETURNING id::text`, req.Name, req.Description, req.Color, req.Status, actorUserID).Scan(&roleID)
	if isUniqueViolation(err) {
		return Role{}, ErrDuplicate
	}
	if err != nil {
		return Role{}, err
	}

	if err := replaceRolePermissions(ctx, tx, roleID, req.NormalizedPermissions()); err != nil {
		return Role{}, err
	}
	if err := tx.Commit(); err != nil {
		return Role{}, err
	}
	return r.GetRole(ctx, roleID)
}

func (r *PostgresRepository) UpdateRole(ctx context.Context, id string, req WriteRequest, actorUserID string) (Role, error) {
	req.Normalize()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return Role{}, err
	}
	defer tx.Rollback()

	var roleID string
	err = tx.QueryRowContext(ctx, `
UPDATE master.role
SET
  name = $2,
  description = $3,
  color = $4,
  status = $5,
  updated_by = NULLIF($6, '')::bigint,
  updated_at = NOW()
WHERE deleted_at IS NULL AND id = $1
RETURNING id::text`, id, req.Name, req.Description, req.Color, req.Status, actorUserID).Scan(&roleID)
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, ErrNotFound
	}
	if isUniqueViolation(err) {
		return Role{}, ErrDuplicate
	}
	if err != nil {
		return Role{}, err
	}

	if err := replaceRolePermissions(ctx, tx, roleID, req.NormalizedPermissions()); err != nil {
		return Role{}, err
	}
	if err := tx.Commit(); err != nil {
		return Role{}, err
	}
	return r.GetRole(ctx, roleID)
}

func (r *PostgresRepository) DeleteRole(ctx context.Context, id string, actorUserID string) error {
	result, err := r.db.ExecContext(ctx, `
UPDATE master.role
SET deleted_at = NOW(), deleted_by = NULLIF($2, '')::bigint, updated_at = NOW(), updated_by = NULLIF($2, '')::bigint
WHERE deleted_at IS NULL AND id = $1`, id, actorUserID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func roleSelectQuery() string {
	return "SELECT " + roleColumns() + " FROM master.role r "
}

func roleColumns() string {
	return `
r.id::text,
r.name,
COALESCE(r.description, ''),
COALESCE(r.color, ''),
r.status,
(r.status = 'active'),
(
  SELECT COUNT(*)::int
  FROM master.users u
  WHERE u.deleted_at IS NULL AND lower(u.role_name) = lower(r.name)
),
COALESCE(r.created_by::text, ''),
COALESCE(r.updated_by::text, ''),
COALESCE(r.deleted_by::text, ''),
r.created_at,
r.updated_at`
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRole(scanner scanner) (Role, error) {
	var role Role
	err := scanner.Scan(
		&role.ID,
		&role.Name,
		&role.Description,
		&role.Color,
		&role.Status,
		&role.IsActive,
		&role.UserCount,
		&role.CreatedBy,
		&role.UpdatedBy,
		&role.DeletedBy,
		&role.CreatedAt,
		&role.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Role{}, ErrNotFound
	}
	role.Permissions = []Permission{}
	return role, err
}

type txExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func replaceRolePermissions(ctx context.Context, tx txExecutor, roleID string, permissions []PermissionWrite) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM master.role_menus WHERE role_id = $1`, roleID); err != nil {
		return err
	}
	for _, permission := range permissions {
		canView := true
		if permission.CanView != nil {
			canView = *permission.CanView
		}
		_, err := tx.ExecContext(ctx, `
INSERT INTO master.role_menus (
  role_id, menu_id, can_view, can_create, can_update, can_delete, can_export, can_approve, created_at, updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW()
)`, roleID, permission.MenuID, canView, permission.CanCreate, permission.CanUpdate, permission.CanDelete, permission.CanExport, permission.CanApprove)
		if isForeignKeyViolation(err) {
			return ErrMenuNotFound
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *PostgresRepository) attachRolePermissions(ctx context.Context, roles []Role) ([]Role, error) {
	if len(roles) == 0 {
		return roles, nil
	}

	roleIndexes := make(map[string]int, len(roles))
	roleIDs := make([]string, 0, len(roles))
	for i := range roles {
		roles[i].Permissions = []Permission{}
		roleIndexes[roles[i].ID] = i
		roleIDs = append(roleIDs, roles[i].ID)
	}

	rows, err := r.db.QueryContext(ctx, `
SELECT
  rmm.role_id::text,
  rmm.menu_id::text,
  m.code,
  m.name,
  rmm.can_view,
  rmm.can_create,
  rmm.can_update,
  rmm.can_delete,
  rmm.can_export,
  rmm.can_approve
FROM master.role_menus rmm
JOIN master.menu m ON m.id = rmm.menu_id AND m.deleted_at IS NULL
WHERE rmm.role_id = ANY($1::bigint[])
ORDER BY m.sort_order, m.id`, "{"+strings.Join(roleIDs, ",")+"}")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var roleID string
		var permission Permission
		if err := rows.Scan(
			&roleID,
			&permission.MenuID,
			&permission.MenuCode,
			&permission.MenuName,
			&permission.CanView,
			&permission.CanCreate,
			&permission.CanUpdate,
			&permission.CanDelete,
			&permission.CanExport,
			&permission.CanApprove,
		); err != nil {
			return nil, err
		}
		index, ok := roleIndexes[roleID]
		if ok {
			roles[index].Permissions = append(roles[index].Permissions, permission)
		}
	}
	return roles, rows.Err()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
