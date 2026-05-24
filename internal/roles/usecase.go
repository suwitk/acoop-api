package roles

import "context"

type UseCase interface {
	ListMenus(ctx context.Context) ([]Menu, error)
	ListRoles(ctx context.Context) ([]Role, error)
	GetRole(ctx context.Context, id string) (Role, error)
	CreateRole(ctx context.Context, req WriteRequest, actorUserID string) (Role, error)
	UpdateRole(ctx context.Context, id string, req WriteRequest, actorUserID string) (Role, error)
	DeleteRole(ctx context.Context, id string, actorUserID string) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListMenus(ctx context.Context) ([]Menu, error) {
	return s.repository.ListMenus(ctx)
}

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	return s.repository.ListRoles(ctx)
}

func (s *Service) GetRole(ctx context.Context, id string) (Role, error) {
	return s.repository.GetRole(ctx, id)
}

func (s *Service) CreateRole(ctx context.Context, req WriteRequest, actorUserID string) (Role, error) {
	return s.repository.CreateRole(ctx, req, actorUserID)
}

func (s *Service) UpdateRole(ctx context.Context, id string, req WriteRequest, actorUserID string) (Role, error) {
	return s.repository.UpdateRole(ctx, id, req, actorUserID)
}

func (s *Service) DeleteRole(ctx context.Context, id string, actorUserID string) error {
	return s.repository.DeleteRole(ctx, id, actorUserID)
}
