package users

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, userSelectQuery()+`
WHERE deleted_at IS NULL
ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *PostgresRepository) GetUser(ctx context.Context, id string) (User, error) {
	row := r.db.QueryRowContext(ctx, userSelectQuery()+`
WHERE deleted_at IS NULL AND id = $1`, id)
	return scanUser(row)
}

func (r *PostgresRepository) CreateUser(ctx context.Context, req WriteRequest, actorUserID string) (User, error) {
	req.Normalize()
	row := r.db.QueryRowContext(ctx, `
INSERT INTO master.users (
  first_name, last_name, username, email, phone_number, mobile_phone_number,
  role_name, position_name, profile_image_url, password_hash, status,
  created_by, updated_by, created_at, updated_at, failed_login_attempts, password_changed_at
) VALUES (
  $1, $2, $3, $4, $5, $6,
  $7, $8, $9, crypt($10, gen_salt('bf')), $11,
  NULLIF($12, '')::bigint, NULLIF($12, '')::bigint, NOW(), NOW(), 0, NOW()
)
RETURNING `+userColumns(),
		req.FirstName, req.LastName, req.Username, req.Email, req.PhoneNumber, req.MobilePhoneNumber,
		req.RoleName, req.PositionName, req.ProfileImageURL, req.Password, req.Status, actorUserID)
	user, err := scanUser(row)
	if isUniqueViolation(err) {
		return User{}, ErrDuplicate
	}
	return user, err
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, id string, req WriteRequest, actorUserID string) (User, error) {
	req.Normalize()
	row := r.db.QueryRowContext(ctx, `
UPDATE master.users
SET
  first_name = $2,
  last_name = $3,
  username = $4,
  email = $5,
  phone_number = $6,
  mobile_phone_number = $7,
  role_name = $8,
  position_name = $9,
  profile_image_url = $10,
  status = $11,
  password_hash = CASE WHEN NULLIF($12, '') IS NULL THEN password_hash ELSE crypt($12, gen_salt('bf')) END,
  password_changed_at = CASE WHEN NULLIF($12, '') IS NULL THEN password_changed_at ELSE NOW() END,
  failed_login_attempts = CASE WHEN NULLIF($12, '') IS NULL THEN failed_login_attempts ELSE 0 END,
  locked_until = CASE WHEN NULLIF($12, '') IS NULL THEN locked_until ELSE NULL END,
  updated_by = NULLIF($13, '')::bigint,
  updated_at = NOW()
WHERE deleted_at IS NULL AND id = $1
RETURNING `+userColumns(),
		id, req.FirstName, req.LastName, req.Username, req.Email, req.PhoneNumber, req.MobilePhoneNumber,
		req.RoleName, req.PositionName, req.ProfileImageURL, req.Status, req.Password, actorUserID)
	user, err := scanUser(row)
	if isUniqueViolation(err) {
		return User{}, ErrDuplicate
	}
	return user, err
}

func (r *PostgresRepository) DeleteUser(ctx context.Context, id string, actorUserID string) error {
	result, err := r.db.ExecContext(ctx, `
UPDATE master.users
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

func userSelectQuery() string {
	return "SELECT " + userColumns() + " FROM master.users "
}

func userColumns() string {
	return `
id::text,
COALESCE(first_name, ''),
COALESCE(last_name, ''),
COALESCE(username, ''),
COALESCE(email, ''),
COALESCE(phone_number, ''),
COALESCE(mobile_phone_number, ''),
COALESCE(role_name, ''),
COALESCE(position_name, ''),
COALESCE(profile_image_url, ''),
status,
(status = 'active'),
COALESCE(created_by::text, ''),
COALESCE(updated_by::text, ''),
COALESCE(deleted_by::text, ''),
COALESCE(created_at, NOW()),
COALESCE(updated_at, NOW())`
}

type scanner interface {
	Scan(dest ...any) error
}

func scanUser(scanner scanner) (User, error) {
	var user User
	err := scanner.Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Username,
		&user.Email,
		&user.PhoneNumber,
		&user.MobilePhoneNumber,
		&user.RoleName,
		&user.PositionName,
		&user.ProfileImageURL,
		&user.Status,
		&user.IsActive,
		&user.CreatedBy,
		&user.UpdatedBy,
		&user.DeletedBy,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return user, err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
