package users

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("user not found")
var ErrDuplicate = errors.New("duplicate user")

type Repository interface {
	ListUsers(ctx context.Context) ([]User, error)
	GetUser(ctx context.Context, id string) (User, error)
	CreateUser(ctx context.Context, req WriteRequest, actorUserID string) (User, error)
	UpdateUser(ctx context.Context, id string, req WriteRequest, actorUserID string) (User, error)
	DeleteUser(ctx context.Context, id string, actorUserID string) error
}

type User struct {
	ID                string    `json:"id"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	Username          string    `json:"username"`
	Email             string    `json:"email"`
	PhoneNumber       string    `json:"phone_number"`
	MobilePhoneNumber string    `json:"mobile_phone_number"`
	RoleName          string    `json:"role_name"`
	PositionName      string    `json:"position_name"`
	ProfileImageURL   string    `json:"profile_image_url"`
	Status            string    `json:"status"`
	IsActive          bool      `json:"is_active"`
	CreatedBy         string    `json:"created_by"`
	UpdatedBy         string    `json:"updated_by"`
	DeletedBy         string    `json:"deleted_by"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type WriteRequest struct {
	FirstName         string `json:"first_name"`
	LastName          string `json:"last_name"`
	Username          string `json:"username"`
	Email             string `json:"email"`
	PhoneNumber       string `json:"phone_number"`
	MobilePhoneNumber string `json:"mobile_phone_number"`
	RoleName          string `json:"role_name"`
	PositionName      string `json:"position_name"`
	ProfileImageURL   string `json:"profile_image_url"`
	Password          string `json:"password"`
	Status            string `json:"status"`
	IsActive          *bool  `json:"is_active"`
}

func (req *WriteRequest) Normalize() {
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.MobilePhoneNumber = strings.TrimSpace(req.MobilePhoneNumber)
	req.RoleName = strings.TrimSpace(req.RoleName)
	req.PositionName = strings.TrimSpace(req.PositionName)
	req.ProfileImageURL = strings.TrimSpace(req.ProfileImageURL)
	req.Password = strings.TrimSpace(req.Password)
	req.Status = strings.ToLower(strings.TrimSpace(req.Status))
	if req.Status == "" && req.IsActive != nil {
		if *req.IsActive {
			req.Status = "active"
		} else {
			req.Status = "inactive"
		}
	}
	if req.Status == "" {
		req.Status = "active"
	}
}
