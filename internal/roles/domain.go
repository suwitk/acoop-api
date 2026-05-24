package roles

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("role not found")
var ErrDuplicate = errors.New("duplicate role")
var ErrMenuNotFound = errors.New("menu not found")

type Repository interface {
	ListMenus(ctx context.Context) ([]Menu, error)
	ListRoles(ctx context.Context) ([]Role, error)
	GetRole(ctx context.Context, id string) (Role, error)
	CreateRole(ctx context.Context, req WriteRequest, actorUserID string) (Role, error)
	UpdateRole(ctx context.Context, id string, req WriteRequest, actorUserID string) (Role, error)
	DeleteRole(ctx context.Context, id string, actorUserID string) error
}

type Menu struct {
	ID            string    `json:"id"`
	ParentID      string    `json:"parent_id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Path          string    `json:"path"`
	Icon          string    `json:"icon"`
	MenuType      string    `json:"menu_type"`
	PermissionKey string    `json:"permission_key"`
	SortOrder     int       `json:"sort_order"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Role struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Color       string       `json:"color"`
	Status      string       `json:"status"`
	IsActive    bool         `json:"is_active"`
	UserCount   int          `json:"user_count"`
	Permissions []Permission `json:"permissions"`
	CreatedBy   string       `json:"created_by"`
	UpdatedBy   string       `json:"updated_by"`
	DeletedBy   string       `json:"deleted_by"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Permission struct {
	MenuID     string `json:"menu_id"`
	MenuCode   string `json:"menu_code"`
	MenuName   string `json:"menu_name"`
	CanView    bool   `json:"can_view"`
	CanCreate  bool   `json:"can_create"`
	CanUpdate  bool   `json:"can_update"`
	CanDelete  bool   `json:"can_delete"`
	CanExport  bool   `json:"can_export"`
	CanApprove bool   `json:"can_approve"`
}

type WriteRequest struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Color       string            `json:"color"`
	Status      string            `json:"status"`
	IsActive    *bool             `json:"is_active"`
	MenuIDs     []string          `json:"menu_ids"`
	Permissions []PermissionWrite `json:"permissions"`
}

type PermissionWrite struct {
	MenuID     string `json:"menu_id"`
	CanView    *bool  `json:"can_view"`
	CanCreate  bool   `json:"can_create"`
	CanUpdate  bool   `json:"can_update"`
	CanDelete  bool   `json:"can_delete"`
	CanExport  bool   `json:"can_export"`
	CanApprove bool   `json:"can_approve"`
}

func (req *WriteRequest) Normalize() {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Color = strings.TrimSpace(req.Color)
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

func (req WriteRequest) NormalizedPermissions() []PermissionWrite {
	permissions := make([]PermissionWrite, 0, len(req.MenuIDs)+len(req.Permissions))
	seen := make(map[string]struct{})
	for _, menuID := range req.MenuIDs {
		menuID = strings.TrimSpace(menuID)
		if menuID == "" {
			continue
		}
		if _, ok := seen[menuID]; ok {
			continue
		}
		seen[menuID] = struct{}{}
		canView := true
		permissions = append(permissions, PermissionWrite{MenuID: menuID, CanView: &canView})
	}
	for _, permission := range req.Permissions {
		permission.MenuID = strings.TrimSpace(permission.MenuID)
		if permission.MenuID == "" {
			continue
		}
		if _, ok := seen[permission.MenuID]; ok {
			continue
		}
		seen[permission.MenuID] = struct{}{}
		permissions = append(permissions, permission)
	}
	return permissions
}
