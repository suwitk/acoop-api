package users

import "context"

type UseCase interface {
	ListUsers(ctx context.Context) ([]User, error)
	GetUser(ctx context.Context, id string) (User, error)
	CreateUser(ctx context.Context, req WriteRequest, actorUserID string) (User, error)
	UpdateUser(ctx context.Context, id string, req WriteRequest, actorUserID string) (User, error)
	DeleteUser(ctx context.Context, id string, actorUserID string) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	return s.repository.ListUsers(ctx)
}

func (s *Service) GetUser(ctx context.Context, id string) (User, error) {
	return s.repository.GetUser(ctx, id)
}

func (s *Service) CreateUser(ctx context.Context, req WriteRequest, actorUserID string) (User, error) {
	return s.repository.CreateUser(ctx, req, actorUserID)
}

func (s *Service) UpdateUser(ctx context.Context, id string, req WriteRequest, actorUserID string) (User, error) {
	return s.repository.UpdateUser(ctx, id, req, actorUserID)
}

func (s *Service) DeleteUser(ctx context.Context, id string, actorUserID string) error {
	return s.repository.DeleteUser(ctx, id, actorUserID)
}
