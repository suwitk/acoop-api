package auth

import (
	"context"
	"errors"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type User struct {
	ID       string
	Name     string
	Email    string
	RoleName string
	Status   string
}

type Session struct {
	UserID    string
	Token     string
	IPAddress string
	UserAgent string
}

type Store interface {
	Authenticate(ctx context.Context, identifier, password string) (User, error)
	RecordSession(ctx context.Context, session Session) error
}

type Actor struct {
	UserID   string
	Username string
	RoleName string
}
