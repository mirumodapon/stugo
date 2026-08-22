package service

import (
	"context"
	"stugo/internal/domain"
)

type UserRepository interface {
	FindUserById(ctx context.Context, userId domain.UserId) (*domain.User, error)
	CreateUser(ctx context.Context, request *domain.CreateUserRequest) error
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) GetUserById(ctx context.Context, userId domain.UserId) (*domain.User, error) {
	user, err := s.repo.FindUserById(ctx, userId)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) CreateUser(ctx context.Context, request *domain.CreateUserRequest) error {
	return s.repo.CreateUser(ctx, request)
}
