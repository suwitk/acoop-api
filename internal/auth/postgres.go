package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

const (
	maxFailedLoginAttempts = 5
	accountLockDuration    = 15 * time.Minute
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) Authenticate(ctx context.Context, identifier, password string) (User, error) {
	const query = `
SELECT
  id::text,
  COALESCE(NULLIF(username, ''), email),
  email,
  COALESCE(role_name, ''),
  status,
  failed_login_attempts,
  locked_until,
  password_hash = crypt($2, password_hash)
FROM master.users
WHERE deleted_at IS NULL
  AND status = 'active'
  AND (lower(email) = lower($1) OR lower(username) = lower($1))
LIMIT 1`

	var user User
	var failedAttempts int
	var lockedUntil sql.NullTime
	var passwordMatches bool
	err := s.db.QueryRowContext(ctx, query, identifier, password).
		Scan(&user.ID, &user.Name, &user.Email, &user.RoleName, &user.Status, &failedAttempts, &lockedUntil, &passwordMatches)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, err
	}

	if lockedUntil.Valid && lockedUntil.Time.After(time.Now().UTC()) {
		return User{}, ErrInvalidCredentials
	}

	if !passwordMatches {
		if err := s.recordFailedLogin(ctx, user.ID, failedAttempts); err != nil {
			return User{}, err
		}
		return User{}, ErrInvalidCredentials
	}

	if _, err := s.db.ExecContext(ctx, `
UPDATE master.users
SET
  failed_login_attempts = 0,
  locked_until = NULL,
  last_login_at = NOW(),
  updated_at = NOW()
WHERE id = $1`, user.ID); err != nil {
		return User{}, err
	}

	return user, nil
}

func (s *PostgresStore) recordFailedLogin(ctx context.Context, userID string, failedAttempts int) error {
	if failedAttempts+1 >= maxFailedLoginAttempts {
		_, err := s.db.ExecContext(ctx, `
UPDATE master.users
SET
  failed_login_attempts = failed_login_attempts + 1,
  locked_until = NOW() + ($2::text || ' minutes')::interval,
  updated_at = NOW()
WHERE id = $1`, userID, int(accountLockDuration.Minutes()))
		return err
	}

	_, err := s.db.ExecContext(ctx, `
UPDATE master.users
SET failed_login_attempts = failed_login_attempts + 1, updated_at = NOW()
WHERE id = $1`, userID)
	return err
}

func (s *PostgresStore) RecordSession(ctx context.Context, session Session) error {
	const query = `
INSERT INTO auth.user_sessions (user_id, token_hash, ip_address, user_agent, expires_at)
VALUES ($1, $2, NULLIF($3, '')::inet, NULLIF($4, ''), NOW() + INTERVAL '24 hours')`

	_, err := s.db.ExecContext(ctx, query, session.UserID, hashToken(session.Token), session.IPAddress, session.UserAgent)
	return err
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
